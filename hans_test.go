package hans

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"reflect"
	"slices"
	"strings"
	"testing"
	"testing/synctest"
	"time"
)

type response struct {
	status int
	body   string
	err    error
}

// fake answers every request with the next of its responses, the last one
// being repeated, and records the URLs asked for.
type fake struct {
	responses []response
	asked     []string
}

func (f *fake) RoundTrip(r *http.Request) (*http.Response, error) {
	res := f.responses[min(len(f.asked), len(f.responses)-1)]
	f.asked = append(f.asked, r.URL.String())
	if res.err != nil {
		return nil, res.err
	}
	return &http.Response{StatusCode: res.status, Body: io.NopCloser(strings.NewReader(res.body)), Request: r}, nil
}

func newTestClient(responses ...response) (*Client, *fake) {
	f := &fake{responses: responses}
	return NewClient(WithHTTPClient(&http.Client{Transport: f}), WithBaseURL("http://hans")), f
}

func TestEndpoints(t *testing.T) {
	sent := Time{time.Unix(1798228196, 0)}

	client, f := newTestClient(response{status: 200, body: `[
		{"volcano_name":"Great Sitkin","vnum":"311120","sent_utc":"2026-12-25 19:49:56","sent_unixtime":1798228196,"alert_level":"WATCH","color_code":"ORANGE",
		 "volcano_cd":"ak111","obs_fullname":"Alaska Volcano Observatory","obs_abbr":"avo","notice_type_cd":"WU","notice_identifier":"id","notice_url":"http://notice"},
		{"volcano_name":"Alaskan Volcanoes","vnum":null,"sent_utc":null,"sent_unixtime":0,"alert_level":"NORMAL","color_code":"GREEN","notice_identifier":null,"notice_url":"http://nowhere"}]`})
	volcanoes, err := client.MonitoredVolcanoes(t.Context())
	want := []Volcano{
		{Name: "Great Sitkin", VNum: "311120", Code: "ak111", AlertLevel: Watch, ColorCode: Orange, Observatory: "Alaska Volcano Observatory",
			ObservatoryCode: "avo", NoticeID: "id", NoticeTypeCode: "WU", NoticeURL: "http://notice", Sent: sent},
		{Name: "Alaskan Volcanoes", AlertLevel: Normal, ColorCode: Green, NoticeURL: "http://nowhere"},
	}
	if err != nil || !slices.Equal(volcanoes, want) {
		t.Errorf("got %+v, error %v, want %+v", volcanoes, err, want)
	}
	if !volcanoes[1].Sent.IsZero() {
		t.Errorf("got %v for a volcano without a notice, want the zero time", volcanoes[1].Sent)
	}
	if elevated, err := client.ElevatedVolcanoes(t.Context()); err != nil || !slices.Equal(elevated, want) {
		t.Errorf("got %+v, error %v, want %+v", elevated, err, want)
	}

	client, g := newTestClient(response{status: 200, body: `[{"obs_abbr":"avo","obs_fullname":"Alaska Volcano Observatory","obs_email":"avo@usgs","volcano_cd":"ak3","vnum":"311800",
		"volcano_name":"Adagdak","region":"Alaska - Aleutians","latitude":51.9905,"longitude":-176,"elevation_meters":645,"boilerplate":null,
		"volcano_url":"http://v/mount adagdak now","volcano_image_url":"http://image","nvews_threat":"Moderate Threat","icao_coordinates":"N5159 W17635"}]`})
	infos, err := client.USVolcanoes(t.Context())
	if want := []Info{{VNum: "311800", Code: "ak3", Name: "Adagdak", Region: "Alaska - Aleutians", URL: "http://v/mount%20adagdak%20now", ImageURL: "http://image",
		Threat: "Moderate Threat", ElevationMeters: 645, Latitude: 51.9905, Longitude: -176, ICAOCoordinates: "N5159 W17635",
		Observatory: "Alaska Volcano Observatory", ObservatoryCode: "avo", ObservatoryEmail: "avo@usgs"}}; err != nil || !slices.Equal(infos, want) {
		t.Errorf("got %+v, error %v, want %+v", infos, err, want)
	}
	f.asked = append(f.asked, g.asked...)

	client, g = newTestClient(response{status: 200, body: `[{"sent_unixtime":1798228196,"obs_abbr":"hvo","notice_identifier":"id","obs_fullname":"Hawaiian Volcano Observatory",
		"volcano_name":"Kilauea","vnum":"332010","volcano_cd":"hi3","region":"Hawaii","latitude":19.421,"longitude":-155.287,
		"synopsis_complete":"HVO Kilauea RED/WATCH - It erupts.","alert_level":"WATCH","color_code":"RED","vona_url":"http://vona"}]`})
	vonas, err := client.VONAs(t.Context())
	if want := []VONA{{ID: "id", VNum: "332010", Code: "hi3", Name: "Kilauea", Region: "Hawaii", AlertLevel: Watch, ColorCode: Red, Synopsis: "HVO Kilauea RED/WATCH - It erupts.",
		URL: "http://vona", Observatory: "Hawaiian Volcano Observatory", ObservatoryCode: "hvo", Latitude: 19.421, Longitude: -155.287, Sent: sent}}; err != nil || !slices.Equal(vonas, want) {
		t.Errorf("got %+v, error %v, want %+v", vonas, err, want)
	}
	f.asked = append(f.asked, g.asked...)

	client, g = newTestClient(response{status: 200, body: `[{"sent_unixtime":1798228196,"notice_identifier":"id","volcanoes":"Great Sitkin, Shishaldin","notice_type_title":"Weekly Update",
		"notice_type_cd":"WU","notice_category":"Scheduled Update","obs_fullname":"Alaska Volcano Observatory","obs_abbr":"avo","notice_url":"http://notice"}]`})
	notices, err := client.RecentNotices(t.Context())
	if want := []Notice{{ID: "id", Volcanoes: "Great Sitkin, Shishaldin", Type: "Weekly Update", TypeCode: "WU", Category: "Scheduled Update",
		Observatory: "Alaska Volcano Observatory", ObservatoryCode: "avo", URL: "http://notice", Sent: sent}}; err != nil || !slices.Equal(notices, want) {
		t.Errorf("got %+v, error %v, want %+v", notices, err, want)
	}
	f.asked = append(f.asked, g.asked...)

	client, g = newTestClient(response{status: 200, body: `{"noticeHtml":"<p>all</p>","noticeTitle":"DAILY UPDATE","noticeType":"Daily Update","sent_unixtime":1798228196,"obs":"avo",
		"obsFullname":"Alaska Volcano Observatory","noticeId":"id","noticeUrl":"http://notice","noticeTypeCd":"DU","noticeHighestAlertLevel":"WARNING","noticeHighestColorCode":"YELLOW",
		"noticeSections":[{"sectionHtml":"<h1>Cleveland</h1>","summary":"<p>Quiet.</p>","synopsis":"AVO Cleveland","alertLevel":"ADVISORY","colorCode":"UNASSIGNED","vName":"Cleveland",
		"vnum":"311240","lat":52.8,"lng":-169.9,"vUrl":"http://v","vImage":"http://image","region":"Aleutians","sectionId":"section"}]}`})
	notice, err := client.NewestNotice(t.Context(), "311/240")
	wantNotice := FullNotice{ID: "id", Title: "DAILY UPDATE", Type: "Daily Update", TypeCode: "DU", URL: "http://notice", Observatory: "Alaska Volcano Observatory", ObservatoryCode: "avo",
		HighestAlertLevel: Warning, HighestColorCode: Yellow, HTML: "<p>all</p>", Sent: sent}
	wantSection := Section{ID: "section", VNum: "311240", Name: "Cleveland", Region: "Aleutians", AlertLevel: Advisory, ColorCode: UnassignedColor, Synopsis: "AVO Cleveland",
		Summary: "<p>Quiet.</p>", HTML: "<h1>Cleveland</h1>", URL: "http://v", ImageURL: "http://image", Latitude: 52.8, Longitude: -169.9}
	if err != nil || len(notice.Sections) != 1 || notice.Sections[0] != wantSection {
		t.Errorf("got sections %+v, error %v, want %+v", notice.Sections, err, wantSection)
	}
	if notice.Sections = nil; notice.ID != wantNotice.ID || notice.Sent != wantNotice.Sent || notice.HTML != wantNotice.HTML || notice.Title != wantNotice.Title ||
		notice.Type != wantNotice.Type || notice.TypeCode != wantNotice.TypeCode || notice.URL != wantNotice.URL || notice.Observatory != wantNotice.Observatory ||
		notice.ObservatoryCode != wantNotice.ObservatoryCode || notice.HighestAlertLevel != wantNotice.HighestAlertLevel || notice.HighestColorCode != wantNotice.HighestColorCode {
		t.Errorf("got %+v, want %+v", notice, wantNotice)
	}
	f.asked = append(f.asked, g.asked...)

	client, g = newTestClient(response{status: 200, body: `{"notice_html":"<p>all</p>","notice_title":"DAILY UPDATE","notice_type":"Daily Update","notice_type_cd":"DU","sent_unixtime":1798228196,
		"obs_abbr":"avo","obs_fullname":"Alaska Volcano Observatory","notice_identifier":"id","notice_url":"http://notice","highest_alert_level":"WARNING","highest_color_code":"YELLOW",
		"notice_sections":[{"sectionHtml":"<h1>Cleveland</h1>","summary":"<p>Quiet.</p>","synopsis":"AVO Cleveland","alertLevel":"ADVISORY","colorCode":"UNASSIGNED","vName":"Cleveland",
		"vnum":"311240","lat":52.8,"lng":-169.9,"vUrl":"http://v","vImage":"http://image","region":"Aleutians","sectionId":"section"}]}`})
	byID, err := client.Notice(t.Context(), "DOI-USGS-AVO-2026-12-25T19:35:46+00:00")
	if err != nil || len(byID.Sections) != 1 || byID.Sections[0] != wantSection {
		t.Errorf("got sections %+v, error %v, want %+v", byID.Sections, err, wantSection)
	}
	if byID.Sections = nil; !reflect.DeepEqual(byID, wantNotice) {
		t.Errorf("got %+v, want %+v", byID, wantNotice)
	}
	f.asked = append(f.asked, g.asked...)

	client, g = newTestClient(response{status: 200, body: `{"vona_html":"<h4>VONA</h4><pre>VOLCANO: KILAUEA\r\nRMK: LAVA &amp; ASH</pre>","vona_title":"HVO VONA","obs_abbr":"hvo",
		"notice_identifier":"id","vona_url":"http://vona","alert_level":"ADVISORY","color_code":"YELLOW"}`})
	vona, err := client.VONA(t.Context(), "a/b")
	if want := (FullVONA{ID: "id", Title: "HVO VONA", URL: "http://vona", AlertLevel: Advisory, ColorCode: Yellow, ObservatoryCode: "hvo",
		HTML: "<h4>VONA</h4><pre>VOLCANO: KILAUEA\r\nRMK: LAVA &amp; ASH</pre>"}); err != nil || vona != want {
		t.Errorf("got %+v, error %v, want %+v", vona, err, want)
	}
	if got := vona.Message(); got != "VOLCANO: KILAUEA\nRMK: LAVA & ASH" {
		t.Errorf("got %q as the message", got)
	}
	if got := (FullVONA{HTML: "no message"}).Message(); got != "" {
		t.Errorf("got %q as the message of a VONA without one", got)
	}
	f.asked = append(f.asked, g.asked...)

	if want := []string{"http://hans/volcano/getMonitoredVolcanoes", "http://hans/volcano/getElevatedVolcanoes", "http://hans/volcano/getUSVolcanoes",
		"http://hans/notice/getVonasWithinLastYear", "http://hans/notice/getRecentNotices", "http://hans/volcano/newestForVolcano/311%2F240",
		"http://hans/notice/getNotice/DOI-USGS-AVO-2026-12-25T19:35:46+00:00", "http://hans/notice/getVona/a%2Fb"}; !slices.Equal(f.asked, want) {
		t.Errorf("asked for %q, want %q", f.asked, want)
	}

	// What is decoded encodes back to what the API sent.
	encoded, err := json.Marshal(want)
	var back []Volcano
	if err != nil || !strings.Contains(string(encoded), `"sent_unixtime":1798228196`) || !strings.Contains(string(encoded), `"sent_unixtime":0`) ||
		json.Unmarshal(encoded, &back) != nil || !slices.Equal(back, want) {
		t.Errorf("got %s, error %v, and %+v back", encoded, err, back)
	}

	for code, want := range map[ColorCode]int{Green: 0, Yellow: 1, Orange: 2, Red: 3, UnassignedColor: -1, "PURPLE": -1} {
		if got := code.Rank(); got != want {
			t.Errorf("got rank %d for %s, want %d", got, code, want)
		}
	}
}

