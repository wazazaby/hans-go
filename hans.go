// Package hans is a client for the public API of HANS, the USGS Hazard
// Notification System for volcanoes: the alert level of every monitored US
// volcano, the facts about them and the notices their observatories send.
//
// Start from [NewClient]. The API only reads and needs no credentials.
//
// It is not reliable: a request can hang for 20 seconds and then fail. Every
// method tries up to three times.
//
// See https://volcanoes.usgs.gov/hans-public/api/ for the API documentation.
package hans

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"
)

// DefaultBaseURL is the API [NewClient] talks to.
const DefaultBaseURL = "https://volcanoes.usgs.gov/hans-public/api"

// ErrNotFound is how [Client.NewestNotice] answers a volcano HANS doesn't
// know, or has no notice about: the API sends a 400 or nothing at all.
var ErrNotFound = errors.New("not found")

// APIError is returned by every client method when the API responds with a
// non 2xx status code. It unwraps to [ErrNotFound] on 400 and 404.
type APIError struct {
	URL string
	// Body holds the first KB of the response body.
	Body       string
	StatusCode int
}

func (e *APIError) Error() string {
	return fmt.Sprintf("GET %s: request failed with status %d, body: %q", e.URL, e.StatusCode, e.Body)
}

func (e *APIError) Unwrap() error {
	if e.StatusCode == http.StatusBadRequest || e.StatusCode == http.StatusNotFound {
		return ErrNotFound
	}
	return nil
}

// A request the API is going to fail hangs for 20 seconds first, so waiting
// longer than this for the response headers is waiting for an error.
var defaultHTTPClient = &http.Client{Transport: func() http.RoundTripper {
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.ResponseHeaderTimeout = 15 * time.Second
	return transport
}()}

// Option configures a [Client], see [NewClient].
type Option func(*Client)

// WithHTTPClient replaces the default HTTP client, which gives up on a request
// when the response headers take more than 15 seconds to arrive.
func WithHTTPClient(h *http.Client) Option {
	return func(c *Client) { c.httpClient = h }
}

// WithBaseURL replaces [DefaultBaseURL].
func WithBaseURL(baseURL string) Option {
	return func(c *Client) { c.baseURL = baseURL }
}

// Client is a HANS API client. It is safe for concurrent use.
type Client struct {
	httpClient *http.Client
	baseURL    string
}

// NewClient returns a [Client] talking to [DefaultBaseURL].
func NewClient(options ...Option) *Client {
	client := &Client{httpClient: defaultHTTPClient, baseURL: DefaultBaseURL}
	for _, applyOption := range options {
		applyOption(client)
	}
	return client
}

// MonitoredVolcanoes returns the alert level of every volcano an observatory
// monitors. HANS also lists a few whole regions among them, such as "Alaskan
// Volcanoes": they have no [Volcano.VNum].
func (c *Client) MonitoredVolcanoes(ctx context.Context) ([]Volcano, error) {
	return get[[]Volcano](ctx, c, "/volcano/getMonitoredVolcanoes")
}

// ElevatedVolcanoes returns the volcanoes above [Normal] and [Green].
func (c *Client) ElevatedVolcanoes(ctx context.Context) ([]Volcano, error) {
	return get[[]Volcano](ctx, c, "/volcano/getElevatedVolcanoes")
}

// USVolcanoes returns the facts about every US volcano, monitored or not.
func (c *Client) USVolcanoes(ctx context.Context) ([]Info, error) {
	return get[[]Info](ctx, c, "/volcano/getUSVolcanoes")
}

// VONAs returns the notices for aviation of the last year, in no given order.
func (c *Client) VONAs(ctx context.Context) ([]VONA, error) {
	return get[[]VONA](ctx, c, "/notice/getVonasWithinLastYear")
}

// RecentNotices returns every notice of about the last month, in no given order.
func (c *Client) RecentNotices(ctx context.Context) ([]Notice, error) {
	return get[[]Notice](ctx, c, "/notice/getRecentNotices")
}

