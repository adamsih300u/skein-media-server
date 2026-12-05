package media

import (
	"encoding/json"
	"regexp"
	"strconv"
	"strings"
)

// SeriesRef places a book in a series. Sequence is kept as text because books
// carry "2", "2.5" and "1-3"; SortSeq is its numeric reading for ordering.
type SeriesRef struct {
	Name     string
	Sequence string
}

var seqNumber = regexp.MustCompile(`\d+(?:\.\d+)?`)

// SortSeq is the first number in the sequence, or nil if it has none.
func (s SeriesRef) SortSeq() *float64 {
	m := seqNumber.FindString(s.Sequence)
	if m == "" {
		return nil
	}
	v, err := strconv.ParseFloat(m, 64)
	if err != nil {
		return nil
	}
	return &v
}

// ParseSeriesRef reads "Name #2" and "Name #1.5", the form Audiobookshelf
// writes. Text with no "#" is a series name with no sequence.
func ParseSeriesRef(raw string) SeriesRef {
	raw = strings.TrimSpace(raw)
	if i := strings.LastIndex(raw, "#"); i > 0 {
		return SeriesRef{Name: strings.TrimSpace(raw[:i]), Sequence: strings.TrimSpace(raw[i+1:])}
	}
	return SeriesRef{Name: raw}
}

// BookFolder is what a book's folder name says, following the Audiobookshelf
// convention: "Vol 2 - Title (2008) {Narrator} [ASIN]".
type BookFolder struct {
	Title    string
	Sequence string
	Year     *int32
	Narrator string
}

var (
	folderSeq      = regexp.MustCompile(`(?i)^(?:vol(?:ume)?\.?|book|bk\.?|#)\s*(\d+(?:\.\d+)?)\s*[-–:.]?\s*`)
	folderLeadNum  = regexp.MustCompile(`^(\d+(?:\.\d+)?)\s*[-–.:]\s*`)
	folderTrailYr  = regexp.MustCompile(`\s*\((\d{4})\)\s*$`)
	folderNarrator = regexp.MustCompile(`\s*\{([^}]*)\}`)
	folderBracket  = regexp.MustCompile(`\s*\[[^\]]*\]`)
)

// ParseBookFolder splits a folder name. series is the enclosing series folder
// if there is one: a name that starts with it ("Nancy Drew 2 - Title") has it
// removed before the sequence is read.
func ParseBookFolder(name, series string) BookFolder {
	var out BookFolder
	s := strings.TrimSpace(name)
	if m := folderNarrator.FindStringSubmatch(s); m != nil {
		out.Narrator = strings.TrimSpace(m[1])
		s = folderNarrator.ReplaceAllString(s, "")
	}
	s = strings.TrimSpace(folderBracket.ReplaceAllString(s, ""))
	if m := folderTrailYr.FindStringSubmatch(s); m != nil {
		out.Year = parseYear(m[1])
		s = s[:len(s)-len(m[0])]
	}
	if series != "" && len(s) > len(series) && strings.EqualFold(s[:len(series)], series) {
		s = strings.TrimLeft(s[len(series):], " -–:,")
	}
	if m := folderSeq.FindStringSubmatch(s); m != nil {
		out.Sequence, s = m[1], s[len(m[0]):]
	} else if m := folderLeadNum.FindStringSubmatch(s); m != nil {
		out.Sequence, s = m[1], s[len(m[0]):]
	}
	out.Title = strings.TrimSpace(s)
	return out
}

// BookTags is what a file's embedded tags say about the book it belongs to.
type BookTags struct {
	Title       string
	Album       string
	Author      string
	Narrator    string
	Series      SeriesRef
	Genres      []string
	Year        *int32
	Publisher   string
	Description string
	Language    string
	ISBN        string
	ASIN        string
}