func TestFailures(t *testing.T) {
	down := errors.New("usgs is down")
	for name, test := range map[string]struct {
		responses []response
		asked     int
		check     func(error) bool
	}{
		"an outage that ends": {[]response{{status: 522}, {err: down}, {status: 200, body: "[]"}}, 3, func(err error) bool { return err == nil }},
		"an outage that lasts": {[]response{{status: 500, body: " busy \n"}}, 3, func(err error) bool {
			apiErr, ok := errors.AsType[*APIError](err)
			return ok && *apiErr == APIError{URL: "http://hans/notice/getRecentNotices", Body: "busy", StatusCode: 500}
		}},
		"a network that stays down": {[]response{{err: down}}, 3, func(err error) bool { return errors.Is(err, down) }},
		"a request the API refuses": {[]response{{status: 404, body: "nope"}}, 1, func(err error) bool {
			apiErr, ok := errors.AsType[*APIError](err)
			return ok && apiErr.StatusCode == 404 && errors.Is(err, ErrNotFound) && strings.Contains(err.Error(), `status 404, body: "nope"`)
		}},
		"an unknown volcano": {[]response{{status: 400}}, 1, func(err error) bool { return errors.Is(err, ErrNotFound) }},
		"a refusal that is not about what is asked": {[]response{{status: 401}, {status: 403}}, 1, func(err error) bool {
			_, ok := errors.AsType[*APIError](err)
			return ok && !errors.Is(err, ErrNotFound)
		}},
		"a status under the success codes": {[]response{{status: 199}}, 1, func(err error) bool { _, ok := errors.AsType[*APIError](err); return ok }},
		"a last success code":              {[]response{{status: 299, body: "[]"}}, 1, func(err error) bool { return err == nil }},
		"a first failure code":             {[]response{{status: 300}}, 1, func(err error) bool { _, ok := errors.AsType[*APIError](err); return ok }},
		"a body that is not JSON": {[]response{{status: 200, body: "<html>"}}, 1, func(err error) bool {
			return err != nil && strings.Contains(err.Error(), "unable to decode /notice/getRecentNotices")
		}},
		"a time that is not one": {[]response{{status: 200, body: `[{"sent_unixtime":"soon"}]`}}, 1, func(err error) bool { return err != nil }},
	} {
		t.Run(name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				client, f := newTestClient(test.responses...)
				start := time.Now()
				_, err := client.RecentNotices(t.Context())
				if !test.check(err) || len(f.asked) != test.asked {
					t.Errorf("got error %v after %d requests, want %d", err, len(f.asked), test.asked)
				}
				// The second try waits 250 ms and the third 500 ms.
				if want := time.Duration(test.asked-1) * 375 * time.Millisecond; time.Since(start) != want {
					t.Errorf("took %v, want %v", time.Since(start), want)
				}
			})
		})
	}

	// The rest runs on the fake clock too: what is asked again pauses first.
	synctest.Test(t, func(t *testing.T) {
		client, _ := newTestClient(response{status: 200, body: " \n"})
		if _, err := client.NewestNotice(t.Context(), "0"); !errors.Is(err, ErrNotFound) {
			t.Errorf("got %v for an empty answer, want ErrNotFound", err)
		}
		if _, err := client.USVolcanoes(t.Context()); err == nil {
			t.Error("got no error for facts that are not JSON")
		}
		client, _ = newTestClient(response{status: 200, body: `{"sent_unixtime":{}}`})
		if _, err := client.NewestNotice(t.Context(), "0"); err == nil {
			t.Error("got no error for a notice with a time that is not one")
		}

		// A context that ends during the pause stops the tries, with the error of the last one.
		client, f := newTestClient(response{status: 503})
		ctx, cancel := context.WithTimeout(t.Context(), 100*time.Millisecond)
		defer cancel()
		_, err := client.VONAs(ctx)
		if apiErr, ok := errors.AsType[*APIError](err); !ok || apiErr.StatusCode != 503 || len(f.asked) != 1 {
			t.Errorf("got %v after %d requests, want one 503", err, len(f.asked))
		}

		// One that has ended is not tried again.
		ended, end := context.WithCancel(t.Context())
		client, f = newTestClient(response{err: down})
		client.httpClient.Transport = roundTrip(func(r *http.Request) (*http.Response, error) { end(); return f.RoundTrip(r) })
		if _, err := client.VONAs(ended); !errors.Is(err, down) || len(f.asked) != 1 {
			t.Errorf("got %v after %d requests, want one try", err, len(f.asked))
		}

		// A request that can't be built is not tried again.
		start := time.Now()
		if _, err := NewClient(WithBaseURL("http://hans\n")).VONAs(t.Context()); err == nil || !strings.Contains(err.Error(), "unable to create") || time.Since(start) != 0 {
			t.Errorf("got %v after %v for a base URL that is not one", err, time.Since(start))
		}
	})
	if client := NewClient(); client.baseURL != DefaultBaseURL || client.httpClient != defaultHTTPClient ||
		defaultHTTPClient.Transport.(*http.Transport).ResponseHeaderTimeout != 15*time.Second {
		t.Errorf("got a default client on %s", client.baseURL)
	}
}

