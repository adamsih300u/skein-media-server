package convert

import (
	"context"
	"errors"
	"testing"
)

// line is a score that falls one point per quality step.
func line(at int, score float64) Scorer {
	return func(_ context.Context, q int) (float64, error) { return score - float64(q-at), nil }
}

var x265 = SoftwareEncoder(H265)

func TestSearchFindsTheHighestPassingQuality(t *testing.T) {
	// 100 at q=16 down to 94 at q=22: 95 is the last pass at q=21.
	f, err := Search(context.Background(), x265, 95, line(16, 100))
	if err != nil {
		t.Fatal(err)
	}
	if f.Quality != 21 || f.Score < 95 {
		t.Fatalf("got q=%d score=%.1f, want q=21 and a score of at least 95", f.Quality, f.Score)
	}
	if len(f.Tried) > maxTries {
		t.Fatalf("tried %d, the bound is %d", len(f.Tried), maxTries)
	}
}

func TestSearchNeverScoresANumberTwice(t *testing.T) {
	seen := map[int]bool{}
	_, _ = Search(context.Background(), x265, 91.3, func(_ context.Context, q int) (float64, error) {
		if seen[q] {
			t.Errorf("scored %d twice", q)
		}
		seen[q] = true
		return 112 - float64(q)*1.7, nil
	})
}

func TestSearchStopsAtTheTopWhenEverythingPasses(t *testing.T) {
	f, err := Search(context.Background(), x265, 80, line(16, 99))
	if err != nil {
		t.Fatal(err)
	}
	if f.Quality != x265.Max {
		t.Fatalf("q = %d, want the top of the range %d", f.Quality, x265.Max)
	}
}

func TestSearchFailsWhenNothingReachesTheTarget(t *testing.T) {
	_, err := Search(context.Background(), x265, 97, line(16, 90))
	if err == nil {
		t.Fatal("want an error")
	}
	t.Log(err)
}

func TestSearchReturnsTheScorersError(t *testing.T) {
	boom := errors.New("boom")
	_, err := Search(context.Background(), x265, 95, func(context.Context, int) (float64, error) { return 0, boom })
	if !errors.Is(err, boom) {
		t.Fatalf("err = %v", err)
	}
}
