package podcast

import (
	"html"
	"strings"
)

// plainText turns the HTML a feed puts in a description into text: tags go
// (line breaks and paragraph ends become newlines), entities are decoded and
// blank runs collapse. Feeds are written by strangers, so clients only ever
// receive text and never have to trust markup.
func plainText(s string) string {
	var b strings.Builder
	for len(s) > 0 {
		open := strings.IndexByte(s, '<')
		if open < 0 {
			b.WriteString(s)
			break
		}
		b.WriteString(s[:open])
		end := strings.IndexByte(s[open:], '>')
		if end < 0 || !startsTag(s[open+1:]) { // a stray "<": keep it as text
			b.WriteByte('<')
			s = s[open+1:]
			continue
		}
		if breaks(s[open+1 : open+end]) {
			b.WriteByte('\n')
		}
		s = s[open+end+1:]
	}
	lines := strings.Split(html.UnescapeString(b.String()), "\n")
	out := lines[:0]
	blank := true // collapse runs of blank lines, and drop leading ones
	for _, l := range lines {
		l = strings.Join(strings.Fields(l), " ")
		if l == "" && blank {
			continue
		}
		blank = l == ""
		out = append(out, l)
	}
	return strings.TrimSpace(strings.Join(out, "\n"))
}

// startsTag reports whether what follows a "<" reads as a tag, a closing tag
// or a comment, rather than a less-than sign.
func startsTag(s string) bool {
	if s == "" {
		return false
	}
	c := s[0]
	return c == '/' || c == '!' || (c|0x20 >= 'a' && c|0x20 <= 'z')
}

// breaks reports whether a tag (without its angle brackets) ends a line.
func breaks(tag string) bool {
	name := strings.ToLower(strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(tag), "/")))
	name = strings.TrimSuffix(name, "/")
	if i := strings.IndexAny(name, " \t\n"); i >= 0 {
		name = name[:i]
	}
	switch name {
	case "br", "p", "div", "li", "ul", "ol", "h1", "h2", "h3", "h4", "h5", "h6", "blockquote":
		return true
	}
	return false
}