type roundTrip func(*http.Request) (*http.Response, error)

func (f roundTrip) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestLive(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping test hitting the live API")
	}
	client := NewClient()
	ctx, cancel := context.WithTimeout(t.Context(), 3*time.Minute)
	defer cancel()

	volcanoes, err := client.MonitoredVolcanoes(ctx)
	if err != nil || len(volcanoes) < 50 {
		t.Fatalf("got %d monitored volcanoes, error %v", len(volcanoes), err)
	}
	for _, v := range volcanoes {
		if v.Name == "" || v.AlertLevel == "" || v.ColorCode == "" || v.Observatory == "" {
			t.Errorf("got an incomplete volcano %+v", v)
		}
	}
	elevated, err := client.ElevatedVolcanoes(ctx)
	if err != nil {
		t.Error(err)
	}
	for _, v := range elevated {
		if v.ColorCode.Rank() < 1 || v.Sent.IsZero() {
			t.Errorf("got %+v as an elevated volcano", v)
		}
	}
	infos, err := client.USVolcanoes(ctx)
	if err != nil || len(infos) < 150 {
		t.Fatalf("got %d US volcanoes, error %v", len(infos), err)
	}
	for _, i := range infos {
		if i.VNum == "" || i.Name == "" || i.Latitude == 0 || strings.Contains(i.URL, " ") {
			t.Errorf("got an incomplete volcano %+v", i)
		}
	}
	vonas, err := client.VONAs(ctx)
	if err != nil || len(vonas) == 0 {
		t.Fatalf("got %d VONAs, error %v", len(vonas), err)
	}
	for _, n := range vonas {
		if n.VNum == "" || n.Sent.Time.Before(time.Now().AddDate(-1, 0, -7)) || n.URL == "" || !strings.Contains(n.Synopsis, " - ") {
			t.Errorf("got an unexpected VONA %+v", n)
		}
	}
	notices, err := client.RecentNotices(ctx)
	if err != nil || len(notices) == 0 {
		t.Fatalf("got %d recent notices, error %v", len(notices), err)
	}
	for _, n := range notices {
		if n.Sent.Time.Before(time.Now().AddDate(0, -2, 0)) || n.URL == "" || n.Type == "" {
			t.Errorf("got an unexpected notice %+v", n)
		}
	}
	notice, err := client.NewestNotice(ctx, vonas[0].VNum)
	if err != nil || notice.Title == "" || notice.Sent.IsZero() ||
		!slices.ContainsFunc(notice.Sections, func(s Section) bool { return s.VNum == vonas[0].VNum && s.Summary != "" }) {
		t.Errorf("got notice %q with %d sections, error %v", notice.Title, len(notice.Sections), err)
	}
	byID, err := client.Notice(ctx, vonas[0].ID)
	if err != nil || byID.ID != vonas[0].ID || !byID.Sent.Equal(vonas[0].Sent.Time) || !strings.HasPrefix(byID.URL, "https://volcanoes.usgs.gov/hans-public/notice/") ||
		!slices.ContainsFunc(byID.Sections, func(s Section) bool { return s.VNum == vonas[0].VNum && s.Summary != "" }) {
		t.Errorf("got notice %+v, error %v", byID, err)
	}
	full, err := client.VONA(ctx, vonas[0].ID)
	if err != nil || full.ID != vonas[0].ID || full.URL != vonas[0].URL || full.ColorCode != vonas[0].ColorCode || !strings.Contains(full.Message(), "\nVOLCANO: ") ||
		strings.ContainsAny(full.Message(), "<\r") {
		t.Errorf("got VONA %+v, error %v", full, err)
	}
	if _, err := client.Notice(ctx, "not-a-notice"); !errors.Is(err, ErrNotFound) {
		t.Errorf("got %v for an unknown notice, want ErrNotFound", err)
	}
	if _, err := client.VONA(ctx, notices[0].ID); notices[0].TypeCode != "VV" && !errors.Is(err, ErrNotFound) {
		t.Errorf("got %v for the VONA of a notice that is not one, want ErrNotFound", err)
	}
	if _, err := client.NewestNotice(ctx, "not-a-volcano"); !errors.Is(err, ErrNotFound) {
		t.Errorf("got %v for an unknown volcano, want ErrNotFound", err)
	}
}

