// Package langcode maps the language spellings found in media files to one
// two-letter code (ADR 0047). ffprobe reports three-letter codes, in either
// the bibliographic or the terminologic form, and some files carry a name.
package langcode

import "strings"

// Language is one language a person can choose.
type Language struct {
	Code string // two-letter code
	Name string // English name
	alts []string
}

var languages = []Language{
	{"ar", "Arabic", []string{"ara"}},
	{"zh", "Chinese", []string{"zho", "chi", "cmn", "yue"}},
	{"cs", "Czech", []string{"ces", "cze"}},
	{"da", "Danish", []string{"dan"}},
	{"nl", "Dutch", []string{"nld", "dut"}},
	{"en", "English", []string{"eng"}},
	{"fi", "Finnish", []string{"fin"}},
	{"fr", "French", []string{"fra", "fre"}},
	{"de", "German", []string{"deu", "ger"}},
	{"el", "Greek", []string{"ell", "gre"}},
	{"he", "Hebrew", []string{"heb"}},
	{"hi", "Hindi", []string{"hin"}},
	{"hu", "Hungarian", []string{"hun"}},
	{"it", "Italian", []string{"ita"}},
	{"ja", "Japanese", []string{"jpn"}},
	{"ko", "Korean", []string{"kor"}},
	{"no", "Norwegian", []string{"nor", "nob", "nno", "nb", "nn"}},
	{"pl", "Polish", []string{"pol"}},
	{"pt", "Portuguese", []string{"por"}},
	{"ro", "Romanian", []string{"ron", "rum"}},
	{"ru", "Russian", []string{"rus"}},
	{"es", "Spanish", []string{"spa"}},
	{"sv", "Swedish", []string{"swe"}},
	{"th", "Thai", []string{"tha"}},
	{"tr", "Turkish", []string{"tur"}},
	{"uk", "Ukrainian", []string{"ukr"}},
	{"vi", "Vietnamese", []string{"vie"}},
}

var index = func() map[string]string {
	m := map[string]string{}
	for _, l := range languages {
		m[l.Code] = l.Code
		m[strings.ToLower(l.Name)] = l.Code
		for _, a := range l.alts {
			m[a] = l.Code
		}
	}
	return m
}()

// Canon returns the two-letter code for a spelling such as "fre", "fra",
// "fr-CA" or "French", or "" when it is unknown or undetermined.
func Canon(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	if i := strings.IndexAny(s, "-_"); i > 0 {
		s = s[:i]
	}
	return index[s]
}

// Choices lists the languages a person can choose, by name.
func Choices() []Language {
	out := make([]Language, len(languages))
	copy(out, languages)
	return out
}
