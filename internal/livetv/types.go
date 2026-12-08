// Package livetv is Live TV (ADR 0022): reading tuners, playlists and
// guides, matching channels to listings, and running the live streams every
// client watches.
package livetv

import "time"

// Feed kinds.
const (
	HDHomeRun = "hdhomerun"
	M3U       = "m3u"
	XMLTV     = "xmltv"
)

// Channel is one channel as a tuner or playlist describes it.
type Channel struct {
	Key        string // identifies it within the feed across refreshes
	Number     string
	Name       string
	Group      string
	Logo       string
	URL        string
	TvgID      string
	VideoCodec string // "h264", "mpeg2video", ... or empty when unknown
}

// GuideChannel is a channel as an XMLTV guide names it.
type GuideChannel struct {
	Key   string
	Names []string
	Icon  string
}

// Program is one listing.
type Program struct {
	Channel     string
	Start, Stop time.Time
	Title       string
	Subtitle    string
	Description string
	Episode     string
	Rating      string
	Categories  []string
}
