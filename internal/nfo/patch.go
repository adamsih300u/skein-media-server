package nfo

import (
	"bytes"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"
)

// Field is one editable value of an .nfo file.
type Field string

// The fields Skein writes. Each value is the element written for it.
const (
	Title         Field = "title"
	SortTitle     Field = "sorttitle"
	Year          Field = "year"
	Premiered     Field = "premiered"
	Plot          Field = "plot"
	Tagline       Field = "tagline"
	Genre         Field = "genre"
	Studio        Field = "studio"
	ContentRating Field = "mpaa"
	Rating        Field = "rating"
	Tag           Field = "tag"
)

// aliases are other elements Parse reads as the same field. Writing a field
// removes them, so an old value cannot win over the new one.
var aliases = map[Field][]string{
	Premiered: {"releasedate", "aired"}, Plot: {"outline"}, ContentRating: {"certification"},
}

// Change sets one field. With Restore the field goes back to what the
// original file held. With IfMissing it is only added when absent.
type Change struct {
	Field     Field
	Values    []string
	Restore   bool
	IfMissing bool
}

// ErrUnreadable marks a file Skein will not rewrite.
var ErrUnreadable = errors.New("the .nfo file is not valid UTF-8 XML")

const empty = "<?xml version=\"1.0\" encoding=\"utf-8\" standalone=\"yes\"?>\n<movie>\n</movie>\n"

type element struct {
	name string
	raw  string
}

type document struct {
	head, tail string // up to and including the root's start tag; its end tag onward
	children   []element
}

// Patch applies changes to current and returns the new file. Every element it
// does not change is kept as written. original is the file before Skein first
// wrote it; both may be empty.
func Patch(current, original []byte, changes []Change) ([]byte, error) {
	if len(bytes.TrimSpace(current)) == 0 {
		current = []byte(empty)
	}
	doc, err := split(current)
	if err != nil {
		return nil, err
	}
	var before document
	if len(bytes.TrimSpace(original)) > 0 {
		if before, err = split(original); err != nil {
			return nil, err
		}
	}
	for _, c := range changes {
		names := append([]string{string(c.Field)}, aliases[c.Field]...)
		holds := func(e element) bool { return slices.Contains(names, e.name) }
		at := slices.IndexFunc(doc.children, holds)
		if c.IfMissing && at >= 0 {
			continue
		}
		var next []element
		if c.Restore {
			for _, e := range before.children {
				if holds(e) {
					next = append(next, e)
				}
			}
		} else {
			for _, v := range c.Values {
				if v != "" {
					next = append(next, newElement(string(c.Field), v))
				}
			}
		}
		doc.children = slices.DeleteFunc(doc.children, holds)
		if at < 0 || at > len(doc.children) {
			at = len(doc.children)
		}
		doc.children = slices.Insert(doc.children, at, next...)
	}
	return doc.bytes(), nil
}

func newElement(name, value string) element {
	var b strings.Builder
	b.WriteString("<" + name + ">")
	_ = xml.EscapeText(&b, []byte(value)) // writing to a Builder cannot fail
	b.WriteString("</" + name + ">")
	return element{name: name, raw: b.String()}
}

// split cuts a file into its root tags and the raw text of each child.
func split(data []byte) (document, error) {
	dec := xml.NewDecoder(bytes.NewReader(data))
	var doc document
	depth := 0
	for {
		start := dec.InputOffset()
		tok, err := dec.Token()
		if err == io.EOF {
			return doc, fmt.Errorf("%w: no root element", ErrUnreadable)
		}
		if err != nil {
			return doc, fmt.Errorf("%w: %v", ErrUnreadable, err)
		}
		switch t := tok.(type) {
		case xml.StartElement:
			if depth == 0 {
				depth = 1
				open := string(data[:dec.InputOffset()])
				if strings.HasSuffix(open, "/>") { // <movie/>
					name := t.Name.Local
					doc.head, doc.tail = strings.TrimSuffix(open, "/>")+">", "</"+name+">"+string(data[dec.InputOffset():])
					return doc, nil
				}
				doc.head = open
				continue
			}
			if err := dec.Skip(); err != nil {
				return doc, fmt.Errorf("%w: %v", ErrUnreadable, err)
			}
			raw := string(data[start:dec.InputOffset()])
			doc.children = append(doc.children, element{name: strings.ToLower(t.Name.Local), raw: raw})
		case xml.EndElement:
			doc.tail = string(data[start:])
			return doc, nil
		}
	}
}

func (d document) bytes() []byte {
	var b strings.Builder
	b.WriteString(d.head)
	for _, e := range d.children {
		b.WriteString("\n  " + e.raw)
	}
	b.WriteString("\n" + d.tail)
	return []byte(b.String())
}
