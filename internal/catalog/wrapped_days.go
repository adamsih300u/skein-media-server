package catalog

import "time"

// DayPlays is how many plays fell on one local day.
type DayPlays struct {
	Day   time.Time
	Plays int64
}

// dayStats finds the longest run of consecutive days with a play and the
// busiest day. days must be in date order, one entry per day.
func dayStats(days []DayPlays) (streak int, busiest DayPlays) {
	run := 0
	for i, d := range days {
		if i > 0 && d.Day.Sub(days[i-1].Day) == 24*time.Hour {
			run++
		} else {
			run = 1
		}
		streak = max(streak, run)
		if d.Plays > busiest.Plays {
			busiest = d
		}
	}
	return streak, busiest
}
