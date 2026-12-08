// Package nfo reads and writes Kodi-style .nfo files. Reading and writing
// share it, so both agree on which element holds which value.
package nfo

import (
	"encoding/xml"
	"io"
	"slices"
	"strconv"
	"strings"

	"github.com/adamsih300u/skein/internal/media"
)

// MaxSize bounds how much of an .nfo file is read.
const MaxSize = 1 << 20

// maxCast bounds the cast kept per item.
const maxCast = 20

// Doc is what one .nfo file says: provider ids and descriptive text.
type Doc struct {
	IDs  media.ProviderIDs
	Meta media.Metadata
}

// Merge fills d's empty fields from o. One item can have several .nfo files
// (a multi-episode file), and the first one read wins field by field.
func (d Doc) Merge(o Doc) Doc {
	return Doc{IDs: d.IDs.Merge(o.IDs), Meta: d.Meta.Merge(o.Meta)}
}

// Parse reads a Kodi-style .nfo (Radarr's movie.nfo, Sonarr's tvshow.nfo
// and per-episode files). Only direct children of the root element count, so
// ids and names nested deeper are ignored, apart from actors. Malformed XML
// yields whatever was read before the error.
func Parse(r io.Reader) Doc {
	dec := xml.NewDecoder(io.LimitReader(r, MaxSize))
	dec.Strict = false
	dec.CharsetReader = func(_ string, in io.Reader) (io.Reader, error) { return in, nil }
	var doc Doc
	depth := 0
	for {
		tok, err := dec.Token()
		if err != nil { // io.EOF or malformed: keep what was read
			return doc
		}
		switch t := tok.(type) {
		case xml.StartElement:
			depth++
			if depth != 2 {
				continue
			}
			name := strings.ToLower(t.Name.Local)
			if name == "actor" {
				var a struct {
					Name string `xml:"name"`
					Role string `xml:"role"`
				}
				if err := dec.DecodeElement(&a, &t); err != nil {
					return doc
				}
				depth--
				doc.addActor(a.Name, a.Role)
				continue
			}
			var text string
			if err := dec.DecodeElement(&text, &t); err != nil {
				return doc
			}
			depth--
			doc.apply(name, attr(t, "type"), strings.TrimSpace(text))
		case xml.EndElement:
			depth--
		}
	}
}

func (d *Doc) addActor(name, role string) {
	name = strings.TrimSpace(name)
	if name != "" && len(d.Meta.Cast) < maxCast {
		d.Meta.Cast = append(d.Meta.Cast, media.Person{Name: name, Role: strings.TrimSpace(role)})
	}
}

func (d *Doc) apply(name, typ, v string) {
	if v == "" {
		return
	}
	m := &d.Meta
	switch name {
	case "title":
		set(&m.Title, v)
	case "sorttitle":
		set(&m.SortTitle, v)
	case "year":
		if n, err := strconv.Atoi(v); err == nil && n > 0 && n <= 3000 && m.Year == 0 {
			m.Year = int32(n)
		}
	case "plot":
		m.Overview = v
	case "outline":
		set(&m.Overview, v) // plot wins when both are present, in either order
	case "tagline":
		set(&m.Tagline, v)
	case "genre":
		m.Genres = append(m.Genres, v)
	case "tag":
		if t := strings.ToLower(v); !slices.Contains(m.Tags, t) {
			m.Tags = append(m.Tags, t)
		}
	case "studio":
		set(&m.Studio, v)
	case "mpaa", "certification":
		set(&m.ContentRating, strings.TrimPrefix(v, "Rated "))
	case "premiered", "releasedate", "aired":
		set(&m.Premiered, isoDate(v))
	case "rating":
		if f, err := strconv.ParseFloat(v, 64); err == nil && f > 0 && f <= 10 && m.Rating == 0 {
			m.Rating = f
		}
	default:
		applyID(&d.IDs, name, typ, v)
	}
}

// isoDate keeps a YYYY-MM-DD prefix and drops anything else.
func isoDate(v string) string {
	if len(v) >= 10 && v[4] == '-' && v[7] == '-' {
		return v[:10]
	}
	return ""
}

func applyID(ids *media.ProviderIDs, name, typ, v string) {
	if name == "uniqueid" {
		name = strings.ToLower(typ) + "id"
	}
	switch name {
	case "tmdbid":
		set(&ids.TMDB, v)
	case "imdbid", "imdb_id":
		set(&ids.IMDB, v)
	case "tvdbid":
		set(&ids.TVDB, v)
	case "id":
		if strings.HasPrefix(v, "tt") {
			set(&ids.IMDB, v)
		}
	}
}

func set(dst *string, v string) {
	if *dst == "" {
		*dst = v
	}
}

func attr(e xml.StartElement, name string) string {
	for _, a := range e.Attr {
		if strings.EqualFold(a.Name.Local, name) {
			return a.Value
		}
	}
	return ""
}
