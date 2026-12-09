package langfilter

import (
	"testing"
	"time"
)

func TestMutes(t *testing.T) {
	m := New(Options{Categories: Categories})
	lines := ParseWebVTT([]byte("WEBVTT\n\n00:01.000 --> 00:03.000\n<i>Shit, run!</i>\n\n" +
		"00:10.000 --> 00:12.000\nOh, shit.\n\n01:00:20,000 --> 01:00:22,000\nShit.\n"))
	if len(lines) != 3 || lines[0].Text != "Shit, run!" || lines[2].StartMs != 3_620_000 {
		t.Fatalf("lines = %+v", lines)
	}
	heard := []Heard{
		{StartMs: 1200, EndMs: 1500, Text: " Shit,", Prob: 0.9},
		{StartMs: 10500, EndMs: 10800, Text: "shit", Prob: 0.2},
	}
	got := Mutes(m, heard, lines, Review{})
	var whole []int64
	for _, x := range got {
		if x.WholeLine {
			whole = append(whole, x.StartMs)
		}
	}
	// A sure match mutes only the word; an unsure or missed one, its line.
	if len(got) != 4 || len(whole) != 2 || whole[0] != 10000 || whole[1] != 3_620_000 {
		t.Fatalf("mutes = %+v", got)
	}
	undone := Mutes(m, heard, lines, Review{Unmuted: []int64{1200}})
	if !undone[0].Unmuted || len(Spans(undone)) != len(Spans(got))-1 {
		t.Fatalf("unmute not applied: %+v", undone)
	}
}

func TestRepeatedWordHeardOnceMutesBothLines(t *testing.T) {
	m := New(Options{Categories: Categories})
	heard := []Heard{{StartMs: 578260, EndMs: 578740, Text: "shit", Prob: 0.99}}
	lines := []Line{
		{StartMs: 575325, EndMs: 577792, Text: "HOLY SHIT, WE DID IT."},
		{StartMs: 577860, EndMs: 580461, Text: "[TOGETHER] HOLY SHIT, WE DID IT."},
	}
	spans := Spans(Mutes(m, heard, lines, Review{}))
	if len(spans) != 1 || spans[0].Start > ms(575325) || spans[0].End < ms(580461) {
		t.Fatalf("both lines should be muted, got %v", spans)
	}
}

func TestShift(t *testing.T) {
	in := []Line{{StartMs: 1000, EndMs: 2000, Text: "a"}}
	if got := Shift(in, 2*time.Second); got[0].StartMs != 3000 || got[0].EndMs != 4000 || in[0].StartMs != 1000 {
		t.Errorf("Shift = %+v, input %+v", got, in)
	}
	if got := Shift(in, -5*time.Second); got[0].StartMs != 0 || got[0].EndMs != 0 {
		t.Errorf("Shift past zero = %+v", got)
	}
}
