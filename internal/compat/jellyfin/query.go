package jellyfin

import (
	"strings"

	"github.com/adamsih300u/skein/internal/catalog"
	"github.com/adamsih300u/skein/internal/media"
)

var kindByType = map[string]media.ItemKind{
	"movie": media.Movie, "series": media.Series, "season": media.Season, "episode": media.Episode,
	"musicartist": media.Artist, "musicalbum": media.Album, "audio": media.Track,
}

// kindsFrom maps IncludeItemTypes. ok is false when types were requested
// but none exist in Skein (e.g. BoxSet), meaning "return nothing".
func kindsFrom(types []string) (kinds []media.ItemKind, ok bool) {
	for _, t := range types {
		if k, found := kindByType[strings.ToLower(t)]; found {
			kinds = append(kinds, k)
		}
	}
	return kinds, len(types) == 0 || len(kinds) > 0
}

var sortByName = map[string]catalog.SortField{
	"sortname": catalog.SortName, "name": catalog.SortName,
	"datecreated": catalog.SortDateAdded, "dateadded": catalog.SortDateAdded,
	"productionyear": catalog.SortYear, "premieredate": catalog.SortYear,
	"random":      catalog.SortRandom,
	"indexnumber": catalog.SortIndex, "parentindexnumber": catalog.SortIndex,
}

// userFilters maps IsPlayed, IsFavorite and Filters=IsPlayed|IsUnplayed|IsFavorite.
func userFilters(p params) (played, favorite *bool) {
	flag := func(key string) *bool {
		if p.str(key) == "" {
			return nil
		}
		b := p.bool(key)
		return &b
	}
	played, favorite = flag("IsPlayed"), flag("IsFavorite")
	yes, no := true, false
	for _, f := range p.list("Filters") {
		switch strings.ToLower(f) {
		case "isplayed":
			played = &yes
		case "isunplayed":
			played = &no
		case "isfavorite":
			favorite = &yes
		}
	}
	return played, favorite
}

// sortFrom maps the first recognised SortBy entry and SortOrder.
func sortFrom(p params) (catalog.SortField, bool) {
	desc := strings.HasPrefix(strings.ToLower(p.str("SortOrder")), "desc")
	for _, s := range p.list("SortBy") {
		if f, ok := sortByName[strings.ToLower(s)]; ok {
			return f, desc
		}
	}
	return catalog.SortName, desc
}
