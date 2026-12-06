package catalog

import (
	"testing"
	"time"
)

func TestDayStats(t *testing.T) {
	day := func(d int) time.Time { return time.Date(2026, 12, d, 0, 0, 0, 0, time.UTC) }
	days := []DayPlays{{day(1), 3}, {day(2), 9}, {day(3), 1}, {day(7), 4}, {day(8), 2}}

	streak, busiest := dayStats(days)
	if streak != 3 || busiest.Plays != 9 || !busiest.Day.Equal(day(2)) {
		t.Errorf("streak %d, busiest %+v; want 3 and day 2 with 9 plays", streak, busiest)
	}
	if streak, busiest = dayStats(nil); streak != 0 || busiest.Plays != 0 {
		t.Errorf("no days: %d, %+v", streak, busiest)
	}
}
