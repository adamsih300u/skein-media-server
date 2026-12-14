package convert

import (
	"errors"
	"fmt"
	"time"
)

// Window is a stretch of the week when a profile may start work (ADR 0083).
// The times are in the server's time zone. A window whose End is before its
// Start runs past midnight into the next day, and belongs to the day it
// starts on.
type Window struct {
	Days  []int  `json:"days"`  // 0 is Sunday
	Start string `json:"start"` // "15:04"
	End   string `json:"end"`
}

const clock = "15:04"

// minutes parses a clock time into minutes after midnight.
func minutes(s string) (int, error) {
	t, err := time.Parse(clock, s)
	if err != nil {
		return 0, fmt.Errorf("%q is not a time: write it as 01:30", s)
	}
	return t.Hour()*60 + t.Minute(), nil
}

func (w Window) validate() error {
	if len(w.Days) == 0 {
		return errors.New("a schedule window needs at least one day")
	}
	for _, d := range w.Days {
		if d < 0 || d > 6 {
			return fmt.Errorf("day %d is not a day of the week", d)
		}
	}
	s, err := minutes(w.Start)
	if err != nil {
		return err
	}
	e, err := minutes(w.End)
	if err != nil {
		return err
	}
	if s == e {
		return errors.New("a schedule window must start and end at different times")
	}
	return nil
}

func (w Window) hasDay(d time.Weekday) bool {
	for _, x := range w.Days {
		if time.Weekday(x) == d {
			return true
		}
	}
	return false
}

// openAt reports whether t falls inside the window.
func (w Window) openAt(t time.Time) bool {
	s, _ := minutes(w.Start)
	e, _ := minutes(w.End)
	now := t.Hour()*60 + t.Minute()
	if s < e {
		return w.hasDay(t.Weekday()) && now >= s && now < e
	}
	// Past midnight: the evening part belongs to today, the morning part to
	// the day before.
	return (w.hasDay(t.Weekday()) && now >= s) || (w.hasDay((t.Weekday()+6)%7) && now < e)
}

// OpenAt reports whether the profile may start work at t. A profile with no
// windows is always open.
func (p Profile) OpenAt(t time.Time) bool {
	if len(p.Schedule) == 0 {
		return true
	}
	for _, w := range p.Schedule {
		if w.openAt(t) {
			return true
		}
	}
	return false
}

func (p Profile) validSchedule() error {
	for _, w := range p.Schedule {
		if err := w.validate(); err != nil {
			return err
		}
	}
	return nil
}
