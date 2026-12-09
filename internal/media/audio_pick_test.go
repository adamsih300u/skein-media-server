package media

import "testing"

func TestAudioIn(t *testing.T) {
	s := Streams{
		{Index: 0, Type: Video, Codec: "h264"},
		{Index: 1, Type: Audio, Language: "fre", Default: true},
		{Index: 2, Type: Audio, Language: "eng", Title: "Director's Commentary"},
		{Index: 3, Type: Audio, Language: "eng", Title: "Surround"},
		{Index: 4, Type: Audio, Language: "und"},
	}
	cases := []struct {
		lang string
		want int
		ok   bool
	}{
		{"en", 3, true},
		{"eng", 3, true},
		{"fr", 1, true},
		{"de", 0, false},
		{"", 0, false},
		{"und", 0, false},
	}
	for _, c := range cases {
		got, ok := s.AudioIn(c.lang)
		if ok != c.ok || (ok && got.Index != c.want) {
			t.Errorf("AudioIn(%q) = %d, %v; want %d, %v", c.lang, got.Index, ok, c.want, c.ok)
		}
	}
}
