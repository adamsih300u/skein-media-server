package subsonic

// The wire types carry both xml and json tags: Subsonic clients ask for
// either, and the two formats differ only in that scalars are attributes in
// XML. One set of structs serves both, so they can't drift.

// Child is a song, or a folder in getMusicDirectory.
type Child struct {
	ID            string      `xml:"id,attr" json:"id"`
	Parent        string      `xml:"parent,attr,omitempty" json:"parent,omitempty"`
	IsDir         bool        `xml:"isDir,attr" json:"isDir"`
	Title         string      `xml:"title,attr" json:"title"`
	Album         string      `xml:"album,attr,omitempty" json:"album,omitempty"`
	Artist        string      `xml:"artist,attr,omitempty" json:"artist,omitempty"`
	Track         int         `xml:"track,attr,omitempty" json:"track,omitempty"`
	Year          int         `xml:"year,attr,omitempty" json:"year,omitempty"`
	Genre         string      `xml:"genre,attr,omitempty" json:"genre,omitempty"`
	CoverArt      string      `xml:"coverArt,attr,omitempty" json:"coverArt,omitempty"`
	Size          int64       `xml:"size,attr,omitempty" json:"size,omitempty"`
	ContentType   string      `xml:"contentType,attr,omitempty" json:"contentType,omitempty"`
	Suffix        string      `xml:"suffix,attr,omitempty" json:"suffix,omitempty"`
	Duration      int         `xml:"duration,attr,omitempty" json:"duration,omitempty"`
	BitRate       int         `xml:"bitRate,attr,omitempty" json:"bitRate,omitempty"`
	Path          string      `xml:"path,attr,omitempty" json:"path,omitempty"`
	IsVideo       bool        `xml:"isVideo,attr" json:"isVideo"`
	PlayCount     int         `xml:"playCount,attr,omitempty" json:"playCount,omitempty"`
	DiscNumber    int         `xml:"discNumber,attr,omitempty" json:"discNumber,omitempty"`
	Created       string      `xml:"created,attr,omitempty" json:"created,omitempty"`
	Starred       string      `xml:"starred,attr,omitempty" json:"starred,omitempty"`
	UserRating    int         `xml:"userRating,attr,omitempty" json:"userRating,omitempty"`
	AlbumID       string      `xml:"albumId,attr,omitempty" json:"albumId,omitempty"`
	ArtistID      string      `xml:"artistId,attr,omitempty" json:"artistId,omitempty"`
	Type          string      `xml:"type,attr,omitempty" json:"type,omitempty"`
	MediaType     string      `xml:"mediaType,attr,omitempty" json:"mediaType,omitempty"`
	MusicBrainzID string      `xml:"musicBrainzId,attr,omitempty" json:"musicBrainzId,omitempty"`
	ReplayGain    *ReplayGain `xml:"replayGain,omitempty" json:"replayGain,omitempty"`
}

// ReplayGain is OpenSubsonic's loudness block.
type ReplayGain struct {
	TrackGain *float64 `xml:"trackGain,attr,omitempty" json:"trackGain,omitempty"`
	AlbumGain *float64 `xml:"albumGain,attr,omitempty" json:"albumGain,omitempty"`
	TrackPeak *float64 `xml:"trackPeak,attr,omitempty" json:"trackPeak,omitempty"`
	AlbumPeak *float64 `xml:"albumPeak,attr,omitempty" json:"albumPeak,omitempty"`
}

// ArtistID3 is an artist; Album is filled by getArtist.
type ArtistID3 struct {
	ID            string     `xml:"id,attr" json:"id"`
	Name          string     `xml:"name,attr" json:"name"`
	CoverArt      string     `xml:"coverArt,attr,omitempty" json:"coverArt,omitempty"`
	AlbumCount    int        `xml:"albumCount,attr" json:"albumCount"`
	Starred       string     `xml:"starred,attr,omitempty" json:"starred,omitempty"`
	UserRating    int        `xml:"userRating,attr,omitempty" json:"userRating,omitempty"`
	MusicBrainzID string     `xml:"musicBrainzId,attr,omitempty" json:"musicBrainzId,omitempty"`
	Album         []AlbumID3 `xml:"album,omitempty" json:"album,omitempty"`
}

// AlbumID3 is an album; Song is filled by getAlbum.
type AlbumID3 struct {
	ID            string  `xml:"id,attr" json:"id"`
	Name          string  `xml:"name,attr" json:"name"`
	Artist        string  `xml:"artist,attr,omitempty" json:"artist,omitempty"`
	ArtistID      string  `xml:"artistId,attr,omitempty" json:"artistId,omitempty"`
	CoverArt      string  `xml:"coverArt,attr,omitempty" json:"coverArt,omitempty"`
	SongCount     int     `xml:"songCount,attr" json:"songCount"`
	Duration      int     `xml:"duration,attr" json:"duration"`
	Year          int     `xml:"year,attr,omitempty" json:"year,omitempty"`
	Genre         string  `xml:"genre,attr,omitempty" json:"genre,omitempty"`
	Created       string  `xml:"created,attr,omitempty" json:"created,omitempty"`
	Starred       string  `xml:"starred,attr,omitempty" json:"starred,omitempty"`
	UserRating    int     `xml:"userRating,attr,omitempty" json:"userRating,omitempty"`
	MusicBrainzID string  `xml:"musicBrainzId,attr,omitempty" json:"musicBrainzId,omitempty"`
	Song          []Child `xml:"song,omitempty" json:"song,omitempty"`
}

