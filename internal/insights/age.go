package insights

import (
	"fmt"
	"slices"
	"strconv"
)

const (
	tasteAge = 18 // taste is taken to set around this age
	minDated = 5  // fewer dated plays than this say nothing
	oldest   = 99
)

// ages guesses a listening and a watching age from the middle release year:
// someone whose middle song came out in 1994 listens like a person who was 18
// then.
func ages(in Input) []Insight {
	var out []Insight
	add := func(id, title, noun string, plays []Play) {
		var years []int
		for _, p := range plays {
			if p.Released > 0 {
				years = append(years, p.Released)
			}
		}
		if len(years) < minDated {
			return
		}
		slices.Sort(years)
		middle := years[len(years)/2]
		age := min(oldest, tasteAge+max(0, in.Year-middle))
		out = append(out, Insight{
			ID: id, group: "age", Title: title, Headline: strconv.Itoa(age),
			Detail:   fmt.Sprintf("The middle of your %s came out in %d, as if you turned %d that year.", noun, middle, tasteAge),
			Strength: 0.75 + 0.25*min(1, float64(len(years))/30),
		})
	}
	add("listening_age", "Your listening age", "music", ofKind(in.Plays, "track"))
	add("watching_age", "Your watching age", "viewing", ofKind(in.Plays, "movie", "episode"))
	return out
}

// eras notices a favourite decade, or a taste for what is brand new.
func eras(in Input) []Insight {
	var dated []Play
	decades := map[int]int{}
	for _, p := range ofKind(in.Plays, "track", "movie", "episode") {
		if p.Released > 0 {
			dated = append(dated, p)
			decades[p.Released/10*10]++
		}
	}
	var out []Insight
	fresh := share(dated, func(p Play) bool { return p.Released >= in.Year-1 })
	if s := strength(fresh, 0.35, 0.8, len(dated), 20); s > 0 {
		out = append(out, Insight{
			ID: "fresh", group: "era", Title: "Hot off the press", Headline: percent(fresh), Strength: s,
			Detail: fmt.Sprintf("of what you played came out in %d or %d.", in.Year-1, in.Year),
		})
	}
	decade, n := top(decades)
	part := float64(n) / float64(max(1, len(dated)))
	// The current decade is no time machine.
	if s := strength(part, 0.4, 0.8, len(dated), 20); s > 0 && decade < in.Year/10*10 {
		out = append(out, Insight{
			ID: "decade", group: "era", Title: "Your time machine", Headline: fmt.Sprintf("The %ds", decade), Strength: s,
			Detail: fmt.Sprintf("%s of your plays came from that decade.", percent(part)),
		})
	}
	return out
}

func percent(part float64) string { return fmt.Sprintf("%.0f%%", part*100) }
