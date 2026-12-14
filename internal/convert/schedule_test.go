package convert

import (
	"testing"
	"time"
)

// at builds a time on a known week: Monday 2026-12-14.
func at(day time.Weekday, hm string) time.Time {
	t, _ := time.Parse("2006-01-02 15:04", "2026-12-13 "+hm) // a Sunday
	return t.AddDate(0, 0, int(day))
}

func TestNoWindowsMeansAlwaysOpen(t *testing.T) {
	if !(Profile{}).OpenAt(at(time.Monday, "12:00")) {
		t.Error("a profile with no schedule was closed")
	}
}

func TestWindowOpensOnItsDaysAndHours(t *testing.T) {
	p := Profile{Schedule: []Window{{Days: []int{1, 2}, Start: "01:00", End: "06:00"}}}
	for _, c := range []struct {
		d    time.Weekday
		hm   string
		want bool
	}{
		{time.Monday, "01:00", true}, {time.Monday, "05:59", true}, {time.Monday, "06:00", false},
		{time.Monday, "00:59", false}, {time.Wednesday, "03:00", false},
	} {
		if got := p.OpenAt(at(c.d, c.hm)); got != c.want {
			t.Errorf("%v %s: got %v", c.d, c.hm, got)
		}
	}
}

func TestWindowPastMidnightBelongsToTheDayItStarts(t *testing.T) {
	p := Profile{Schedule: []Window{{Days: []int{5}, Start: "22:00", End: "06:00"}}} // Friday night
	for _, c := range []struct {
		d    time.Weekday
		hm   string
		want bool
	}{
		{time.Friday, "23:00", true}, {time.Saturday, "05:00", true}, {time.Saturday, "06:00", false},
		{time.Friday, "05:00", false}, {time.Saturday, "23:00", false},
	} {
		if got := p.OpenAt(at(c.d, c.hm)); got != c.want {
			t.Errorf("%v %s: got %v", c.d, c.hm, got)
		}
	}
}

func TestBadWindowsAreRefused(t *testing.T) {
	for _, w := range []Window{
		{Start: "01:00", End: "02:00"},
		{Days: []int{7}, Start: "01:00", End: "02:00"},
		{Days: []int{1}, Start: "1am", End: "02:00"},
		{Days: []int{1}, Start: "03:00", End: "03:00"},
	} {
		p := Profile{Name: "x", Mode: Copy, Output: Replace, Schedule: []Window{w}}
		if p.Validate() == nil {
			t.Errorf("accepted %+v", w)
		}
	}
}
