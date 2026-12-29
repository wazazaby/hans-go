package hans

import (
	"encoding/json"
	"html"
	"slices"
	"strconv"
	"strings"
	"time"
)

// AlertLevel is the volcano alert level, for people on the ground.
type AlertLevel string

const (
	Normal          AlertLevel = "NORMAL"
	Advisory        AlertLevel = "ADVISORY"
	Watch           AlertLevel = "WATCH"
	Warning         AlertLevel = "WARNING"
	UnassignedLevel AlertLevel = "UNASSIGNED"
)

// ColorCode is the aviation color code. It usually moves with the
// [AlertLevel], not always: a volcano can be at [Watch] and [Red].
type ColorCode string

const (
	Green           ColorCode = "GREEN"
	Yellow          ColorCode = "YELLOW"
	Orange          ColorCode = "ORANGE"
	Red             ColorCode = "RED"
	UnassignedColor ColorCode = "UNASSIGNED"
)

// Rank orders the color codes, the higher the more active: 0 for [Green] up
// to 3 for [Red], and -1 for [UnassignedColor] and anything else.
func (c ColorCode) Rank() int {
	return slices.Index([]ColorCode{Green, Yellow, Orange, Red}, c)
}

// Volcano is the state of a monitored volcano, as of the last notice that
// set it.
type Volcano struct {
	Name string `json:"volcano_name"`
	// VNum is the Smithsonian volcano number, empty for a whole region.
	VNum string `json:"vnum"`
	// Code is the identifier of the volcano at its observatory, such as "ak6".
	Code            string     `json:"volcano_cd"`
	AlertLevel      AlertLevel `json:"alert_level"`
	ColorCode       ColorCode  `json:"color_code"`
	Observatory     string     `json:"obs_fullname"`
	ObservatoryCode string     `json:"obs_abbr"`
	NoticeID        string     `json:"notice_identifier"`
	NoticeTypeCode  string     `json:"notice_type_cd"`
	// NoticeURL is the page of the notice. It is set, and leads nowhere, when
	// no notice was ever sent about the volcano: check Sent.
	NoticeURL string `json:"notice_url"`
	// Sent is when the notice was sent, zero when there never was one.
	Sent Time `json:"sent_unixtime"`
}

// Info holds the facts about a US volcano.
type Info struct {
	VNum   string `json:"vnum"`
	Code   string `json:"volcano_cd"`
	Name   string `json:"volcano_name"`
	Region string `json:"region"`
	// Description is a paragraph about the volcano, missing for one in four.
	Description string `json:"boilerplate"`
	// URL is the page of the volcano at its observatory, with its spaces escaped.
	URL      string `json:"volcano_url"`
	ImageURL string `json:"volcano_image_url"`
	// Threat is the national threat assessment, such as "Very High Threat".
	Threat           string  `json:"nvews_threat"`
	ElevationMeters  float64 `json:"elevation_meters"`
	Latitude         float64 `json:"latitude"`
	Longitude        float64 `json:"longitude"`
	ICAOCoordinates  string  `json:"icao_coordinates"`
	Observatory      string  `json:"obs_fullname"`
	ObservatoryCode  string  `json:"obs_abbr"`
	ObservatoryEmail string  `json:"obs_email"`
}

func (i *Info) UnmarshalJSON(b []byte) error {
	type plain Info
	if err := json.Unmarshal(b, (*plain)(i)); err != nil {
		return err
	}
	i.URL = strings.ReplaceAll(i.URL, " ", "%20")
	return nil
}

// VONA is a Volcano Observatory Notice for Aviation, which an observatory
// sends whenever the state of a volcano changes.
type VONA struct {
	ID         string     `json:"notice_identifier"`
	VNum       string     `json:"vnum"`
	Code       string     `json:"volcano_cd"`
	Name       string     `json:"volcano_name"`
	Region     string     `json:"region"`
	AlertLevel AlertLevel `json:"alert_level"`
	ColorCode  ColorCode  `json:"color_code"`
	// Synopsis starts with the observatory, the volcano and its levels, as in
	// "HVO Kilauea YELLOW/ADVISORY - ", then says what happened.
	Synopsis        string  `json:"synopsis_complete"`
	URL             string  `json:"vona_url"`
	Observatory     string  `json:"obs_fullname"`
	ObservatoryCode string  `json:"obs_abbr"`
	Latitude        float64 `json:"latitude"`
	Longitude       float64 `json:"longitude"`
	Sent            Time    `json:"sent_unixtime"`
}

