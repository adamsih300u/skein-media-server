package insights

import (
	"fmt"
	"slices"
)

var kidRatings = []string{"G", "PG", "TV-Y", "TV-Y7", "TV-G", "TV-PG"}

// taste reads what is on screen: genres, age ratings and review scores.
func taste(in Input) []Insight {
	var out []Insight
	screen := ofKind(in.Plays, "movie", "episode")

	genres := map[string]int{}
	tagged := 0
	for _, p := range screen {
		if len(p.Genres) > 0 {
			tagged++
		}
		for _, g := range p.Genres {
			genres[g]++
		}
	}
	genre, n := top(genres)
	part := float64(n) / float64(max(1, tagged))
	if s := strength(part, 0.45, 0.85, tagged, 20); s > 0 {
		out = append(out, Insight{
			ID: "screen_genre", group: "taste", Title: "You know what you like", Headline: genre, Strength: s,
			Detail: fmt.Sprintf("%s of what you watched was tagged %s.", percent(part), genre),
		})
	}

	var rated []Play
	for _, p := range screen {
		if p.ContentRating != "" && p.ContentRating != "NR" {
			rated = append(rated, p)
		}
	}
	family := share(rated, func(p Play) bool { return slices.Contains(kidRatings, p.ContentRating) })
	if s := strength(family, 0.6, 0.95, len(rated), 20); s > 0 {
		out = append(out, Insight{
			ID: "family", group: "taste", Title: "Fit for all ages", Headline: "Family night", Strength: s,
			Detail: fmt.Sprintf("%s of your rated viewing was PG or gentler.", percent(family)),
		})
	}

	var sum float64
	scored := 0
	for _, p := range ofKind(in.Plays, "movie") {
		if p.Score > 0 {
			sum += p.Score
			scored++
		}
	}
	mean := sum / float64(max(1, scored))
	detail := fmt.Sprintf("Your movies averaged %.1f out of 10.", mean)
	if s := strength(mean, 7, 8.5, scored, 8); s > 0 {
		out = append(out, Insight{ID: "critic", group: "taste", Title: "Only the good stuff", Headline: "Critic's choice", Detail: detail, Strength: s})
	}
	if s := strength(10-mean, 4.2, 6, scored, 8); s > 0 {
		out = append(out, Insight{ID: "cult", group: "taste", Title: "Critics be damned", Headline: "Cult classics", Detail: detail, Strength: s})
	}
	return out
}

// stars names the actor who turned up in the most different titles.
func stars(in Input) []Insight {
	if len(in.Stars) == 0 {
		return nil
	}
	first := in.Stars[0]
	s := strength(float64(first.Titles), 3, 8, first.Titles, 3)
	if s == 0 {
		return nil
	}
	detail := fmt.Sprintf("In %d different titles you watched.", first.Titles)
	if len(in.Stars) > 1 {
		detail += fmt.Sprintf(" Runner-up: %s, with %d.", in.Stars[1].Name, in.Stars[1].Titles)
	}
	return []Insight{{ID: "star", group: "people", Title: "You kept running into", Headline: first.Name, Detail: detail, Strength: s}}
}
