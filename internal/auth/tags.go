package auth

import (
	"slices"
	"strings"
)

// maxTags bounds one list, so a request can't bloat every session.
const maxTags = 100

// NormalizeTags lowercases, trims and de-duplicates a tag list, dropping
// empty entries and anything that could break the settings encoding. The
// result is sorted and never nil.
func NormalizeTags(in []string) []string {
	out := make([]string, 0, len(in))
	for _, t := range in {
		t = strings.ToLower(strings.TrimSpace(t))
		if t == "" || strings.ContainsRune(t, '\x1f') || slices.Contains(out, t) {
			continue
		}
		out = append(out, t)
		if len(out) == maxTags {
			break
		}
	}
	slices.Sort(out)
	return out
}
