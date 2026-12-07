package insights

import (
	"testing"
	"time"

	"github.com/google/uuid"
)

func plays(kind string, n, released int, at time.Time, gap time.Duration) []Play {
	out := make([]Play, n)
	for i := range out {
		out[i] = Play{
			Kind: kind, ItemID: uuid.New(), RootID: uuid.New(), Released: released,
			At: at.Add(time.Duration(i) * gap),
		}
	}
	return out
}

func find(list []Insight, id string) (Insight, bool) {
	for _, i := range list {
		if i.ID == id {
			return i, true
		}
	}
	return Insight{}, false
}

var noon = time.Date(2026, 3, 4, 12, 0, 0, 0, time.UTC) // a Wednesday

func TestAge(t *testing.T) {
	got := Build(Input{Year: 2026, Plays: plays("track", 40, 1994, noon, 24*time.Hour)})
	if age, ok := find(got, "listening_age"); !ok || age.Headline != "50" || age.Strength != 1 {
		t.Errorf("listening age: %+v, %v", age, ok)
	}
	if got[0].ID != "listening_age" {
		t.Errorf("the age should lead: %+v", got)
	}
	if _, ok := find(got, "watching_age"); ok {
		t.Error("a watching age with nothing watched")
	}
	few := Build(Input{Year: 2026, Plays: plays("track", minDated-1, 1994, noon, time.Hour)})
	if _, ok := find(few, "listening_age"); ok {
		t.Error("an age from too few plays")
	}
}

func TestNothingToSay(t *testing.T) {
	if got := Build(Input{Year: 2026}); got == nil || len(got) != 0 {
		t.Errorf("want an empty list, got %#v", got)
	}
}

func TestBingeIgnoresMarkedSeasons(t *testing.T) {
	show := uuid.New()
	season := func(gap time.Duration) []Play {
		p := plays("episode", 8, 2020, noon, gap)
		for i := range p {
			p[i].RootID = show
		}
		return p
	}
	if _, ok := find(Build(Input{Year: 2026, Plays: season(time.Millisecond)}), "binge"); ok {
		t.Error("marking a season watched counted as a binge")
	}
	if b, ok := find(Build(Input{Year: 2026, Plays: season(40 * time.Minute)}), "binge"); !ok || b.Headline != "8 episodes" {
		t.Errorf("binge: %+v, %v", b, ok)
	}
}

func TestPickLimits(t *testing.T) {
	var all []Insight
	for i, g := range []string{"a", "a", "a", "b", "c", "d", "e", "f"} {
		all = append(all, Insight{ID: string(rune('a' + i)), group: g, Strength: 1 - float64(i)/10})
	}
	got := pick(all)
	if len(got) != maxShown || got[2].ID != "d" {
		t.Errorf("pick: %+v", got)
	}
}

func TestStrength(t *testing.T) {
	if strength(0.1, 0.2, 0.6, 100, 10) != 0 || strength(0.9, 0.2, 0.6, 100, 10) != 1 || strength(0.9, 0.2, 0.6, 5, 10) != 0.5 {
		t.Error("strength")
	}
}
