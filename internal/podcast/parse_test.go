package podcast

import (
	"errors"
	"strings"
	"testing"
	"time"
)

const sampleFeed = `<?xml version="1.0"?>
<rss version="2.0" xmlns:itunes="http://www.itunes.com/dtds/podcast-1.0.dtd">
<channel>
  <title> The Show </title>
  <description>About things</description>
  <itunes:author>Ann Host</itunes:author>
  <itunes:image href="https://example.com/art.jpg"/>
  <item>
    <title>Two</title><guid>g-2</guid>
    <pubDate>Tue, 03 Nov 2026 08:00:00 +0000</pubDate>
    <itunes:duration>1:02:03</itunes:duration>
    <enclosure url="https://example.com/2.mp3" type="audio/mpeg" length="1234"/>
  </item>
  <item>
    <title>One</title>
    <enclosure url="https://example.com/1.mp3" type="audio/mpeg" length="x"/>
    <itunes:duration>95</itunes:duration>
  </item>
  <item><title>No audio</title></item>
</channel></rss>`

func TestParse(t *testing.T) {
	f, err := Parse(strings.NewReader(sampleFeed))
	if err != nil {
		t.Fatal(err)
	}
	if f.Title != "The Show" || f.Author != "Ann Host" || f.ImageURL != "https://example.com/art.jpg" {
		t.Errorf("feed: %+v", f)
	}
	if len(f.Episodes) != 2 {
		t.Fatalf("episodes: %d, want 2 (an item without audio is skipped)", len(f.Episodes))
	}
	two, one := f.Episodes[0], f.Episodes[1]
	if two.GUID != "g-2" || two.DurationMs != 3723000 || two.SizeBytes != 1234 ||
		!two.Published.Equal(time.Date(2026, 11, 3, 8, 0, 0, 0, time.UTC)) {
		t.Errorf("episode two: %+v", two)
	}
	if one.GUID != "https://example.com/1.mp3" || one.DurationMs != 95000 || !one.Published.IsZero() {
		t.Errorf("episode one: %+v", one)
	}
}

func TestParseRejectsOtherDocuments(t *testing.T) {
	for _, doc := range []string{"", "<html><body>hi</body></html>", "not xml at all", `<rss><channel></channel></rss>`} {
		if _, err := Parse(strings.NewReader(doc)); !errors.Is(err, ErrNotFeed) {
			t.Errorf("Parse(%q) = %v, want ErrNotFeed", doc, err)
		}
	}
}

func TestParseDuration(t *testing.T) {
	for s, want := range map[string]int64{"": 0, "90": 90000, "1:30": 90000, "1:00:00": 3600000, "x": 0, "-5": 0} {
		if got := parseDuration(s); got != want {
			t.Errorf("parseDuration(%q) = %d, want %d", s, got, want)
		}
	}
}
