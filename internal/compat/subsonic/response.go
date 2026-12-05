package subsonic

import (
	"encoding/json"
	"encoding/xml"
	"net/http"

	"github.com/adamsih300u/skein/internal/version"
)

// apiVersion is the Subsonic API level Skein speaks, with OpenSubsonic on top.
const apiVersion = "1.16.1"

// Subsonic error codes.
const (
	codeGeneric     = 0
	codeMissing     = 10
	codeBadAuth     = 40
	codeConflict    = 43
	codeBadAPIKey   = 44
	codeNotAllowed  = 50
	codeNotFound    = 70
	codeUnsupported = 0
)

// Response is the envelope every call answers with. Exactly one payload
// field is set on success.
type Response struct {
	XMLName       xml.Name `xml:"subsonic-response" json:"-"`
	XMLNS         string   `xml:"xmlns,attr" json:"-"`
	Status        string   `xml:"status,attr" json:"status"`
	Version       string   `xml:"version,attr" json:"version"`
	Type          string   `xml:"type,attr" json:"type"`
	ServerVersion string   `xml:"serverVersion,attr" json:"serverVersion"`
	OpenSubsonic  bool     `xml:"openSubsonic,attr" json:"openSubsonic"`
	Error         *Error   `xml:"error,omitempty" json:"error,omitempty"`

	MusicFolders          *MusicFolders  `xml:"musicFolders,omitempty" json:"musicFolders,omitempty"`
	Indexes               *Artists       `xml:"indexes,omitempty" json:"indexes,omitempty"`
	Artists               *Artists       `xml:"artists,omitempty" json:"artists,omitempty"`
	Artist                *ArtistID3     `xml:"artist,omitempty" json:"artist,omitempty"`
	Album                 *AlbumID3      `xml:"album,omitempty" json:"album,omitempty"`
	Song                  *Child         `xml:"song,omitempty" json:"song,omitempty"`
	Directory             *Directory     `xml:"directory,omitempty" json:"directory,omitempty"`
	AlbumList             *AlbumList     `xml:"albumList,omitempty" json:"albumList,omitempty"`
	AlbumList2            *AlbumList     `xml:"albumList2,omitempty" json:"albumList2,omitempty"`
	RandomSongs           *SongList      `xml:"randomSongs,omitempty" json:"randomSongs,omitempty"`
	SongsByGenre          *SongList      `xml:"songsByGenre,omitempty" json:"songsByGenre,omitempty"`
	Starred2              *Starred       `xml:"starred2,omitempty" json:"starred2,omitempty"`
	SearchResult3         *SearchResult  `xml:"searchResult3,omitempty" json:"searchResult3,omitempty"`
	Genres                *Genres        `xml:"genres,omitempty" json:"genres,omitempty"`
	Playlists             *Playlists     `xml:"playlists,omitempty" json:"playlists,omitempty"`
	Playlist              *Playlist      `xml:"playlist,omitempty" json:"playlist,omitempty"`
	InternetRadioStations *RadioStations `xml:"internetRadioStations,omitempty" json:"internetRadioStations,omitempty"`
	User                  *User          `xml:"user,omitempty" json:"user,omitempty"`
	ScanStatus            *ScanStatus    `xml:"scanStatus,omitempty" json:"scanStatus,omitempty"`
	License               *License       `xml:"license,omitempty" json:"license,omitempty"`
	Extensions            []Extension    `xml:"openSubsonicExtensions,omitempty" json:"openSubsonicExtensions,omitempty"`
	NowPlaying            *Empty         `xml:"nowPlaying,omitempty" json:"nowPlaying,omitempty"`
	ArtistInfo2           *Empty         `xml:"artistInfo2,omitempty" json:"artistInfo2,omitempty"`
	AlbumInfo             *Empty         `xml:"albumInfo,omitempty" json:"albumInfo,omitempty"`
	TopSongs              *Empty         `xml:"topSongs,omitempty" json:"topSongs,omitempty"`
	SimilarSongs2         *Empty         `xml:"similarSongs2,omitempty" json:"similarSongs2,omitempty"`
}

// Error is a failed call's reason.
type Error struct {
	Code    int    `xml:"code,attr" json:"code"`
	Message string `xml:"message,attr" json:"message"`
}

// ScanStatus is getScanStatus.
type ScanStatus struct {
	Scanning bool `xml:"scanning,attr" json:"scanning"`
}

// License is getLicense; Skein has no licensing, so it is always valid.
type License struct {
	Valid bool `xml:"valid,attr" json:"valid"`
}

func envelope(status string) Response {
	return Response{
		XMLNS: "http://subsonic.org/restapi", Status: status, Version: apiVersion,
		Type: "skein", ServerVersion: version.Version, OpenSubsonic: true,
	}
}

// format is how the caller wants the answer: xml (the default) or json.
type format string

const (
	formatXML  format = "xml"
	formatJSON format = "json"
)

func readFormat(f string) format {
	if f == "json" || f == "jsonp" {
		return formatJSON
	}
	return formatXML
}

// write sends resp. Subsonic answers errors with HTTP 200 too; the status
// attribute carries the outcome.
func (f format) write(w http.ResponseWriter, resp Response) {
	w.Header().Set("Cache-Control", "no-store")
	if f == formatJSON {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		_ = json.NewEncoder(w).Encode(map[string]Response{"subsonic-response": resp})
		return
	}
	w.Header().Set("Content-Type", "text/xml; charset=utf-8")
	_, _ = w.Write([]byte(xml.Header))
	_ = xml.NewEncoder(w).Encode(resp)
}

func (f format) fail(w http.ResponseWriter, code int, msg string) {
	resp := envelope("failed")
	resp.Error = &Error{Code: code, Message: msg}
	f.write(w, resp)
}
