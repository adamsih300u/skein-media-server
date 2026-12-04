package media

import "testing"

func TestTextSubtitlesOnly(t *testing.T) {
	s := Streams{
		{Index: 0, Type: Video, Codec: "h264"},
		{Index: 1, Type: Audio, Codec: "aac"},
		{Index: 2, Type: Subtitle, Codec: "subrip"},
		{Index: 3, Type: Subtitle, Codec: "hdmv_pgs_subtitle"},
		{Index: 4, Type: Subtitle, Codec: "ass"},
	}
	text := s.Text()
	if len(text) != 2 || text[0].Index != 2 || text[1].Index != 4 {
		t.Fatalf("Text() = %+v, want indexes 2 and 4", text)
	}
	if _, ok := s.ByIndex(1, Subtitle); ok {
		t.Fatal("ByIndex matched an audio stream as a subtitle")
	}
	if st, ok := s.ByIndex(4, Subtitle); !ok || st.Codec != "ass" {
		t.Fatalf("ByIndex(4) = %+v, %v", st, ok)
	}
	if got := len(s.Of(Audio)); got != 1 {
		t.Fatalf("Of(Audio) = %d, want 1", got)
	}
}
