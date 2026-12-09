package media

import (
	"strings"

	"github.com/adamsih300u/skein/internal/langcode"
)

// notMain are title words that mark an audio track as something other than
// the programme's own sound.
var notMain = []string{"commentary", "description", "descriptive"}

// IsMainAudio reports whether s is the programme's own sound, not a
// commentary or a description for the blind.
func (s Stream) IsMainAudio() bool {
	title := strings.ToLower(s.Title)
	for _, w := range notMain {
		if strings.Contains(title, w) {
			return false
		}
	}
	return true
}

// AudioIn returns the first main audio track in the language (any spelling
// langcode knows), or false when there is none or lang is empty.
func (s Streams) AudioIn(lang string) (Stream, bool) {
	want := langcode.Canon(lang)
	if want == "" {
		return Stream{}, false
	}
	for _, st := range s {
		if st.Type == Audio && st.IsMainAudio() && langcode.Canon(st.Language) == want {
			return st, true
		}
	}
	return Stream{}, false
}
