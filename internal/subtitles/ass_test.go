package subtitles

import "testing"

func TestASSText(t *testing.T) {
	for block, want := range map[string]string{
		"0,0,Default,,0,0,0,,Lights, camera\x00":                       "Lights, camera",
		`1,,Default,,0,0,0,,One\Ntwo\hthree`:                           "One\ntwo three",
		`2,0,Default,,0,0,0,,{\i1\b0\u0\1c&HFFFFFF&}[music]`:           "<i>[music]</i>",
		`3,0,Default,,0,0,0,,{\an8\bord2\pos(1,2)}Up {\i1}and{\i0} on`: "Up <i>and</i> on",
		`4,0,Default,,0,0,0,,{\b1}a{\i1}b{\r}c`:                        "<b>a</b><i><b>b</b></i>c",
		`5,0,Default,,0,0,0,,{\p1}m 0 0 l 10 10{\p0}Sign`:              "Sign",
		"too,short": "",
	} {
		if got := assText(block); got != want {
			t.Errorf("%q: got %q, want %q", block, got, want)
		}
	}
}
