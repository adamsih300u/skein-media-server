// Package providers defines what Skein asks of an online artwork source.
// tmdb and fanart implement it; artwork consumes it through a Registry, so
// adding a provider never touches the choice or storage code.
package providers

import (
	"context"
	"slices"

	"github.com/adamsih300u/skein/internal/media"
)

// Target is the item art is wanted for. For seasons and episodes IDs are the
// series' ids and Season/Episode say which one.
type Target struct {
	Kind    media.ItemKind
	Name    string
	Year    int
	IDs     media.ProviderIDs
	Season  int
	Episode int
}

// Candidate is one image a provider offers.
type Candidate struct {
	Kind   media.ImageKind
	Source media.ImageSource
	URL    string
	Lang   string // ISO 639-1, "" when the image has no text
	Width  int
	Height int
	Score  float64 // provider's own rating (votes, likes); higher is better
}

// ArtProvider lists images for a target. It returns no candidates and no
// error when it lacks the ids it needs or knows nothing about the item.
type ArtProvider interface {
	Source() media.ImageSource
	Images(ctx context.Context, t Target, lang string) ([]Candidate, error)
}

// IDResolver fills in missing provider ids for movies and series.
type IDResolver interface {
	ResolveIDs(ctx context.Context, t Target) (media.ProviderIDs, error)
}

// MetadataProvider describes items in words: plot, genres, cast. It returns
// empty metadata and no error when it lacks the ids it needs.
type MetadataProvider interface {
	Metadata(ctx context.Context, t Target, lang string) (media.Metadata, error)
}

// Registry holds the enabled providers. A provider without a key is simply
// not registered.
type Registry struct {
	art        map[media.ImageSource]ArtProvider
	resolvers  []IDResolver
	describers []MetadataProvider
}

// NewRegistry registers ps; those that also resolve ids are used for that.
func NewRegistry(ps ...ArtProvider) *Registry {
	r := &Registry{art: map[media.ImageSource]ArtProvider{}}
	for _, p := range ps {
		r.art[p.Source()] = p
		if res, ok := p.(IDResolver); ok {
			r.resolvers = append(r.resolvers, res)
		}
		if d, ok := p.(MetadataProvider); ok {
			r.describers = append(r.describers, d)
		}
	}
	return r
}

// Ordered returns the enabled providers in the given order.
func (r *Registry) Ordered(order []media.ImageSource) []ArtProvider {
	var out []ArtProvider
	for _, s := range order {
		if p, ok := r.art[s]; ok {
			out = append(out, p)
		}
	}
	return out
}

// Enabled reports whether any provider is registered.
func (r *Registry) Enabled() bool { return r != nil && len(r.art) > 0 }

// Has reports whether s is enabled.
func (r *Registry) Has(s media.ImageSource) bool { _, ok := r.art[s]; return ok }

// Names lists the enabled sources, sorted.
func (r *Registry) Names() []media.ImageSource {
	out := make([]media.ImageSource, 0, len(r.art))
	for s := range r.art {
		out = append(out, s)
	}
	slices.Sort(out)
	return out
}

// ResolveIDs merges what every resolver finds into t.IDs.
func (r *Registry) ResolveIDs(ctx context.Context, t Target) (media.ProviderIDs, error) {
	ids := t.IDs
	for _, res := range r.resolvers {
		t.IDs = ids
		found, err := res.ResolveIDs(ctx, t)
		if err != nil {
			return ids, err
		}
		ids = ids.Merge(found)
	}
	return ids, nil
}

// Metadata asks each describing provider in turn and merges the answers, so
// the first provider wins field by field.
func (r *Registry) Metadata(ctx context.Context, t Target, lang string) (media.Metadata, error) {
	var out media.Metadata
	for _, d := range r.describers {
		m, err := d.Metadata(ctx, t, lang)
		if err != nil {
			return out, err
		}
		out = out.Merge(m)
	}
	return out, nil
}

// Describes reports whether any provider can supply metadata.
func (r *Registry) Describes() bool { return r != nil && len(r.describers) > 0 }
