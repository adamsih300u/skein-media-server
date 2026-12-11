package backup

import (
	"strings"
	"testing"
	"time"
)

func TestParseMajor(t *testing.T) {
	for in, want := range map[string]int{
		"pg_dump (PostgreSQL) 18.7\n": 18, "pg_dump (PostgreSQL) 19beta1": 19, "pg_dump (PostgreSQL) 9.6.24": 9, "": 0, "nothing": 0,
	} {
		if got := ParseMajor(in); got != want {
			t.Errorf("%q: got %d, want %d", in, got, want)
		}
	}
}

func TestWarning(t *testing.T) {
	if w := (Versions{Server: 18, Client: 18}).Warning(); w != "" {
		t.Errorf("equal: %q", w)
	}
	if w := (Versions{Server: 18, Client: 19}).Warning(); w != "" {
		t.Errorf("newer client: %q", w)
	}
	if w := (Versions{Server: 18, Client: 16}).Warning(); !strings.Contains(w, "PG_MAJOR=18") {
		t.Errorf("older client: %q", w)
	}
	if w := (Versions{Server: 18}).Warning(); !strings.Contains(w, "missing") {
		t.Errorf("no client: %q", w)
	}
}

func TestNoticeExpires(t *testing.T) {
	day := time.Date(2026, 12, 11, 0, 0, 0, 0, time.UTC)
	if n := noticeText("16 18 2026-12-11", day.Add(48*time.Hour)); !strings.Contains(n, "from version 16 to version 18") {
		t.Errorf("fresh: %q", n)
	}
	if n := noticeText("16 18 2026-12-11", day.AddDate(0, 0, 31)); n != "" {
		t.Errorf("old: %q", n)
	}
	if n := noticeText("junk", day); n != "" {
		t.Errorf("junk: %q", n)
	}
}
