package langfilter

import "slices"

// phrase is an exclamation. Only the words at the mute positions are silenced,
// so "oh my god" keeps "oh my".
type phrase struct {
	words []string
	mute  []int
}

var phrases = []phrase{
	{[]string{"god", "damn"}, []int{0, 1}},
	{[]string{"god", "damn", "it"}, []int{0, 1}},
	{[]string{"jesus", "christ"}, []int{0, 1}},
	{[]string{"jesus", "h", "christ"}, []int{0, 2}},
	{[]string{"oh", "my", "god"}, []int{2}},
	{[]string{"my", "god"}, []int{1}},
	{[]string{"oh", "god"}, []int{1}},
	{[]string{"for", "god's", "sake"}, []int{1}},
	{[]string{"for", "christ's", "sake"}, []int{1}},
	{[]string{"for", "the", "love", "of", "god"}, []int{4}},
	{[]string{"swear", "to", "god"}, []int{2}},
	{[]string{"god", "almighty"}, []int{0}},
	{[]string{"christ", "almighty"}, []int{0}},
	{[]string{"holy", "christ"}, []int{1}},
	{[]string{"sweet", "jesus"}, []int{1}},
	{[]string{"jesus", "wept"}, []int{0}},
}

// Said alone these read as exclamations, unless the talk around them is
// reverent.
var soloNames = []string{"jesus", "christ", "christsake"}

// phraseAt returns the longest phrase that starts at i.
func phraseAt(norm []string, i int) (best phrase, ok bool) {
	for _, p := range phrases {
		end := i + len(p.words)
		if end <= len(norm) && len(p.words) > len(best.words) && slices.Equal(norm[i:end], p.words) {
			best, ok = p, true
		}
	}
	return best, ok
}
