package catalog

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/adamsih300u/skein/internal/db/dbq"
)

// ErrReadOnly means the caller can see a playlist but may not change it.
var ErrReadOnly = errors.New("playlist is read-only for you")

// Bounds on one playlist and one request.
const (
	maxPlaylistName    = 200
	maxPlaylistDesc    = 1000
	maxEntriesPerCall  = 1000
	maxPlaylistEntries = 20000
)

// Playlist is a playlist as one viewer sees it: counts and length cover only
// the tracks that viewer may see.
type Playlist = dbq.GetPlaylistRow

// PlaylistTrack is one entry of a playlist.
type PlaylistTrack struct {
	EntryID uuid.UUID
	Item    Item
}

// PlaylistView is a playlist with its visible tracks and the caller's data for them.
type PlaylistView struct {
	Playlist
	Tracks   []PlaylistTrack
	UserData map[uuid.UUID]UserData
}

// Share is one user a playlist is shared with.
type Share struct {
	UserID  uuid.UUID
	Name    string
	CanEdit bool
}

// Playlists lists the playlists the caller owns or may see.
func (s *Store) Playlists(ctx context.Context) ([]Playlist, error) {
	var out []Playlist
	err := s.read(ctx, func(q *dbq.Queries, _ pgx.Tx) error {
		rows, err := q.ListPlaylists(ctx)
		for _, r := range rows {
			out = append(out, Playlist(r))
		}
		return err
	})
	return out, err
}

// CreatePlaylist makes a playlist owned by the caller, optionally with tracks.
func (s *Store) CreatePlaylist(ctx context.Context, name, desc string, items []uuid.UUID) (Playlist, error) {
	name, desc = strings.TrimSpace(name), strings.TrimSpace(desc)
	if err := checkPlaylistText(name, desc); err != nil {
		return Playlist{}, err
	}
	var out Playlist
	err := s.write(ctx, func(q *dbq.Queries, _ pgx.Tx) error {
		p, err := q.CreatePlaylist(ctx, dbq.CreatePlaylistParams{Name: name, Description: desc})
		if err != nil {
			return err
		}
		if len(items) > 0 {
			if _, err := q.AddPlaylistEntries(ctx, dbq.AddPlaylistEntriesParams{PlaylistID: p.ID, ItemIds: items}); err != nil {
				return err
			}
		}
		out, err = q.GetPlaylist(ctx, p.ID)
		return err
	})
	return out, err
}

func checkPlaylistText(name, desc string) error {
	if name == "" || len(name) > maxPlaylistName {
		return fmt.Errorf("%w: a name of 1 to %d characters is required", ErrInvalid, maxPlaylistName)
	}
	if len(desc) > maxPlaylistDesc {
		return fmt.Errorf("%w: description is longer than %d characters", ErrInvalid, maxPlaylistDesc)
	}
	return nil
}

// PlaylistByID returns a playlist with the tracks the caller may see.
func (s *Store) PlaylistByID(ctx context.Context, id uuid.UUID) (PlaylistView, error) {
	var v PlaylistView
	err := s.read(ctx, func(q *dbq.Queries, _ pgx.Tx) error {
		p, err := q.GetPlaylist(ctx, id)
		if err != nil {
			return err
		}
		rows, err := q.PlaylistTracks(ctx, id)
		if err != nil {
			return err
		}
		items := make([]Item, len(rows))
		v = PlaylistView{Playlist: p, Tracks: make([]PlaylistTrack, len(rows))}
		for i, r := range rows {
			items[i] = r.Item
			v.Tracks[i] = PlaylistTrack{EntryID: r.EntryID, Item: r.Item}
		}
		v.UserData, err = userData(ctx, q, items)
		return err
	})
	return v, notFound(err)
}

