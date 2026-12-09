package langfilter

import (
	"regexp"
	"strings"
	"time"
)

// token is a run of text in a subtitle row: a word, or markup to leave alone.
var token = regexp.MustCompile(`<[^>]*>|\{\\[^}]*\}|[\p{L}\p{N}'’‘ʼ]+`)

// Blank replaces each listed word in a WebVTT or SubRip file with asterisks
// of the same length. It uses the same matcher as the audio mute, so what is
// muted is what is blanked. Cue times and markup are not changed.
func Blank(m *Matcher, b []byte) []byte {
	rows := strings.Split(string(b), "\n")
	for i := 0; i < len(rows); {
		if !isText(rows[i]) {
			i++
			continue
		}
		j := i
		for j < len(rows) && isText(rows[j]) {
			j++
		}
		blankBlock(m, rows[i:j])
		i = j
	}
	return []byte(strings.Join(rows, "\n"))
}

// isText is true for a row that holds cue text.
func isText(row string) bool {
	row = strings.TrimSpace(row)
	return row != "" && !strings.Contains(row, "-->")
}

type span struct{ row, from, to int }

// blankBlock blanks the words of one cue. Its rows are read as one stretch of
// speech, so a phrase that wraps onto a second row still matches.
func blankBlock(m *Matcher, rows []string) {
	var words []Word
	var spans []span
	for r, row := range rows {
		for _, at := range token.FindAllStringIndex(row, -1) {
			w := row[at[0]:at[1]]
			if strings.HasPrefix(w, "<") || strings.HasPrefix(w, "{") {
				continue
			}
			words = append(words, Word{Text: w, Start: time.Duration(len(words))})
			spans = append(spans, span{r, at[0], at[1]})
		}
	}
	for _, h := range m.Find(words) {
		s := spans[int(h.Start)]
		word := rows[s.row][s.from:s.to]
		rows[s.row] = rows[s.row][:s.from] + strings.Repeat("*", len([]rune(word))) + rows[s.row][s.to:]
	}
}
