package userlook

import "github.com/google/uuid"

// Slot is a library as the layout sees it: where it sits and how it shows.
type Slot struct {
	LibraryID uuid.UUID
	Hidden    bool
	HomeRow   bool
}

// Arrange puts the visible libraries in the person's order. ids are the
// libraries they can see, in the server's default order; defaultRow gives
// each library's row setting when the person has not chosen. Entries for
// libraries no longer visible drop out, and new libraries go last, shown.
func (l Look) Arrange(ids []uuid.UUID, defaultRow func(uuid.UUID) bool) []Slot {
	visible := make(map[uuid.UUID]bool, len(ids))
	for _, id := range ids {
		visible[id] = true
	}
	out := make([]Slot, 0, len(ids))
	placed := make(map[uuid.UUID]bool, len(ids))
	for _, e := range l.Libraries {
		if !visible[e.LibraryID] || placed[e.LibraryID] {
			continue
		}
		placed[e.LibraryID] = true
		row := defaultRow(e.LibraryID)
		if e.HomeRow != nil {
			row = *e.HomeRow
		}
		out = append(out, Slot{LibraryID: e.LibraryID, Hidden: e.Hidden, HomeRow: row})
	}
	for _, id := range ids {
		if !placed[id] {
			out = append(out, Slot{LibraryID: id, HomeRow: defaultRow(id)})
		}
	}
	return out
}

// Entries turns slots back into what is stored, with every row setting
// explicit, so a later change to the server default doesn't move it.
func Entries(slots []Slot) []Entry {
	out := make([]Entry, len(slots))
	for i, s := range slots {
		row := s.HomeRow
		out[i] = Entry{LibraryID: s.LibraryID, Hidden: s.Hidden, HomeRow: &row}
	}
	return out
}
