package transcode

import (
	"slices"
	"testing"
)

func TestParseChapters(t *testing.T) {
	meta := ";FFMETADATA1\ntitle=Movie\n\n" +
		"[CHAPTER]\nTIMEBASE=1/1000\nSTART=0\nEND=90000\ntitle=Opening\n\n" +
		"[CHAPTER]\nTIMEBASE=1/1000\nSTART=90000\nEND=200000\ntitle=A\\=B\n\n" +
		"[CHAPTER]\nTIMEBASE=1/90000\nSTART=18000000\nEND=19000000\n\n" +
		"[STREAM]\ntitle=x\n"
	want := []Chapter{{0, "Opening"}, {90000, "A=B"}, {200000, ""}}
	if got := ParseChapters([]byte(meta)); !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestParseChaptersNone(t *testing.T) {
	if got := ParseChapters([]byte(";FFMETADATA1\ntitle=x\n")); len(got) != 0 {
		t.Errorf("got %v, want none", got)
	}
}

func TestChaptersArgs(t *testing.T) {
	a := ChaptersArgs("/m/a.mkv")
	if i := slices.Index(a, "-f"); i < 0 || a[i+1] != "ffmetadata" || a[len(a)-1] != "pipe:1" {
		t.Errorf("args %v", a)
	}
}