// UpdatePlaylist changes the fields that are set. Only the owner may.
func (s *Store) UpdatePlaylist(ctx context.Context, id uuid.UUID, name, desc, share *string) (Playlist, error) {
	if share != nil && *share != "private" && *share != "all" {
		return Playlist{}, fmt.Errorf("%w: share must be private or all", ErrInvalid)
	}
	for _, p := range []*string{name, desc} {
		if p != nil {
			*p = strings.TrimSpace(*p)
		}
	}
	if name != nil && (*name == "" || len(*name) > maxPlaylistName) || desc != nil && len(*desc) > maxPlaylistDesc {
		return Playlist{}, fmt.Errorf("%w: name or description is the wrong length", ErrInvalid)
	}
	var out Playlist
	err := s.write(ctx, func(q *dbq.Queries, _ pgx.Tx) error {
		if err := mustOwn(ctx, q, id); err != nil {
			return err
		}
		if _, err := q.UpdatePlaylist(ctx, dbq.UpdatePlaylistParams{ID: id, Name: name, Description: desc, Share: share}); err != nil {
			return err
		}
		var err error
		out, err = q.GetPlaylist(ctx, id)
		return err
	})
	return out, notFound(err)
}

// DeletePlaylist removes a playlist its owner no longer wants.
func (s *Store) DeletePlaylist(ctx context.Context, id uuid.UUID) error {
	return s.write(ctx, func(q *dbq.Queries, _ pgx.Tx) error {
		if err := mustOwn(ctx, q, id); err != nil {
			return notFound(err)
		}
		_, err := q.DeletePlaylist(ctx, id)
		return err
	})
}

// mustOwn is nil for the owner, ErrReadOnly for someone else who can see the
// playlist, and ErrNotFound for anyone who can't.
func mustOwn(ctx context.Context, q *dbq.Queries, id uuid.UUID) error {
	p, err := q.GetPlaylist(ctx, id)
	if err != nil {
		return err
	}
	if !p.Mine {
		return ErrReadOnly
	}
	return nil
}

// mustEdit is like mustOwn but also lets an editor through.
func mustEdit(ctx context.Context, q *dbq.Queries, id uuid.UUID) error {
	p, err := q.GetPlaylist(ctx, id)
	if err != nil {
		return err
	}
	if !p.CanEdit {
		return ErrReadOnly
	}
	return nil
}

// AddToPlaylist appends tracks the caller can see. It returns how many were added.
func (s *Store) AddToPlaylist(ctx context.Context, id uuid.UUID, items []uuid.UUID) (int64, error) {
	if len(items) == 0 || len(items) > maxEntriesPerCall {
		return 0, fmt.Errorf("%w: give 1 to %d track ids", ErrInvalid, maxEntriesPerCall)
	}
	var n int64
	err := s.write(ctx, func(q *dbq.Queries, _ pgx.Tx) error {
		if err := mustEdit(ctx, q, id); err != nil {
			return err
		}
		p, err := q.GetPlaylist(ctx, id)
		if err != nil {
			return err
		}
		if p.TrackCount+int64(len(items)) > maxPlaylistEntries {
			return fmt.Errorf("%w: a playlist holds at most %d tracks", ErrInvalid, maxPlaylistEntries)
		}
		if n, err = q.AddPlaylistEntries(ctx, dbq.AddPlaylistEntriesParams{PlaylistID: id, ItemIds: items}); err != nil {
			return err
		}
		return q.TouchPlaylist(ctx, id)
	})
	return n, notFound(err)
}

// RemoveFromPlaylist deletes one entry.
func (s *Store) RemoveFromPlaylist(ctx context.Context, id, entry uuid.UUID) error {
	err := s.write(ctx, func(q *dbq.Queries, _ pgx.Tx) error {
		if err := mustEdit(ctx, q, id); err != nil {
			return err
		}
		n, err := q.RemovePlaylistEntry(ctx, dbq.RemovePlaylistEntryParams{PlaylistID: id, ID: entry})
		if err == nil && n == 0 {
			err = pgx.ErrNoRows
		}
		if err == nil {
			err = q.TouchPlaylist(ctx, id)
		}
		return err
	})
	return notFound(err)
}

// OrderPlaylist moves the named entries to the front, in the order given.
func (s *Store) OrderPlaylist(ctx context.Context, id uuid.UUID, entries []uuid.UUID) error {
	if len(entries) > maxPlaylistEntries {
		return fmt.Errorf("%w: too many entries", ErrInvalid)
	}
	err := s.write(ctx, func(q *dbq.Queries, _ pgx.Tx) error {
		if err := mustEdit(ctx, q, id); err != nil {
			return err
		}
		if _, err := q.OrderPlaylistEntries(ctx, dbq.OrderPlaylistEntriesParams{PlaylistID: id, EntryIds: entries}); err != nil {
			return err
		}
		return q.TouchPlaylist(ctx, id)
	})
	return notFound(err)
}
