package scanner

import (
	"encoding/xml"
	"io"
	"strings"

	"github.com/adamsih300u/skein/internal/media"
)

// maxNFO bounds how much of an .nfo file is read.
const maxNFO = 1 << 20

// parseNFO pulls provider ids from a Kodi-style .nfo (Radarr's movie.nfo,
// Sonarr's tvshow.nfo). Only direct children of the root element count, so
// ids of actors or sets nested deeper are ignored. Malformed XML yields
// whatever was read before the error.
func parseNFO(r io.Reader) media.ProviderIDs {
	dec := xml.NewDecoder(io.LimitReader(r, maxNFO))
	dec.Strict = false
	dec.CharsetReader = func(_ string, in io.Reader) (io.Reader, error) { return in, nil }
	var ids media.ProviderIDs
	depth := 0
	for {
		tok, err := dec.Token()
		if err != nil { // io.EOF or malformed: keep what was read
			return ids
		}
		switch t := tok.(type) {
		case xml.StartElement:
			depth++
			if depth != 2 {
				continue
			}
			var text string
			if err := dec.DecodeElement(&text, &t); err != nil {
				return ids
			}
			depth--
			apply(&ids, strings.ToLower(t.Name.Local), attr(t, "type"), strings.TrimSpace(text))
		case xml.EndElement:
			depth--
		}
	}
}

func apply(ids *media.ProviderIDs, name, typ, v string) {
	if v == "" {
		return
	}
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
