package catalog

import (
	"strconv"

	"github.com/adamsih300u/skein/internal/media"
	"github.com/adamsih300u/skein/internal/nfo"
)

// nfoChanges turns a save into .nfo changes: set what is edited now, restore
// what was edited before and is not any more, and leave the rest alone.
func nfoChanges(before, after media.ItemEdit) []nfo.Change {
	var out []nfo.Change
	add := func(f nfo.Field, now, was []string) {
		switch {
		case now != nil:
			out = append(out, nfo.Change{Field: f, Values: now})
		case was != nil:
			out = append(out, nfo.Change{Field: f, Restore: true})
		}
	}
	text := func(f nfo.Field, get func(media.ItemEdit) *string) {
		add(f, one(get(after)), one(get(before)))
	}
	text(nfo.Title, func(e media.ItemEdit) *string { return e.Name })
	text(nfo.SortTitle, func(e media.ItemEdit) *string { return e.SortName })
	text(nfo.Premiered, func(e media.ItemEdit) *string { return e.Premiered })
	text(nfo.Plot, func(e media.ItemEdit) *string { return e.Overview })
	text(nfo.Tagline, func(e media.ItemEdit) *string { return e.Tagline })
	text(nfo.Studio, func(e media.ItemEdit) *string { return e.Studio })
	text(nfo.ContentRating, func(e media.ItemEdit) *string { return e.ContentRating })
	text(nfo.Year, func(e media.ItemEdit) *string {
		if e.Year == nil {
			return nil
		}
		v := strconv.Itoa(int(*e.Year))
		return &v
	})
	text(nfo.Rating, func(e media.ItemEdit) *string {
		if e.Rating == nil {
			return nil
		}
		v := strconv.FormatFloat(*e.Rating, 'f', -1, 64)
		return &v
	})
	add(nfo.Genre, list(after.Genres), list(before.Genres))
	return out
}

func one(v *string) []string {
	if v == nil {
		return nil
	}
	return []string{*v}
}

func list(p *[]string) []string {
	if p == nil {
		return nil
	}
	return append([]string{}, *p...)
}
