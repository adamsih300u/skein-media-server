package subtitles

import (
	"testing"

	"github.com/adamsih300u/skein/internal/media"
)

func TestPick(t *testing.T) {
	tracks := media.Streams{
		{Index: 3, Language: "fr"},
		{Index: 4, Language: "en", Forced: true},
		{Index: 5, Language: "eng"},
	}
	if got, ok := Pick(tracks); !ok || got != 5 {
		t.Errorf("Pick = %d, %v; want 5, true", got, ok)
	}
	if got, _ := Pick(media.Streams{{Index: 2, Language: "de"}, {Index: 7, Language: "es", Default: true}}); got != 7 {
		t.Errorf("default track: got %d, want 7", got)
	}
	if _, ok := Pick(nil); ok {
		t.Error("no tracks must give ok=false")
	}
}
