package jellyfin

import (
	"context"

	"github.com/google/uuid"

	"github.com/adamsih300u/skein/internal/catalog"
	"github.com/adamsih300u/skein/internal/media"
)

// NameIDPair is Jellyfin's genre or studio reference. Jellyfin's SDKs require
// an id, so one is derived from the name: stable, and the same for every
// item that shares the name.
type NameIDPair struct {
	Name string `json:"Name"`
	ID   string `json:"Id"`
}

// PersonDto is one credited person.
type PersonDto struct {
	Name string `json:"Name"`
	ID   string `json:"Id"`
	Role string `json:"Role,omitempty"`
	Type string `json:"Type"`
}

// nameSpace seeds the ids derived from names.
var nameSpace = uuid.MustParse("5b1d2a40-7c3e-4f6a-9d58-2e0c1f4a7b93")

func nameID(kind, name string) string {
	return formatID(uuid.NewSHA1(nameSpace, []byte(kind+"\x00"+name)))
}

// withMetadata adds descriptive text to dtos, which parallel items. The
// text is read in one query; lists skip it, as Jellyfin does unless asked.
func (a *api) withMetadata(ctx context.Context, items []catalog.Item, dtos []BaseItemDto) error {
	meta, err := a.Catalog.Metadata(ctx, items)
	if err != nil {
		return err
	}
	for i, it := range items {
		if m, ok := meta[it.ID]; ok {
			applyMetadata(&dtos[i], m)
		}
	}
	return nil
}

func applyMetadata(d *BaseItemDto, m media.Metadata) {
	d.Overview, d.OfficialRating, d.PremiereDate = m.Overview, m.ContentRating, premiereDate(m.Premiered)
	if m.Tagline != "" {
		d.Taglines = []string{m.Tagline}
	}
	if m.Rating > 0 {
		r := m.Rating
		d.CommunityRating = &r
	}
	d.Genres = m.Genres
	for _, g := range m.Genres {
		d.GenreItems = append(d.GenreItems, NameIDPair{Name: g, ID: nameID("genre", g)})
	}
	if m.Studio != "" {
		d.Studios = []NameIDPair{{Name: m.Studio, ID: nameID("studio", m.Studio)}}
	}
	for _, p := range m.Cast {
		d.People = append(d.People, PersonDto{Name: p.Name, ID: nameID("person", p.Name), Role: p.Role, Type: "Actor"})
	}
}

// premiereDate turns YYYY-MM-DD into the ISO timestamp Jellyfin expects.
func premiereDate(day string) string {
	if day == "" {
		return ""
	}
	return day + "T00:00:00.0000000Z"
}
