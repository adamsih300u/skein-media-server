package livetv

import (
	"strings"
	"testing"
	"time"
)

func TestParseM3U(t *testing.T) {
	list := "\ufeff#EXTM3U\n" +
		`#EXTINF:-1 tvg-id="news.us" tvg-chno="7" group-title="News, Local" tvg-logo="http://x/l.png",News, at Ten` + "\n" +
		"http://192.168.1.5/news\n" +
		"#EXTINF:-1,Sneaky\nfile:///etc/passwd\n" +
		"#EXTINF:-1,Metadata\nhttp://169.254.169.254/latest\n" +
		"#EXTINF:-1,Self\nhttp://localhost:8096/x\n" +
		"#EXTINF:-1,Multicast\nudp://@239.0.0.1:1234\n"
	got, err := ParseM3U(strings.NewReader(list))
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[1].Name != "Multicast" {
		t.Fatalf("unsafe addresses must be dropped: %+v", got)
	}
	c := got[0]
	if c.Name != "News, at Ten" || c.Key != "news.us" || c.Number != "7" || c.Group != "News, Local" {
		t.Fatalf("channel: %+v", c)
	}
	if _, err := ParseM3U(strings.NewReader("<html></html>")); err == nil {
		t.Fatal("a web page is not a playlist")
	}
}

func TestParseXMLTV(t *testing.T) {
	guide := `<?xml version="1.0" encoding="ISO-8859-1"?><tv>
	<channel id="I5.1"><display-name>5.1 WHEC</display-name></channel>
	<programme start="20261207190000 -0500" stop="20261207193000 -0500" channel="I5.1">
	 <title>Caf` + "\xe9" + `</title><episode-num system="xmltv_ns">1.4.0/1</episode-num><category>News</category></programme>
	<programme start="20200101000000" stop="20200101010000" channel="I5.1"><title>Old</title></programme></tv>`
	channels, programs, err := ParseXMLTV(strings.NewReader(guide), time.Date(2026, 12, 7, 0, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatal(err)
	}
	if len(channels) != 1 || len(programs) != 1 {
		t.Fatalf("got %d channels, %d programs", len(channels), len(programs))
	}
	p := programs[0]
	if p.Title != "Café" || p.Episode != "S2 E5" || !p.Start.Equal(time.Date(2026, 12, 8, 0, 0, 0, 0, time.UTC)) {
		t.Fatalf("program: %+v", p)
	}
	if _, _, err := ParseXMLTV(strings.NewReader("<html></html>"), time.Time{}); err == nil {
		t.Fatal("a web page is not a guide")
	}
}

func TestMatch(t *testing.T) {
	m := NewMatcher([]Listing{
		{Feed: "a", GuideChannel: GuideChannel{Key: "I5.1", Names: []string{"5.1 WHEC"}}},
		{Feed: "a", GuideChannel: GuideChannel{Key: "pbs.us", Names: []string{"PBS Kids"}}},
	})
	for _, c := range []struct {
		in   Channel
		want string
	}{
		{Channel{TvgID: "PBS.us", Name: "x"}, "pbs.us"},
		{Channel{Name: "WHEC-HD"}, "I5.1"},
		{Channel{Name: "Other", Number: "5.1"}, "I5.1"},
		{Channel{Name: "pbs kids"}, "pbs.us"},
		{Channel{Name: "Nothing", Number: "9"}, ""},
	} {
		if got, _ := m.Match(c.in); got.Key != c.want {
			t.Errorf("%+v matched %q, want %q", c.in, got.Key, c.want)
		}
	}
}

func TestBestCodec(t *testing.T) {
	if got := bestCodec("h264,640,360\nhevc,1920,1080\n"); got != "hevc" {
		t.Errorf("got %q, want the largest picture's codec", got)
	}
	if got := bestCodec(""); got != "" {
		t.Errorf("got %q, want nothing", got)
	}
}
