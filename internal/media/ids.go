package media

// ProviderIDs are an item's ids at metadata providers, stored as
// items.provider_ids jsonb. They come from NFO files or provider lookups and
// make provider matches exact instead of guessed from titles.
type ProviderIDs struct {
	TMDB string `json:"tmdb,omitempty"`
	IMDB string `json:"imdb,omitempty"`
	TVDB string `json:"tvdb,omitempty"`
}

// Empty reports whether no id is known.
func (p ProviderIDs) Empty() bool { return p.TMDB == "" && p.IMDB == "" && p.TVDB == "" }

// Merge fills p's empty ids from o.
func (p ProviderIDs) Merge(o ProviderIDs) ProviderIDs {
	if p.TMDB == "" {
		p.TMDB = o.TMDB
	}
	if p.IMDB == "" {
		p.IMDB = o.IMDB
	}
	if p.TVDB == "" {
		p.TVDB = o.TVDB
	}
	return p
}
