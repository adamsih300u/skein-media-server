package convert

import (
	"context"
	"fmt"
	"math"
)

const (
	// maxTries bounds the encodes a search runs. Each one is a full set of
	// samples, so the bound is the cost.
	maxTries = 8
	// slack is how far above the target a passing score may be before the
	// search stops: a closer result saves little.
	slack = 0.5
	// slope is the VMAF points one quality step costs, before two scores
	// give a real one. It is a typical value for CRF and QP alike.
	slope = 1.0
)

// Try is one quality the search scored.
type Try struct {
	Quality int     `json:"quality"`
	Score   float64 `json:"score"`
}

// Found is what a search settled on.
type Found struct {
	Quality int     // the highest quality number that reaches the target
	Score   float64 // its score
	Tried   []Try
}

// best is the highest score tried.
func (f Found) best() float64 {
	b := 0.0
	for _, t := range f.Tried {
		b = max(b, t.Score)
	}
	return b
}

// Scorer encodes the samples at quality q and returns their mean VMAF.
type Scorer func(ctx context.Context, q int) (float64, error)

// Search finds the highest quality number whose score reaches target: the
// smallest file that still meets it. Scores fall as the number rises, so it
// narrows a bracket by interpolation, and stops when the bracket is one step
// wide, a score lands within slack of the target, or maxTries run out.
func Search(ctx context.Context, e Encoder, target float64, score Scorer) (Found, error) {
	var f Found
	scores := map[int]float64{}
	pass, fail := -1, -1 // the highest passing and the lowest failing number
	q := min(max(e.Start, e.Min), e.Max)
	for len(f.Tried) < maxTries {
		if err := ctx.Err(); err != nil {
			return f, err
		}
		s, err := score(ctx, q)
		if err != nil {
			return f, err
		}
		scores[q] = s
		f.Tried = append(f.Tried, Try{q, s})
		if s >= target {
			pass = max(pass, q)
		} else if fail < 0 || q < fail {
			fail = q
		}
		if q == pass && s-target <= slack {
			break
		}
		next, ok := nextQuality(e, target, scores, pass, fail)
		if !ok {
			break
		}
		q = next
	}
	if pass < 0 {
		return f, fmt.Errorf("no setting of %s reaches VMAF %.0f: the best is %.1f. Lower the target or use a CRF profile", e.Name, target, f.best())
	}
	f.Quality, f.Score = pass, scores[pass]
	return f, nil
}

// nextQuality picks the next number to score. It never repeats one: inside a
// bracket it stays strictly between the ends, and outside one it moves away
// from the side already seen.
func nextQuality(e Encoder, target float64, scores map[int]float64, pass, fail int) (int, bool) {
	switch {
	case pass >= 0 && fail >= 0:
		if fail-pass <= 1 {
			return 0, false
		}
		return min(max(interpolate(pass, scores[pass], fail, scores[fail], target), pass+1), fail-1), true
	case pass >= 0:
		if pass >= e.Max {
			return 0, false
		}
		return min(pass+steps(scores[pass]-target), e.Max), true
	default:
		if fail <= e.Min {
			return 0, false
		}
		return max(fail-steps(target-scores[fail]), e.Min), true
	}
}

// steps is how many quality numbers cover a gap of VMAF points, at least one.
func steps(gap float64) int { return max(1, int(math.Ceil(gap/slope))) }

// interpolate returns the number where the line through two scores meets the
// target, rounded toward the passing end.
func interpolate(qa int, sa float64, qb int, sb float64, target float64) int {
	if sa == sb {
		return (qa + qb) / 2
	}
	return qa + int((sa-target)/(sa-sb)*float64(qb-qa))
}
