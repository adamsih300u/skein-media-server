package jellyfin

// BaseItemDto mirrors the parts of Jellyfin's BaseItemDto that browsing
// clients read. Pointer fields are omitted when unknown, like Jellyfin does.
type BaseItemDto struct {
	Name              string `json:"Name"`
	ServerID          string `json:"ServerId"`
	ID                string `json:"Id"`
	Type              string `json:"Type"`
	IsFolder          bool   `json:"IsFolder"`
	CollectionType    string `json:"CollectionType,omitempty"`
	MediaType         string `json:"MediaType"`
	ExtraType         string `json:"ExtraType,omitempty"`
	ParentID          string `json:"ParentId,omitempty"`
	SeriesID          string `json:"SeriesId,omitempty"`
	SeriesName        string `json:"SeriesName,omitempty"`
	SeasonID          string `json:"SeasonId,omitempty"`
	SeasonName        string `json:"SeasonName,omitempty"`
	IndexNumber       *int32 `json:"IndexNumber,omitempty"`
	ParentIndexNumber *int32 `json:"ParentIndexNumber,omitempty"`
	ProductionYear    *int32 `json:"ProductionYear,omitempty"`
	RunTimeTicks      *int64 `json:"RunTimeTicks,omitempty"`
	Container         string `json:"Container,omitempty"`
	Width             *int32 `json:"Width,omitempty"`
	Height            *int32 `json:"Height,omitempty"`
	ChildCount        *int64 `json:"ChildCount,omitempty"`

	LocalTrailerCount   *int64 `json:"LocalTrailerCount,omitempty"`
	SpecialFeatureCount *int64 `json:"SpecialFeatureCount,omitempty"`

	Overview        string       `json:"Overview,omitempty"`
	Taglines        []string     `json:"Taglines,omitempty"`
	Genres          []string     `json:"Genres,omitempty"`
	GenreItems      []NameIDPair `json:"GenreItems,omitempty"`
	Studios         []NameIDPair `json:"Studios,omitempty"`
	People          []PersonDto  `json:"People,omitempty"`
	OfficialRating  string       `json:"OfficialRating,omitempty"`
	CommunityRating *float64     `json:"CommunityRating,omitempty"`
	PremiereDate    string       `json:"PremiereDate,omitempty"`

	ProviderIDs map[string]string `json:"ProviderIds,omitempty"`
	Path        string            `json:"Path,omitempty"`

	MediaSources []MediaSourceInfo `json:"MediaSources,omitempty"`

	// Music. Clients show an album and artist line on every track.
	Album                string       `json:"Album,omitempty"`
	AlbumID              string       `json:"AlbumId,omitempty"`
	AlbumArtist          string       `json:"AlbumArtist,omitempty"`
	AlbumArtists         []NameIDPair `json:"AlbumArtists,omitempty"`
	Artists              []string     `json:"Artists,omitempty"`
	ArtistItems          []NameIDPair `json:"ArtistItems,omitempty"`
	AlbumPrimaryImageTag string       `json:"AlbumPrimaryImageTag,omitempty"`
	NormalizationGain    *float64     `json:"NormalizationGain,omitempty"`
	PlaylistItemID       string       `json:"PlaylistItemId,omitempty"`

	DateCreated       string            `json:"DateCreated,omitempty"`
	LocationType      string            `json:"LocationType"`
	ImageTags         map[string]string `json:"ImageTags"`
	BackdropImageTags []string          `json:"BackdropImageTags"`
	UserData          UserItemData      `json:"UserData"`
}

// UserItemData is the caller's own state for an item. Clients require the
// object to be present even when empty.
type UserItemData struct {
	PlaybackPositionTicks int64  `json:"PlaybackPositionTicks"`
	PlayCount             int    `json:"PlayCount"`
	IsFavorite            bool   `json:"IsFavorite"`
	Played                bool   `json:"Played"`
	LastPlayedDate        string `json:"LastPlayedDate,omitempty"`
	UnplayedItemCount     *int64 `json:"UnplayedItemCount,omitempty"`
	Key                   string `json:"Key"`
	ItemID                string `json:"ItemId"`
}

// QueryResult is Jellyfin's paged list envelope.
type QueryResult[T any] struct {
	Items            []T `json:"Items"`
	TotalRecordCount int `json:"TotalRecordCount"`
	StartIndex       int `json:"StartIndex"`
}
