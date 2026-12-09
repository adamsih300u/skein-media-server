package userlook

import "fmt"

// Captions is how subtitles look in every player (ADR 0037).
type Captions struct {
	// Position is the distance from the bottom of the picture, in percent of its height.
	Position   int    `json:"position"`
	Size       string `json:"size"`
	Background string `json:"background"`
	Color      string `json:"color"`
}

// DefaultCaptions sits above the picture's edge, where players and TVs crop.
var DefaultCaptions = Captions{Position: 10, Size: "medium", Background: "shadow", Color: "white"}

var (
	captionSizes       = []string{"small", "medium", "large", "xlarge"}
	captionBackgrounds = []string{"none", "shadow", "box"}
	captionColors      = []string{"white", "yellow"}
)

// MaxCaptionPosition is the highest Position a person can save.
const MaxCaptionPosition = 40

func oneOf(v string, set []string) bool {
	for _, s := range set {
		if s == v {
			return true
		}
	}
	return false
}

// filled replaces any unset or unknown field with its default.
func (c Captions) filled() Captions {
	d := DefaultCaptions
	if c.Position < 0 || c.Position > MaxCaptionPosition {
		c.Position = d.Position
	}
	if !oneOf(c.Size, captionSizes) {
		c.Size = d.Size
	}
	if !oneOf(c.Background, captionBackgrounds) {
		c.Background = d.Background
	}
	if !oneOf(c.Color, captionColors) {
		c.Color = d.Color
	}
	return c
}

// Validate rejects a value outside its range or list.
func (c Captions) Validate() error {
	switch {
	case c.Position < 0 || c.Position > MaxCaptionPosition:
		return fmt.Errorf("caption position must be 0 to %d", MaxCaptionPosition)
	case !oneOf(c.Size, captionSizes):
		return fmt.Errorf("unknown caption size %q", c.Size)
	case !oneOf(c.Background, captionBackgrounds):
		return fmt.Errorf("unknown caption background %q", c.Background)
	case !oneOf(c.Color, captionColors):
		return fmt.Errorf("unknown caption color %q", c.Color)
	}
	return nil
}
