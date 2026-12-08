package livetv

import (
	"encoding/xml"
	"errors"
	"io"
	"strconv"
	"strings"
	"time"
)

// maxPrograms bounds one guide.
const maxPrograms = 1_000_000

type xmlChannel struct {
	ID    string   `xml:"id,attr"`
	Names []string `xml:"display-name"`
	Icon  struct {
		Src string `xml:"src,attr"`
	} `xml:"icon"`
}

type xmlEpisode struct {
	System string `xml:"system,attr"`
	Value  string `xml:",chardata"`
}

type xmlProgramme struct {
	Start    string   `xml:"start,attr"`
	Stop     string   `xml:"stop,attr"`
	Channel  string   `xml:"channel,attr"`
	Title    string   `xml:"title"`
	Subtitle string   `xml:"sub-title"`
	Desc     string   `xml:"desc"`
	Category []string `xml:"category"`
	Rating   struct {
		Value string `xml:"value"`
	} `xml:"rating"`
	Episode []xmlEpisode `xml:"episode-num"`
}

// ParseXMLTV streams a guide, keeping listings that end after since.
func ParseXMLTV(r io.Reader, since time.Time) ([]GuideChannel, []Program, error) {
	dec := xml.NewDecoder(r)
	dec.CharsetReader = latin1
	var channels []GuideChannel
	var programs []Program
	isGuide := false
	for {
		tok, err := dec.Token()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, nil, err
		}
		el, ok := tok.(xml.StartElement)
		if !ok {
			continue
		}
		switch el.Name.Local {
		case "tv":
			isGuide = true
		case "channel":
			var c xmlChannel
			if err := dec.DecodeElement(&c, &el); err != nil {
				return nil, nil, err
			}
			if c.ID != "" {
				channels = append(channels, GuideChannel{Key: c.ID, Names: c.Names, Icon: c.Icon.Src})
			}
		case "programme":
			var p xmlProgramme
			if err := dec.DecodeElement(&p, &el); err != nil {
				return nil, nil, err
			}
			if listing, ok := p.program(since); ok {
				if programs = append(programs, listing); len(programs) > maxPrograms {
					return nil, nil, errors.New("the guide has more than a million listings")
				}
			}
		}
	}
	if !isGuide {
		return nil, nil, errors.New("this is not an XMLTV guide")
	}
	return channels, programs, nil
}

func (p xmlProgramme) program(since time.Time) (Program, bool) {
	start, ok1 := xmltvTime(p.Start)
	stop, ok2 := xmltvTime(p.Stop)
	if !ok1 || !ok2 || !stop.After(start) || stop.Before(since) || p.Channel == "" {
		return Program{}, false
	}
	return Program{
		Channel: p.Channel, Start: start, Stop: stop,
		Title: strings.TrimSpace(p.Title), Subtitle: strings.TrimSpace(p.Subtitle),
		Description: strings.TrimSpace(p.Desc), Episode: episode(p.Episode), Rating: p.Rating.Value, Categories: p.Category,
	}, true
}

// xmltvTime reads "20261207193000 -0500"; seconds and zone are optional and
// a missing zone means UTC.
func xmltvTime(s string) (time.Time, bool) {
	stamp, zone, _ := strings.Cut(strings.TrimSpace(s), " ")
	if len(stamp) < 12 {
		return time.Time{}, false
	}
	stamp = stamp[:min(len(stamp), 14)]
	layout := "20060102150405"[:len(stamp)]
	if zone = strings.TrimSpace(zone); zone != "" {
		layout, stamp = layout+" -0700", stamp+" "+zone
	}
	t, err := time.Parse(layout, stamp)
	return t, err == nil
}

// episode turns the zero-based "xmltv_ns" form (0.4.0/1) into "S1 E5", or
// else keeps the on-screen number.
func episode(nums []xmlEpisode) string {
	onscreen := ""
	for _, e := range nums {
		v := strings.TrimSpace(e.Value)
		if e.System == "onscreen" {
			onscreen = v
		}
		if e.System != "xmltv_ns" {
			continue
		}
		parts := strings.Split(v, ".")
		var out []string
		for i, prefix := range []string{"S", "E"} {
			if i < len(parts) {
				n, _, _ := strings.Cut(parts[i], "/")
				if k, err := strconv.Atoi(strings.TrimSpace(n)); err == nil {
					out = append(out, prefix+strconv.Itoa(k+1))
				}
			}
		}
		if len(out) > 0 {
			return strings.Join(out, " ")
		}
	}
	return onscreen
}

// latin1 covers the one other encoding guides are commonly written in.
func latin1(charset string, in io.Reader) (io.Reader, error) {
	switch strings.ToLower(charset) {
	case "iso-8859-1", "latin1", "windows-1252":
		return &latinReader{in: in}, nil
	}
	return nil, errors.New("unsupported guide encoding " + charset)
}

type latinReader struct {
	in      io.Reader
	pending []byte
}

func (l *latinReader) Read(p []byte) (int, error) {
	if len(l.pending) == 0 {
		raw := make([]byte, 4096)
		n, err := l.in.Read(raw)
		if n == 0 {
			return 0, err
		}
		for _, b := range raw[:n] {
			l.pending = append(l.pending, string(rune(b))...)
		}
	}
	n := copy(p, l.pending)
	l.pending = l.pending[n:]
	return n, nil
}
