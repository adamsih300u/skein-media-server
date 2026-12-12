// Package userlook holds one person's look: their theme, library chooser
// style and Home layout (ADR 0034). The server applies it, so every client
// agrees. The package has no database code; callers store the JSON.
package userlook

import (
	"encoding/json"
	"fmt"

	"github.com/google/uuid"
)

// Chooser is how the library chooser looks.
type Chooser string

const (
	// Tiles shows the server-drawn picture (ADR 0033).
	Tiles Chooser = "tiles"
	// Chips shows the library name on the theme's panel color.
	Chips Chooser = "chips"
)

// Entry is one library's place in the layout.
type Entry struct {
	LibraryID uuid.UUID `json:"libraryId"`
	Hidden    bool      `json:"hidden"`
	// HomeRow is nil until the person chooses, so the server default applies.
	HomeRow *bool `json:"homeRow,omitempty"`
}

// Look is what a person chooses. The zero value is the server's defaults.
type Look struct {
	// Theme is a theme id, or empty for the server's theme.
	Theme     string  `json:"theme"`
	Chooser   Chooser `json:"chooser"`
	Libraries []Entry `json:"libraries"`
	// Captions is nil until the person chooses, so the defaults apply (ADR 0037).
	Captions *Captions `json:"captions,omitempty"`
	// RecentlyAddedAll shows the all-libraries Recently added row on Home (ADR 0067).
	RecentlyAddedAll bool `json:"recentlyAddedAll,omitempty"`
	// CaptionsOn keeps subtitles on from one title to the next (ADR 0041).
	CaptionsOn bool `json:"captionsOn,omitempty"`
}

// CaptionStyle is the person's subtitle look, or the defaults.
func (l Look) CaptionStyle() Captions {
	if l.Captions == nil {
		return DefaultCaptions
	}
	return l.Captions.filled()
}

// Parse reads stored JSON. Anything unreadable gives the defaults.
func Parse(raw []byte) Look {
	var l Look
	if json.Unmarshal(raw, &l) != nil {
		return Look{}
	}
	if !l.Chooser.valid() {
		l.Chooser = Tiles
	}
	return l
}

// JSON is the stored form of l.
func (l Look) JSON() ([]byte, error) { return json.Marshal(l) }

func (c Chooser) valid() bool { return c == Tiles || c == Chips }

// Validate rejects an unknown chooser or a library listed twice. themeOK
// says whether a non-empty theme id exists.
func (l Look) Validate(themeOK func(string) bool) error {
	if !l.Chooser.valid() {
		return fmt.Errorf("unknown library chooser %q", l.Chooser)
	}
	if l.Theme != "" && !themeOK(l.Theme) {
		return fmt.Errorf("unknown theme %q", l.Theme)
	}
	if l.Captions != nil {
		if err := l.Captions.Validate(); err != nil {
			return err
		}
	}
	seen := map[uuid.UUID]bool{}
	for _, e := range l.Libraries {
		if seen[e.LibraryID] {
			return fmt.Errorf("library %s is listed twice", e.LibraryID)
		}
		seen[e.LibraryID] = true
	}
	return nil
}
