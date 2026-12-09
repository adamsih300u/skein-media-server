package jellyfin

import (
	"time"

	"github.com/google/uuid"

	"github.com/adamsih300u/skein/internal/auth"
	"github.com/adamsih300u/skein/internal/catalog"
	"github.com/adamsih300u/skein/internal/media"
)

// ticksPerMs converts milliseconds to .NET ticks (100ns), Jellyfin's unit.
const ticksPerMs = 10_000

var itemTypes = map[media.ItemKind]string{
	media.Movie: "Movie", media.Series: "Series", media.Season: "Season", media.Episode: "Episode",
	media.Artist: "MusicArtist", media.Album: "MusicAlbum", media.Track: "Audio",
	// Audiobooks: clients without book support browse authors and books as
	// folders and play a book's parts, which are plain audio files.
	media.Author: "Folder", media.Book: "Folder", media.Part: "Audio",
}

var collectionTypes = map[media.LibraryKind]string{media.Movies: "movies", media.Shows: "tvshows", media.Music: "music", media.Audiobooks: "books", media.Videos: "homevideos"}

func (a *api) userDto(p auth.Principal) UserDto {
	return a.accountDto(auth.UserInfo{ID: p.UserID, Name: p.UserName, IsAdmin: p.IsAdmin,
		AllLibraries: p.AllLibraries, Libraries: p.Libraries})
}

// accountDto maps an account; Policy shows its real library access so
// clients that gate UI on it behave.
func (a *api) accountDto(u auth.UserInfo) UserDto {
	folders := make([]string, len(u.Libraries))
	for i, l := range u.Libraries {
		folders[i] = formatID(l)
	}
	return UserDto{
		Name: u.Name, ServerID: a.serverID(), ID: formatID(u.ID),
		HasPassword: true, HasConfiguredPassword: true,
		Policy: UserPolicy{
			IsAdministrator: u.IsAdmin, IsDisabled: u.Disabled,
			EnableAllFolders: u.IsAdmin || u.AllLibraries, EnabledFolders: folders,
			EnableMediaPlayback: true, EnableAudioPlaybackTranscoding: true, EnableVideoPlaybackTranscoding: true,
			EnablePlaybackRemuxing: true, EnableContentDownloading: true, EnableRemoteAccess: true,
			SyncPlayAccess: "CreateAndJoinGroups", EnableUserPreferenceAccess: true,
			AuthenticationProviderID: "Jellyfin.Server.Implementations.Users.DefaultAuthenticationProvider",
			PasswordResetProviderID:  "Jellyfin.Server.Implementations.Users.DefaultPasswordResetProvider",
		},
		Configuration: UserConfiguration{
			PlayDefaultAudioTrack: true, SubtitleMode: "Default", RememberAudioSelections: true,
			RememberSubtitleSelections: true, EnableNextEpisodeAutoPlay: true,
			OrderedViews: []string{}, LatestItemsExcludes: []string{}, MyMediaExcludes: []string{}, GroupedFolders: []string{},
		},
	}
}

// libraryDto maps a library. Its Primary image is the shared tile picture.
func (a *api) libraryDto(l catalog.Library, tileTag string) BaseItemDto {
	id := formatID(l.ID)
	tags := map[string]string{}
	if tileTag != "" {
		tags["Primary"] = tileTag
	}
	count := l.ItemCount
	return BaseItemDto{
		Name: l.Name, ServerID: a.serverID(), ID: id, Type: "CollectionFolder", IsFolder: true,
		CollectionType: collectionTypes[l.Kind], MediaType: "Unknown", ChildCount: &count,
		LocationType: "FileSystem", ImageTags: tags, BackdropImageTags: []string{},
		UserData: UserItemData{Key: id, ItemID: id},
	}
}

// itemDto maps a catalog item. names resolves series and season names.
func (a *api) itemDto(it catalog.Item, names map[uuid.UUID]string, children map[uuid.UUID]int64) BaseItemDto {
	id := formatID(it.ID)
	d := BaseItemDto{
		Name: it.Name, ServerID: a.serverID(), ID: id, Type: itemTypes[it.Kind], IsFolder: !it.Kind.Playable(),
		ParentID: formatIDp(it.ParentID), IndexNumber: it.IndexNumber, ParentIndexNumber: it.ParentIndexNumber,
		ProductionYear: it.Year, Width: it.Width, Height: it.Height,
		DateCreated: it.DateAdded.UTC().Format(time.RFC3339Nano), LocationType: "FileSystem",
		ImageTags: map[string]string{}, BackdropImageTags: []string{}, UserData: UserItemData{Key: id, ItemID: id},
		MediaType: "Unknown", ProviderIDs: providerIDs(it),
	}
	if it.Kind.Playable() {
		d.MediaType = "Video"
	}
	if it.Kind.IsMusic() || it.Kind.IsAudio() {
		d.MediaType = "Audio"
	}
	if it.Container != nil {
		d.Container = *it.Container
	}
	if it.DurationMs != nil {
		t := *it.DurationMs * ticksPerMs
		d.RunTimeTicks = &t
	}
	if it.ParentID == nil {
		d.ParentID = formatID(it.LibraryID)
	}
	if it.SeriesID != nil {
		d.SeriesID, d.SeriesName = formatID(*it.SeriesID), names[*it.SeriesID]
	}
	if it.Kind == media.Episode && it.ParentID != nil {
		d.SeasonID, d.SeasonName = formatID(*it.ParentID), names[*it.ParentID]
	}
	if n, ok := children[it.ID]; ok {
		d.ChildCount = &n
	}
	return d
}

func (a *api) serverID() string { return string(a.Info.ID) }