// Whatever the API answers, it decodes or gives an error, a time that decoded
// is written as it was read, and the message of a VONA can be read.
func FuzzDecode(f *testing.F) {
	f.Add(`{"vnum":"311240","sent_unixtime":1700000000,"volcano_url":"https://usgs.gov/a b","latitude":61.3}`)
	f.Add(`{"sent_unixtime":0,"volcanoes":["Spurr"],"vona_html":"<pre>(1) VOLCANO\r\n&amp; ash</pre>"}`)
	f.Add(`-62135596800`)
	f.Fuzz(func(t *testing.T, body string) {
		for _, into := range []any{&Volcano{}, &Info{}, &VONA{}, &Notice{}, &FullNotice{}, &FullVONA{}} {
			if json.Unmarshal([]byte(body), into) == nil {
				if _, err := json.Marshal(into); err != nil {
					t.Errorf("unable to encode a decoded %T, err: %v", into, err)
				}
			}
		}
		var sent, again Time
		if json.Unmarshal([]byte(body), &sent) == nil {
			written, _ := json.Marshal(sent)
			if err := json.Unmarshal(written, &again); err != nil || !again.Equal(sent.Time) {
				t.Errorf("got %v from %s, written for %v, err: %v", again, written, sent, err)
			}
		}
		if message := (FullVONA{HTML: body}).Message(); strings.Contains(message, "</pre>") {
			t.Errorf("got the end of the message in %q", message)
		}
	})
}
