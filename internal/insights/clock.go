package insights

import (
	"fmt"
	"time"
)

const minuteGap = time.Minute

// clock reads when and how long the listener sits down: late nights, early
// mornings, weekends and binges.
func clock(in Input) []Insight {
	plays := spaced(in.Plays)
	var out []Insight
	habit := func(id, title, headline, tail string, floor, ceil float64, match func(Play) bool) {
		part := share(plays, match)
		if s := strength(part, floor, ceil, len(plays), 30); s > 0 {
			out = append(out, Insight{
				ID: id, group: "clock", Title: title, Headline: headline, Strength: s,
				Detail: fmt.Sprintf("%s of your plays started %s.", percent(part), tail),
			})
		}
	}
	habit("night_owl", "After dark", "Night owl", "between 10 pm and 4 am", 0.25, 0.7,
		func(p Play) bool { h := p.At.Hour(); return h >= 22 || h < 4 })
	habit("early_bird", "Up with the chickens", "Early bird", "between 4 and 9 in the morning", 0.25, 0.7,
		func(p Play) bool { h := p.At.Hour(); return h >= 4 && h < 9 })
	habit("weekender", "Saving it up", "Weekend warrior", "on a Saturday or Sunday", 0.45, 0.8,
		func(p Play) bool { d := p.At.Weekday(); return d == time.Saturday || d == time.Sunday })
	return append(out, binge(plays)...)
}

// binge is the most episodes of one show in one day.
func binge(plays []Play) []Insight {
	counts := map[string]int{}
	shows := map[string]Play{}
	for _, p := range ofKind(plays, "episode") {
		key := p.At.Format(time.DateOnly) + p.RootID.String()
		counts[key]++
		shows[key] = p
	}
	key, n := top(counts)
	s := strength(float64(n), 4, 10, n, 4)
	if s == 0 {
		return nil
	}
	p := shows[key]
	return []Insight{{
		ID: "binge", group: "clock", Title: "Your biggest binge", Headline: fmt.Sprintf("%d episodes", n), Strength: s,
		Detail: fmt.Sprintf("%s, all on %s.", p.RootName, p.At.Format("January 2")), ArtID: p.RootID,
	}}
}
