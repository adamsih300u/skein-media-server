package langfilter

import "testing"

func TestBlankKeepsTimesAndMarkup(t *testing.T) {
	m := New(Options{Always: []string{"darn"}})
	in := "WEBVTT\n\n00:00:01.000 --> 00:00:02.000\nOh <i>darn</i>, not again.\nDarns!\n"
	want := "WEBVTT\n\n00:00:01.000 --> 00:00:02.000\nOh <i>****</i>, not again.\nDarns!\n"
	if got := string(Blank(m, []byte(in))); got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestBlankLeavesCleanText(t *testing.T) {
	m := New(Options{Always: []string{"darn"}})
	in := "1\n00:00:01,000 --> 00:00:02,000\nHello there.\n"
	if got := string(Blank(m, []byte(in))); got != in {
		t.Fatalf("changed clean text: %q", got)
	}
}
