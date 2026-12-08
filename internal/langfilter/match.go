package langfilter

import (
	"slices"
	"strings"
	"time"
	"unicode"
)

// Word is one heard word and when it was said.
type Word struct {
	Text       string
	Start, End time.Duration
	// Prob is how sure the speech engine is, from 0 to 1.
	Prob float64
}

// Hit is one word to mute. Review marks a judgement call worth a listen.
type Hit struct {
	Word
	Category Category
	Review   bool
}

// Options are the admin's choices.
type Options struct {
	Categories []Category
	Always     []string // muted in addition to the categories
	Never      []string // never muted, in addition to the built-in list
}

// Matcher finds the words to mute.
type Matcher struct {
	words     map[string]Category
	never     map[string]bool
	reverent  map[string]bool
	blasphemy bool
}

// Only plurals and possessives are added to a listed word. Other endings turn
// short words into ordinary ones, such as "cocky" or "damning".
var suffixes = []string{"", "s", "es", "'s"}

// New builds a Matcher.
func New(o Options) *Matcher {
	m := &Matcher{words: map[string]Category{}, reverent: set(list("reverent")), never: set(list("never"))}
	add := func(w string, c Category) {
		if _, ok := m.words[w]; !ok {
			m.words[w] = c
		}
	}
	for _, c := range Categories {
		if !slices.Contains(o.Categories, c) {
			continue
		}
		for _, w := range list(string(c)) {
			for _, s := range suffixes {
				add(w+s, c)
			}
		}
		if c == Blasphemy {
			m.blasphemy = true
			for _, w := range soloNames {
				add(w, c)
			}
		}
	}
	for _, w := range o.Always {
		if w = normalize(w); w != "" {
			m.words[w] = Custom
		}
	}
	for _, w := range o.Never {
		m.never[normalize(w)] = true
	}
	for w := range m.never {
		delete(m.words, w)
	}
	return m
}

// normalize turns heard text such as "Fucking," into "fucking".
func normalize(s string) string {
	s = strings.NewReplacer("‘", "'", "’", "'", "ʼ", "'").Replace(strings.ToLower(s))
	return strings.TrimFunc(s, func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsNumber(r) && r != '\''
	})
}

// Find returns the words to mute, in the order they were said.
func (m *Matcher) Find(words []Word) []Hit {
	norm := make([]string, len(words))
	for i, w := range words {
		norm[i] = normalize(w.Text)
	}
	var hits []Hit
	for i := 0; i < len(norm); i++ {
		if m.blasphemy {
			if p, ok := phraseAt(norm, i); ok {
				reverent := (slices.Contains(p.words, "jesus") || slices.Contains(p.words, "christ")) && m.reverentNear(norm, i, 3)
				for _, off := range p.mute {
					if !reverent && !m.never[norm[i+off]] {
						hits = append(hits, Hit{Word: words[i+off], Category: Blasphemy, Review: true})
					}
				}
				i += len(p.words) - 1
				continue
			}
		}
		c, ok := m.words[norm[i]]
		if !ok {
			continue
		}
		solo := c == Blasphemy && slices.Contains(soloNames, norm[i])
		if solo && m.reverentNear(norm, i, 4) {
			continue
		}
		hits = append(hits, Hit{Word: words[i], Category: c, Review: solo})
	}
	return hits
}

func (m *Matcher) reverentNear(norm []string, i, window int) bool {
	for j := max(0, i-window); j < min(len(norm), i+window+1); j++ {
		if j != i && m.reverent[norm[j]] {
			return true
		}
	}
	return false
}
