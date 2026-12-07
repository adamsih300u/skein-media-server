package insights

import (
	"fmt"

	"github.com/google/uuid"
)

// loyalty is about sticking with favourites, or never settling.
func loyalty(in Input) []Insight {
	var out []Insight
	tracks := ofKind(in.Plays, "track")

	if p, n := favourite(tracks, func(p Play) uuid.UUID { return p.ItemID }); n > 0 {
		if s := strength(float64(n), 10, 50, n, 10); s > 0 {
			out = append(out, Insight{
				ID: "on_repeat", group: "loyalty", Title: "On repeat", Headline: p.Name, Strength: s, ArtID: p.ArtID,
				Detail: fmt.Sprintf("You played it %d times.", n),
			})
		}
	}
	p, n := favourite(tracks, func(p Play) uuid.UUID { return p.RootID })
	part := float64(n) / float64(max(1, len(tracks)))
	if s := strength(part, 0.2, 0.6, len(tracks), 40); s > 0 && p.RootName != "" {
		out = append(out, Insight{
			ID: "loyal", group: "loyalty", Title: "Number one fan", Headline: p.RootName, Strength: s, ArtID: p.RootID,
			Detail: fmt.Sprintf("%s of your songs were theirs.", percent(part)),
		})
	}
	artists := map[uuid.UUID]bool{}
	for _, t := range tracks {
		artists[t.RootID] = true
	}
	spread := float64(len(artists)) / float64(max(1, len(tracks)))
	if s := strength(spread, 0.3, 0.7, len(tracks), 60); s > 0 {
		out = append(out, Insight{
			ID: "explorer", group: "loyalty", Title: "Never the same twice", Headline: "Explorer", Strength: s,
			Detail: fmt.Sprintf("You heard %d different artists.", len(artists)),
		})
	}
	if m, n := favourite(ofKind(in.Plays, "movie"), func(p Play) uuid.UUID { return p.ItemID }); n > 0 {
		if s := strength(float64(n), 3, 8, n, 3); s > 0 {
			out = append(out, Insight{
				ID: "comfort", group: "loyalty", Title: "Your comfort movie", Headline: m.Name, Strength: s, ArtID: m.ArtID,
				Detail: fmt.Sprintf("You watched it %d times.", n),
			})
		}
	}
	return out
}

// favourite is the play whose key comes up most, and how often.
func favourite(plays []Play, key func(Play) uuid.UUID) (Play, int) {
	counts := map[string]int{}
	seen := map[string]Play{}
	for _, p := range plays {
		if id := key(p); id != uuid.Nil {
			counts[id.String()]++
			seen[id.String()] = p
		}
	}
	k, n := top(counts)
	return seen[k], n
}
