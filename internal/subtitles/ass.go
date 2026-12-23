package subtitles

import (
	"regexp"
	"strings"
)

// assFields is how many fields precede the text in a Matroska ASS block:
// ReadOrder, Layer, Style, Name, three margins and Effect.
const assFields = 8

var (
	assOverride = regexp.MustCompile(`\{[^}]*\}`)
	// assTag finds the overrides that matter here: italic, bold, underline,
	// drawing mode, and reset. Names such as \bord and \pos do not match.
	assTag    = regexp.MustCompile(`\\(?:([ibup])(\d+)|(r))`)
	assBreaks = strings.NewReplacer(`\N`, "\n", `\n`, "\n", `\h`, " ")
)

// assText turns one ASS or SSA block into SubRip text. It keeps italic, bold
// and underline, and drops position, color and drawings.
func assText(block string) string {
	parts := strings.SplitN(strings.TrimRight(block, "\x00"), ",", assFields+1)
	if len(parts) <= assFields {
		return ""
	}
	body := parts[assFields]
	var out strings.Builder
	var style assStyle
	write := func(text string) {
		if !style.drawing && text != "" {
			open, end := style.tags()
			out.WriteString(open + assBreaks.Replace(text) + end)
		}
	}
	at := 0
	for _, span := range assOverride.FindAllStringIndex(body, -1) {
		write(body[at:span[0]])
		style.apply(body[span[0]:span[1]])
		at = span[1]
	}
	write(body[at:])
	return out.String()
}

type assStyle struct{ italic, bold, underline, drawing bool }

func (s *assStyle) apply(override string) {
	for _, m := range assTag.FindAllStringSubmatch(override, -1) {
		on := strings.Trim(m[2], "0") != ""
		switch {
		case m[3] != "":
			*s = assStyle{drawing: s.drawing}
		case m[1] == "i":
			s.italic = on
		case m[1] == "b":
			s.bold = on
		case m[1] == "u":
			s.underline = on
		case m[1] == "p":
			s.drawing = on
		}
	}
}

// tags opens and closes the style around one run of text.
func (s assStyle) tags() (open, end string) {
	for _, t := range []struct {
		on   bool
		name string
	}{{s.italic, "i"}, {s.bold, "b"}, {s.underline, "u"}} {
		if t.on {
			open, end = open+"<"+t.name+">", "</"+t.name+">"+end
		}
	}
	return open, end
}