// ParseBookTags reads ffprobe's tag map, keys case-insensitive.
func ParseBookTags(raw map[string]string) BookTags {
	t := make(map[string]string, len(raw))
	for k, v := range raw {
		t[strings.ToLower(strings.TrimSpace(k))] = strings.TrimSpace(v)
	}
	get := func(keys ...string) string {
		for _, k := range keys {
			if v := t[k]; v != "" {
				return v
			}
		}
		return ""
	}
	b := BookTags{
		Title:       get("title"),
		Album:       get("album"),
		Author:      get("album_artist", "albumartist", "author", "artist"),
		Narrator:    get("narrator", "reader", "performer", "composer"),
		Genres:      splitList(get("genre")),
		Year:        parseYear(get("date", "year", "originaldate")),
		Publisher:   get("publisher", "label"),
		Description: get("description", "synopsis", "comment"),
		Language:    get("language"),
		ISBN:        get("isbn"),
		ASIN:        get("asin", "audible_asin"),
	}
	if name := get("series", "mvnm", "show"); name != "" {
		b.Series = SeriesRef{Name: name, Sequence: get("series-part", "series_part", "mvin", "part")}
		if b.Series.Sequence == "" {
			b.Series = ParseSeriesRef(name)
		}
	}
	return b
}

// MetaChapter is a chapter in an Audiobookshelf metadata.json, in seconds
// from the start of the whole book.
type MetaChapter struct {
	Start float64 `json:"start"`
	End   float64 `json:"end"`
	Title string  `json:"title"`
}

// BookMeta is an Audiobookshelf metadata.json. Fields it lacks stay empty.
type BookMeta struct {
	Title       string
	Subtitle    string
	Authors     []string
	Narrators   []string
	Series      []SeriesRef
	Genres      []string
	Year        *int32
	Publisher   string
	Description string
	Language    string
	ISBN        string
	ASIN        string
	Chapters    []MetaChapter
}

type metaFile struct {
	Title         string        `json:"title"`
	Subtitle      string        `json:"subtitle"`
	Authors       []string      `json:"authors"`
	Narrators     []string      `json:"narrators"`
	Series        []string      `json:"series"`
	Genres        []string      `json:"genres"`
	PublishedYear string        `json:"publishedYear"`
	Publisher     string        `json:"publisher"`
	Description   string        `json:"description"`
	Language      string        `json:"language"`
	ISBN          string        `json:"isbn"`
	ASIN          string        `json:"asin"`
	Chapters      []MetaChapter `json:"chapters"`
}

// ParseBookMeta decodes an Audiobookshelf metadata.json.
func ParseBookMeta(raw []byte) (BookMeta, error) {
	var f metaFile
	if err := json.Unmarshal(raw, &f); err != nil {
		return BookMeta{}, err
	}
	m := BookMeta{
		Title: strings.TrimSpace(f.Title), Subtitle: strings.TrimSpace(f.Subtitle),
		Authors: f.Authors, Narrators: f.Narrators, Genres: f.Genres,
		Year: parseYear(f.PublishedYear), Publisher: f.Publisher, Description: f.Description,
		Language: f.Language, ISBN: f.ISBN, ASIN: f.ASIN, Chapters: f.Chapters,
	}
	for _, s := range f.Series {
		if ref := ParseSeriesRef(s); ref.Name != "" {
			m.Series = append(m.Series, ref)
		}
	}
	return m, nil
}

// CompareNatural orders names the way people expect: "2" before "10", case
// ignored. Digit runs compare by value, everything else by letter.
func CompareNatural(a, b string) int {
	a, b = strings.ToLower(a), strings.ToLower(b)
	for a != "" && b != "" {
		if isDigit(a[0]) && isDigit(b[0]) {
			na, ra := digitRun(a)
			nb, rb := digitRun(b)
			if c := compareDigits(na, nb); c != 0 {
				return c
			}
			a, b = ra, rb
			continue
		}
		if a[0] != b[0] {
			if a[0] < b[0] {
				return -1
			}
			return 1
		}
		a, b = a[1:], b[1:]
	}
	switch {
	case a == "" && b == "":
		return 0
	case a == "":
		return -1
	}
	return 1
}

func isDigit(c byte) bool { return c >= '0' && c <= '9' }

func digitRun(s string) (run, rest string) {
	i := 0
	for i < len(s) && isDigit(s[i]) {
		i++
	}
	return s[:i], s[i:]
}

// compareDigits compares two digit strings by value without overflow.
func compareDigits(a, b string) int {
	a, b = strings.TrimLeft(a, "0"), strings.TrimLeft(b, "0")
	switch {
	case len(a) != len(b):
		if len(a) < len(b) {
			return -1
		}
		return 1
	case a < b:
		return -1
	case a > b:
		return 1
	}
	return 0
}
