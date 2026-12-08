package subtitles

import "testing"

func TestSRT(t *testing.T) {
	vtt := "WEBVTT\r\n\r\nNOTE made by hand\r\n\r\nintro\r\n00:01.500 --> 00:02.000 line:0\r\nTom &amp; <i>Jerry</i>\r\n\r\n01:02:03.004 --> 01:02:04.000\r\nTwo\r\nlines\r\n"
	want := "1\n00:00:01,500 --> 00:00:02,000\nTom & <i>Jerry</i>\n\n" +
		"2\n01:02:03,004 --> 01:02:04,000\nTwo\nlines\n\n"
	if got := string(SRT([]byte(vtt))); got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}