// NewestNotice returns the full text of the last notice about a volcano, or
// [ErrNotFound]. It can be years old, and covers other volcanoes as well. Its
// [FullNotice.URL] is not the public page of the notice, the one [Client.Notice]
// gives is.
func (c *Client) NewestNotice(ctx context.Context, vnum string) (FullNotice, error) {
	return get[FullNotice](ctx, c, "/volcano/newestForVolcano/"+url.PathEscape(vnum))
}

// Notice returns the full text of a notice from its identifier, which every
// [Volcano], [VONA] and [Notice] carries, or [ErrNotFound].
func (c *Client) Notice(ctx context.Context, id string) (FullNotice, error) {
	// This endpoint names its fields differently from the newest notice one.
	notice, err := get[struct {
		ID                string     `json:"notice_identifier"`
		Title             string     `json:"notice_title"`
		Type              string     `json:"notice_type"`
		TypeCode          string     `json:"notice_type_cd"`
		URL               string     `json:"notice_url"`
		Observatory       string     `json:"obs_fullname"`
		ObservatoryCode   string     `json:"obs_abbr"`
		HighestAlertLevel AlertLevel `json:"highest_alert_level"`
		HighestColorCode  ColorCode  `json:"highest_color_code"`
		HTML              string     `json:"notice_html"`
		Sections          []Section  `json:"notice_sections"`
		Sent              Time       `json:"sent_unixtime"`
	}](ctx, c, "/notice/getNotice/"+url.PathEscape(id))
	return FullNotice(notice), err
}

// VONA returns the message for aviation of a [VONA] from its identifier, or
// [ErrNotFound] when the identifier is not the one of a VONA.
func (c *Client) VONA(ctx context.Context, id string) (FullVONA, error) {
	return get[FullVONA](ctx, c, "/notice/getVona/"+url.PathEscape(id))
}

func get[T any](ctx context.Context, c *Client, path string) (T, error) {
	var v T
	data, err := c.read(ctx, c.baseURL+path)
	if err != nil {
		return v, err
	}
	// The API answers what it doesn't know with nothing at all.
	if len(bytes.TrimSpace(data)) == 0 {
		return v, fmt.Errorf("unable to get %s, err: %w", path, ErrNotFound)
	}
	if err := json.Unmarshal(data, &v); err != nil {
		return v, fmt.Errorf("unable to decode %s response, err: %w", path, err)
	}
	return v, nil
}

// read GETs url, up to three times with a pause in between: a transport error
// or a 5xx status is what the outages of the API look like, anything else is final.
func (c *Client) read(ctx context.Context, url string) ([]byte, error) {
	// A request that can't be built is not worth another try.
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, fmt.Errorf("unable to create GET %s request, err: %w", url, err)
	}
	var data []byte
	for attempt := range 3 {
		if attempt > 0 {
			select {
			case <-ctx.Done():
				return nil, err
			case <-time.After(time.Duration(attempt) * 250 * time.Millisecond):
			}
		}
		data, err = c.send(req)
		apiErr, isAPIErr := errors.AsType[*APIError](err)
		if err == nil || ctx.Err() != nil || (isAPIErr && apiErr.StatusCode < http.StatusInternalServerError) {
			break
		}
	}
	return data, err
}

func (c *Client) send(req *http.Request) ([]byte, error) {
	url := req.URL.String()
	res, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("unable to do GET %s request, err: %w", url, err)
	}
	defer res.Body.Close()

	if res.StatusCode < 200 || res.StatusCode > 299 {
		data, _ := io.ReadAll(io.LimitReader(res.Body, 1024))
		// Drain the rest of the body, else the connection can't be reused.
		io.Copy(io.Discard, res.Body)
		return nil, &APIError{URL: url, Body: string(bytes.TrimSpace(data)), StatusCode: res.StatusCode}
	}
	data, err := io.ReadAll(res.Body)
	if err != nil {
		return nil, fmt.Errorf("unable to read GET %s response, err: %w", url, err)
	}
	return data, nil
}
