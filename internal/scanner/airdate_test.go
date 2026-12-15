package scanner

import "testing"

func TestEpisodeDate(t *testing.T) {
	cases := []struct {
		in   string
		want string
		rest string
	}{
		{"Wheel of Fortune - 2017-03-06 - Bella Italia 1", "2017-03-06", "- Bella Italia 1"},
		{"Show.2019.09.10.Teacher", "2019-09-10", "Teacher"},
		{"Show 2019 09 10", "2019-09-10", ""},
		{"Show - 2017-02-30 - Nope", "", ""},
		{"Show 1080p x264", "", ""},
	}
	for _, c := range cases {
		d, rest, ok := episodeDate(c.in)
		got := ""
		if ok {
			got = d.Format("2006-01-02")
		}
		if got != c.want || rest != c.rest {
			t.Errorf("%q: got (%q,%q)", c.in, got, rest)
		}
	}
}
