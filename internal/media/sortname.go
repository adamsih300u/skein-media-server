package media

import (
	"regexp"
	"strings"
)

var leadingArticle = regexp.MustCompile(`^(?:the|a|an)\s+`)

// SortName lowercases and drops a leading article: "The Wire" -> "wire". The
// scanner and admin edits share it, so both sort the same way.
func SortName(name string) string {
	return leadingArticle.ReplaceAllString(strings.ToLower(name), "")
}
