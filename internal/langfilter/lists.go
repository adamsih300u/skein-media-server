// Package langfilter decides which spoken words are muted. Its word lists and
// matching rules are ported from Cens-arr (MIT); see NOTICE.
package langfilter

import (
	"embed"
	"strings"
)

//go:embed lists/*.txt
var listFiles embed.FS

// Category is a group of words an admin turns on or off.
type Category string

// The categories, in the order that settles a word listed in two of them.
const (
	Strong    Category = "strong"
	Mild      Category = "mild"
	Blasphemy Category = "blasphemy"
	Sexual    Category = "sexual"
	Custom    Category = "custom"
)

// Categories lists the built-in categories.
var Categories = []Category{Strong, Mild, Blasphemy, Sexual}

func list(name string) []string {
	b, err := listFiles.ReadFile("lists/" + name + ".txt")
	if err != nil {
		panic("langfilter: missing list " + name) // embedded at build time
	}
	return strings.Fields(string(b))
}

func set(words []string) map[string]bool {
	m := make(map[string]bool, len(words))
	for _, w := range words {
		m[w] = true
	}
	return m
}
