package catalog

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/adamsih300u/skein/internal/db/dbq"
	"github.com/adamsih300u/skein/internal/media"
	"github.com/adamsih300u/skein/internal/tagwrite"
)

// MusicTagState is what an admin sees when editing an album's or track's tags.
type MusicTagState struct {
	Current media.MusicEdit
	Tracks  int
	Blocked string // why the files cannot be changed
	Job     *dbq.TagJob
}

// MusicTags returns the editable tags of an album or track.
func (s *Store) MusicTags(ctx context.Context, id uuid.UUID) (MusicTagState, error) {
	it, err := s.adminItem(ctx, id)
	if err != nil {
		return MusicTagState{}, err
	}
	if it.Kind != media.Album && it.Kind != media.Track {
		return MusicTagState{}, fmt.Errorf("%w: only albums and tracks have file tags to edit", ErrNotFound)
	}
	info, err := s.q.GetMusicInfoRow(ctx, id)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return MusicTagState{}, err
	}
	files, err := s.q.TagTargets(ctx, id)
	if err != nil {
		return MusicTagState{}, err
	}
	genres := nonNilStrings(info.Genres)
	out := MusicTagState{Tracks: len(files), Current: media.MusicEdit{
		AlbumArtist: &info.AlbumArtist, Album: &info.Album, Year: it.Year, Genres: &genres, Compilation: &info.Compilation,
	}}
	if it.Kind == media.Track {
		out.Current.Title, out.Current.Artist = &it.Name, &info.Artist
		out.Current.Track, out.Current.Disc = it.IndexNumber, it.ParentIndexNumber
	} else {
		out.Current.Album = &it.Name
	}
	// One probe per folder: a multi-disc album can span several.
	seen := map[string]bool{}
	for _, f := range files {
		dir := filepath.Dir(*f.Path)
		if seen[dir] {
			continue
		}
		seen[dir] = true
		if err := tagwrite.Writable(dir); err != nil {
			out.Blocked = err.Error()
			break
		}
	}
	job, err := s.q.LatestTagJob(ctx, id)
	if err == nil {
		out.Job = &job
	} else if !errors.Is(err, pgx.ErrNoRows) {
		return MusicTagState{}, err
	}
	return out, nil
}

// WriteMusicTags queues a change to the files of an album or track.
func (s *Store) WriteMusicTags(ctx context.Context, id uuid.UUID, e media.MusicEdit) (MusicTagState, error) {
	st, err := s.MusicTags(ctx, id)
	if err != nil {
		return st, err
	}
	it, err := s.adminItem(ctx, id)
	if err != nil {
		return st, err
	}
	for _, p := range []*string{e.Title, e.Artist, e.AlbumArtist, e.Album} {
		if p != nil {
			if *p = strings.TrimSpace(*p); *p == "" {
				return st, fmt.Errorf("%w: names cannot be empty", ErrInvalid)
			}
		}
	}
	switch {
	case len(e.Tags()) == 0:
		return st, fmt.Errorf("%w: nothing to change", ErrInvalid)
	case it.Kind == media.Album && e.TrackOnly():
		return st, fmt.Errorf("%w: title, artist and numbers are per track", ErrInvalid)
	case st.Blocked != "":
		return st, fmt.Errorf("%w: %s", ErrConflict, st.Blocked)
	}
	job, err := s.q.CreateTagJob(ctx, dbq.CreateTagJobParams{ItemID: id, LibraryID: it.LibraryID, Changes: e})
	var pg *pgconn.PgError
	if errors.As(err, &pg) && pg.Code == "23505" {
		return st, fmt.Errorf("%w: a change to this item is still being written", ErrConflict)
	}
	st.Job = &job
	return st, err
}
