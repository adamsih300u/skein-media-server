package playback

// modeCost orders the ways to deliver a file, lightest first.
var modeCost = map[Mode]int{Direct: 0, Remux: 1, Transcode: 2}

// Best picks the version of one title that this device plays most easily
// (ADR 0080). It returns the index of the winner and its plan.
//
// Order: direct play, then remux, then transcode. Within a mode, a copied
// audio track beats an encoded one. Then the smaller file wins. A full tie
// keeps the earlier version, so the lead wins.
func Best[T any](versions []T, plan func(T) Plan, size func(T) int64) (int, Plan) {
	best, bestPlan := -1, Plan{}
	for i, v := range versions {
		p := plan(v)
		if best < 0 || better(p, size(v), bestPlan, size(versions[best])) {
			best, bestPlan = i, p
		}
	}
	return best, bestPlan
}

func better(a Plan, aSize int64, b Plan, bSize int64) bool {
	if ca, cb := modeCost[a.Mode], modeCost[b.Mode]; ca != cb {
		return ca < cb
	}
	if ea, eb := a.Audio == Encode, b.Audio == Encode; ea != eb {
		return !ea
	}
	return aSize > 0 && (bSize <= 0 || aSize < bSize)
}
