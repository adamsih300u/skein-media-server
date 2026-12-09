package langfilter

import (
	"strings"
	"testing"
	"time"
)

func heard(line string) []Word {
	var out []Word
	for i, w := range strings.Fields(line) {
		at := time.Duration(i) * time.Second
		out = append(out, Word{Text: w, Start: at, End: at + 500*time.Millisecond})
	}
	return out
}

func muted(line string, o Options) string {
	var out []string
	for _, h := range New(o).Find(heard(line)) {
		out = append(out, normalize(h.Text))
	}
	return strings.Join(out, " ")
}

func TestFind(t *testing.T) {
	all := Options{Categories: Categories}
	for line, want := range map[string]string{
		"Shit, that was a fucking mess.":        "shit fucking",
		"The assassin passed the class cockpit": "",
		"damning evidence from a cocky witness": "",
		"Oh my God!":                            "god",
		"God damn it":                           "god damn",
		"We pray to Jesus Christ our Lord":      "",
		"Jesus, look out":                       "jesus",
		"Those bitches":                         "bitches",
	} {
		if got := muted(line, all); got != want {
			t.Errorf("%q muted %q, want %q", line, got, want)
		}
	}
}

func TestOptions(t *testing.T) {
	got := muted("hell no you fucking dork", Options{Categories: []Category{Strong}, Always: []string{"Dork"}})
	if got != "fucking dork" {
		t.Errorf("muted %q", got)
	}
	if got := muted("Dick said hell", Options{Categories: Categories, Never: []string{"dick"}}); got != "hell" {
		t.Errorf("never list: muted %q", got)
	}
}

func TestSpansAndFilter(t *testing.T) {
	hit := func(a, b int) Mute {
		return Mute{StartMs: int64(a), EndMs: int64(b)}
	}
	spans := Spans([]Mute{hit(5000, 5300), hit(50, 400), hit(5500, 5900)})
	want := []Span{{0, 600 * time.Millisecond}, {4800 * time.Millisecond, 6100 * time.Millisecond}}
	if len(spans) != 2 || spans[0] != want[0] || spans[1] != want[1] {
		t.Fatalf("spans %v", spans)
	}
	if got := AudioFilter(spans); got != "volume=0:enable='between(t,0.000,0.600)+between(t,4.800,6.100)'" {
		t.Errorf("filter %s", got)
	}
	if got := strings.Count(AudioFilter(make([]Span, perFilter*2+1)), "volume="); got != 3 {
		t.Errorf("chained %d filters", got)
	}
	if AudioFilter(nil) != "" {
		t.Error("no spans must give no filter")
	}
}

func TestWholeLineMuteRunsLongerAfterTheCue(t *testing.T) {
	spans := Spans([]Mute{{StartMs: 10000, EndMs: 12000, WholeLine: true}})
	if len(spans) != 1 || spans[0].Start != 9800*time.Millisecond || spans[0].End != 13000*time.Millisecond {
		t.Fatalf("got %v, want 9.8s to 13s", spans)
	}
}
