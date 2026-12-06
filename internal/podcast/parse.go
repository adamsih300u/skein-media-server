// Package podcast follows podcast feeds: it fetches and parses them, keeps
// episodes in the database, downloads the audio of the latest few and serves
// it. Feeds and files are shared by every user who follows a feed; what each
// user follows and how far they listened is per user.
package podcast

import (
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"
	"time"
)

// maxFeedBytes bounds a feed document; maxEpisodes bounds how many items of
// one feed are read (the feed lists newest first).
const (
	maxFeedBytes = 10 << 20
	maxEpisodes  = 1000
)

const itunesNS = "http://www.itunes.com/dtds/podcast-1.0.dtd"

// Feed is a parsed podcast feed.
type Feed struct {
	Title, Author, Description, ImageURL string
	Episodes                             []Item
}

// Item is one feed entry that carries audio.
type Item struct {
	GUID, Title, Description string
	Published                time.Time
	DurationMs, SizeBytes    int64
	EnclosureURL, Mime       string
}

type rssDoc struct {
	Channel struct {
		Title       string `xml:"title"`
		Description string `xml:"description"`
		Author      string `xml:"http://www.itunes.com/dtds/podcast-1.0.dtd author"`
		// <image><url> and <itunes:image href>: a name without a namespace
		// matches both, so they share one field.
		Images []struct {
			URL  string `xml:"url"`
			Href string `xml:"href,attr"`
		} `xml:"image"`
		Items []rssItem `xml:"item"`
	} `xml:"channel"`
}

type rssItem struct {
	Title       string `xml:"title"`
	GUID        string `xml:"guid"`
	PubDate     string `xml:"pubDate"`
	Description string `xml:"description"`
	Duration    string `xml:"http://www.itunes.com/dtds/podcast-1.0.dtd duration"`
	Enclosure   struct {
		URL    string `xml:"url,attr"`
		Type   string `xml:"type,attr"`
		Length string `xml:"length,attr"`
	} `xml:"enclosure"`
}

// ErrNotFeed means the document is not an RSS podcast feed.
var ErrNotFeed = errors.New("podcast: not an RSS feed")

// Parse reads an RSS feed. Items without audio are skipped; an item without a
// guid is identified by its audio URL.
func Parse(r io.Reader) (Feed, error) {
	var doc rssDoc
	dec := xml.NewDecoder(io.LimitReader(r, maxFeedBytes))
	dec.Strict = false
	if err := dec.Decode(&doc); err != nil {
		return Feed{}, fmt.Errorf("%w: %v", ErrNotFeed, err)
	}
	c := doc.Channel
	if strings.TrimSpace(c.Title) == "" && len(c.Items) == 0 {
		return Feed{}, ErrNotFeed
	}
	f := Feed{
		Title: strings.TrimSpace(c.Title), Author: strings.TrimSpace(c.Author),
		Description: strings.TrimSpace(c.Description),
	}
	for _, im := range c.Images {
		if f.ImageURL = strings.TrimSpace(im.Href + im.URL); f.ImageURL != "" {
			break
		}
	}
	for _, it := range c.Items {
		if len(f.Episodes) == maxEpisodes {
			break
		}
		if e, ok := it.episode(); ok {
			f.Episodes = append(f.Episodes, e)
		}
	}
	return f, nil
}

func (it rssItem) episode() (Item, bool) {
	url := strings.TrimSpace(it.Enclosure.URL)
	if url == "" {
		return Item{}, false
	}
	e := Item{
		GUID: strings.TrimSpace(it.GUID), Title: strings.TrimSpace(it.Title),
		Description: strings.TrimSpace(it.Description), EnclosureURL: url,
		Mime: strings.TrimSpace(it.Enclosure.Type), Published: parseDate(it.PubDate),
		DurationMs: parseDuration(it.Duration),
	}
	e.SizeBytes, _ = strconv.ParseInt(strings.TrimSpace(it.Enclosure.Length), 10, 64)
	if e.GUID == "" {
		e.GUID = url
	}
	return e, true
}

var dateLayouts = []string{
	time.RFC1123Z, time.RFC1123, "Mon, 2 Jan 2006 15:04:05 -0700", "Mon, 2 Jan 2006 15:04:05 MST",
	"2 Jan 2006 15:04:05 -0700", time.RFC3339,
}

// parseDate reads a feed date; an unreadable one is the zero time, which the
// store replaces with the time the episode was first seen.
func parseDate(s string) time.Time {
	s = strings.TrimSpace(s)
	for _, l := range dateLayouts {
		if t, err := time.Parse(l, s); err == nil {
			return t.UTC()
		}
	}
	return time.Time{}
}

// parseDuration reads "1:02:03", "02:03" or plain seconds, as milliseconds.
func parseDuration(s string) int64 {
	var secs float64
	for _, part := range strings.Split(strings.TrimSpace(s), ":") {
		v, err := strconv.ParseFloat(strings.TrimSpace(part), 64)
		if err != nil || v < 0 {
			return 0
		}
		secs = secs*60 + v
	}
	return int64(secs * 1000)
}