// Notice is any notice an observatory sent, about one volcano or several.
type Notice struct {
	ID string `json:"notice_identifier"`
	// Volcanoes names the volcanoes the notice is about, separated by commas.
	// It is empty for a notice about a whole region.
	Volcanoes string `json:"volcanoes"`
	// Type is the kind of notice, such as "Daily Update" or "VAN/VONA", and
	// TypeCode its two letters, "DU" or "VV".
	Type     string `json:"notice_type_title"`
	TypeCode string `json:"notice_type_cd"`
	// Category is "Scheduled Update" or "Event Response / Information Statement".
	Category        string `json:"notice_category"`
	Observatory     string `json:"obs_fullname"`
	ObservatoryCode string `json:"obs_abbr"`
	URL             string `json:"notice_url"`
	Sent            Time   `json:"sent_unixtime"`
}

// FullNotice is a notice with its text, one [Section] per volcano.
type FullNotice struct {
	ID                string     `json:"noticeId"`
	Title             string     `json:"noticeTitle"`
	Type              string     `json:"noticeType"`
	TypeCode          string     `json:"noticeTypeCd"`
	URL               string     `json:"noticeUrl"`
	Observatory       string     `json:"obsFullname"`
	ObservatoryCode   string     `json:"obs"`
	HighestAlertLevel AlertLevel `json:"noticeHighestAlertLevel"`
	HighestColorCode  ColorCode  `json:"noticeHighestColorCode"`
	// HTML is the whole notice as a page.
	HTML     string    `json:"noticeHtml"`
	Sections []Section `json:"noticeSections"`
	Sent     Time      `json:"sent_unixtime"`
}

// FullVONA is a [VONA] with the message sent to aviation.
type FullVONA struct {
	ID              string     `json:"notice_identifier"`
	Title           string     `json:"vona_title"`
	URL             string     `json:"vona_url"`
	AlertLevel      AlertLevel `json:"alert_level"`
	ColorCode       ColorCode  `json:"color_code"`
	ObservatoryCode string     `json:"obs_abbr"`
	// HTML is the message under a heading, see [FullVONA.Message].
	HTML string `json:"vona_html"`
}

// Message returns the message as it is sent: plain text in the ICAO format,
// one field a line.
func (v FullVONA) Message() string {
	_, message, _ := strings.Cut(v.HTML, "<pre>")
	message, _, _ = strings.Cut(message, "</pre>")
	return html.UnescapeString(strings.ReplaceAll(message, "\r\n", "\n"))
}

// Section is what a [FullNotice] says about one volcano.
type Section struct {
	ID         string     `json:"sectionId"`
	VNum       string     `json:"vnum"`
	Name       string     `json:"vName"`
	Region     string     `json:"region"`
	AlertLevel AlertLevel `json:"alertLevel"`
	ColorCode  ColorCode  `json:"colorCode"`
	Synopsis   string     `json:"synopsis"`
	// Summary is the text about the volcano, in HTML, and HTML the section
	// with its heading.
	Summary   string  `json:"summary"`
	HTML      string  `json:"sectionHtml"`
	URL       string  `json:"vUrl"`
	ImageURL  string  `json:"vImage"`
	Latitude  float64 `json:"lat"`
	Longitude float64 `json:"lng"`
}

// Time is a time the API gives in Unix seconds, zero when it gives 0.
type Time struct{ time.Time }

func (t *Time) UnmarshalJSON(b []byte) error {
	var sec int64
	if err := json.Unmarshal(b, &sec); err != nil {
		return err
	}
	*t = Time{}
	if sec != 0 {
		t.Time = time.Unix(sec, 0)
	}
	return nil
}

func (t Time) MarshalJSON() ([]byte, error) {
	if t.IsZero() {
		return []byte("0"), nil
	}
	return strconv.AppendInt(nil, t.Unix(), 10), nil
}