// Index groups artists under a letter.
type Index struct {
	Name   string      `xml:"name,attr" json:"name"`
	Artist []ArtistID3 `xml:"artist" json:"artist"`
}

// Artists is getArtists; Indexes (getIndexes) has the same shape.
type Artists struct {
	IgnoredArticles string  `xml:"ignoredArticles,attr" json:"ignoredArticles"`
	Index           []Index `xml:"index" json:"index"`
}

// Directory is getMusicDirectory.
type Directory struct {
	ID      string  `xml:"id,attr" json:"id"`
	Parent  string  `xml:"parent,attr,omitempty" json:"parent,omitempty"`
	Name    string  `xml:"name,attr" json:"name"`
	Starred string  `xml:"starred,attr,omitempty" json:"starred,omitempty"`
	Child   []Child `xml:"child" json:"child"`
}

// AlbumList is getAlbumList2 and getAlbumList.
type AlbumList struct {
	Album []AlbumID3 `xml:"album" json:"album"`
}

// SongList is getRandomSongs and getSongsByGenre.
type SongList struct {
	Song []Child `xml:"song" json:"song"`
}

// Starred is getStarred2.
type Starred struct {
	Artist []ArtistID3 `xml:"artist" json:"artist"`
	Album  []AlbumID3  `xml:"album" json:"album"`
	Song   []Child     `xml:"song" json:"song"`
}

// SearchResult is search3.
type SearchResult = Starred

// Genre is one genre with its counts; the name is the element's text.
type Genre struct {
	SongCount  int    `xml:"songCount,attr" json:"songCount"`
	AlbumCount int    `xml:"albumCount,attr" json:"albumCount"`
	Value      string `xml:",chardata" json:"value"`
}

// Genres is getGenres.
type Genres struct {
	Genre []Genre `xml:"genre" json:"genre"`
}

// MusicFolder is one music library.
type MusicFolder struct {
	ID   string `xml:"id,attr" json:"id"`
	Name string `xml:"name,attr" json:"name"`
}

// MusicFolders is getMusicFolders.
type MusicFolders struct {
	MusicFolder []MusicFolder `xml:"musicFolder" json:"musicFolder"`
}

// Playlist is a playlist; Entry is filled by getPlaylist.
type Playlist struct {
	ID        string  `xml:"id,attr" json:"id"`
	Name      string  `xml:"name,attr" json:"name"`
	Comment   string  `xml:"comment,attr,omitempty" json:"comment,omitempty"`
	Owner     string  `xml:"owner,attr,omitempty" json:"owner,omitempty"`
	Public    bool    `xml:"public,attr" json:"public"`
	SongCount int     `xml:"songCount,attr" json:"songCount"`
	Duration  int     `xml:"duration,attr" json:"duration"`
	Created   string  `xml:"created,attr" json:"created"`
	Changed   string  `xml:"changed,attr" json:"changed"`
	Entry     []Child `xml:"entry,omitempty" json:"entry,omitempty"`
}

// Playlists is getPlaylists.
type Playlists struct {
	Playlist []Playlist `xml:"playlist" json:"playlist"`
}

// RadioStation is one internet radio station.
type RadioStation struct {
	ID          string `xml:"id,attr" json:"id"`
	Name        string `xml:"name,attr" json:"name"`
	StreamURL   string `xml:"streamUrl,attr" json:"streamUrl"`
	HomepageURL string `xml:"homePageUrl,attr,omitempty" json:"homePageUrl,omitempty"`
}

// RadioStations is getInternetRadioStations.
type RadioStations struct {
	Station []RadioStation `xml:"internetRadioStation" json:"internetRadioStation"`
}

// User is getUser.
type User struct {
	Username            string `xml:"username,attr" json:"username"`
	ScrobblingEnabled   bool   `xml:"scrobblingEnabled,attr" json:"scrobblingEnabled"`
	AdminRole           bool   `xml:"adminRole,attr" json:"adminRole"`
	SettingsRole        bool   `xml:"settingsRole,attr" json:"settingsRole"`
	DownloadRole        bool   `xml:"downloadRole,attr" json:"downloadRole"`
	UploadRole          bool   `xml:"uploadRole,attr" json:"uploadRole"`
	PlaylistRole        bool   `xml:"playlistRole,attr" json:"playlistRole"`
	CoverArtRole        bool   `xml:"coverArtRole,attr" json:"coverArtRole"`
	CommentRole         bool   `xml:"commentRole,attr" json:"commentRole"`
	PodcastRole         bool   `xml:"podcastRole,attr" json:"podcastRole"`
	StreamRole          bool   `xml:"streamRole,attr" json:"streamRole"`
	JukeboxRole         bool   `xml:"jukeboxRole,attr" json:"jukeboxRole"`
	ShareRole           bool   `xml:"shareRole,attr" json:"shareRole"`
	VideoConversionRole bool   `xml:"videoConversionRole,attr" json:"videoConversionRole"`
}

// Extension is one OpenSubsonic extension the server implements.
type Extension struct {
	Name     string `xml:"name,attr" json:"name"`
	Versions []int  `xml:"versions" json:"versions"`
}

// Empty is an element with nothing in it, for the info calls Skein answers
// with no data (artist bios, similar songs) so clients don't show errors.
type Empty struct{}
