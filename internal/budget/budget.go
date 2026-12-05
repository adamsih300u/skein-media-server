// Package budget is the viewing-time allowance: "N minutes per H hours" for
// an account. It holds the rules only (what counts as watched time, when the
// allowance is used up, when it frees again); storage is the catalog's job.
// Every API goes through it, so a limit means the same for every client.
package budget

import "time"

// Bounds on a limit an admin may set.
const (
	MaxMinutes     = 7 * 24 * 60
	MaxWindowHours = 7 * 24
)

// MaxGap is the longest silence between two progress reports that still
// counts as continuous viewing. Clients report every 10 seconds; a longer
// gap means a pause, a closed tab or a new session, and earns no credit.
const MaxGap = 90 * time.Second

// Limit is "Minutes of viewing per rolling Hours-hour window".
type Limit struct {
	Minutes int
	Hours   int
}

// Valid reports whether the limit is within bounds.
func (l Limit) Valid() bool {
	return l.Minutes >= 1 && l.Minutes <= MaxMinutes && l.Hours >= 1 && l.Hours <= MaxWindowHours
}

// Window is the length of the rolling window.
func (l Limit) Window() time.Duration { return time.Duration(l.Hours) * time.Hour }

// Bucket is the viewing time credited within one clock minute.
type Bucket struct {
	Minute  time.Time
	Seconds int
}

// Status is where an account stands. A nil Limit means unlimited.
type Status struct {
	Limit       *Limit
	UsedSeconds int
	// NextAt is when time frees up again; set only once the limit is reached.
	NextAt *time.Time
}

// Exhausted is true when no new title may be started.
func (s Status) Exhausted() bool {
	return s.Limit != nil && s.UsedSeconds >= s.Limit.Minutes*60
}

// LeftSeconds is what remains of the allowance; 0 when exhausted or unlimited.
func (s Status) LeftSeconds() int {
	if s.Limit == nil {
		return 0
	}
	return max(0, s.Limit.Minutes*60-s.UsedSeconds)
}

// Evaluate totals the buckets inside the window ending at now and, when the
// limit is reached, finds the moment enough old viewing ages out. buckets
// must be ordered oldest first.
func Evaluate(l *Limit, buckets []Bucket, now time.Time) Status {
	if l == nil {
		return Status{}
	}
	cutoff := now.Add(-l.Window())
	var live []Bucket
	used := 0
	for _, b := range buckets {
		if b.Minute.After(cutoff) {
			live = append(live, b)
			used += b.Seconds
		}
	}
	st := Status{Limit: l, UsedSeconds: used}
	if !st.Exhausted() {
		return st
	}
	limit := l.Minutes * 60
	for _, b := range live {
		used -= b.Seconds
		if used < limit {
			at := b.Minute.Add(l.Window())
			st.NextAt = &at
			break
		}
	}
	return st
}

// Credit is the viewing time, in whole seconds, between a client's previous
// report and this one. Only forward movement at about playing speed counts:
// a paused player (same position) or a seek back earns nothing, and a gap
// longer than MaxGap starts over.
func Credit(prevAt time.Time, prevPosMs int64, now time.Time, posMs int64) int {
	gap := now.Sub(prevAt)
	adv := posMs - prevPosMs
	if gap <= 0 || gap > MaxGap || adv <= 0 {
		return 0
	}
	ms := min(gap.Milliseconds(), adv)
	return int((ms + 500) / 1000)
}
