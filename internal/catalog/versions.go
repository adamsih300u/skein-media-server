package catalog

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/adamsih300u/skein/internal/db/dbq"
	"github.com/adamsih300u/skein/internal/media"
)

// leadOf is the item that holds user data for id: id itself, or the lead of
// the title id is a version of (ADR 0080).
func leadOf(ctx context.Context, q *dbq.Queries, id uuid.UUID) (uuid.UUID, error) {
	it, err := q.GetItem(ctx, id)
	if err != nil {
		if err == pgx.ErrNoRows { // an extra or an unknown id has no versions
			return id, nil
		}
		return id, err
	}
	if it.VersionOf != nil {
		return *it.VersionOf, nil
	}
	return id, nil
}

// Versions lists the files of the title id belongs to, lead first. Each file
// carries the caller's resume point, which lives on the lead. An item with one
// file returns a list of one. Extras and unknown ids are ErrNotFound or a
// single file, as File reports.
func (s *Store) Versions(ctx context.Context, id uuid.UUID) ([]File, error) {
	var out []File
	err := s.read(ctx, func(q *dbq.Queries, _ pgx.Tx) error {
		lead, err := leadOf(ctx, q, id)
		if err != nil {
			return err
		}
		rows, err := q.ListVersions(ctx, lead)
		if err != nil {
			return err
		}
		leadFile, err := file(ctx, q, lead)
		if err != nil {
			return err
		}
		out = []File{leadFile}
		for _, it := range rows {
			if it.ID == lead || it.Path == nil || !it.Kind.Playable() {
				continue
			}
			out = append(out, File{
				Kind: it.Kind, ID: it.ID, Path: *it.Path, Container: deref(it.Container), Streams: it.Streams,
				DurationMs: deref(it.DurationMs), SizeBytes: deref(it.SizeBytes), ResumeMs: leadFile.ResumeMs,
			})
		}
		return nil
	})
	return out, err
}

// Label names a file so a person can tell versions apart: "1080p hevc", from
// its first video stream.
func (f File) Label() string {
	for _, s := range f.Streams {
		if s.Type == media.Video {
			if s.Height > 0 {
				return fmt.Sprintf("%dp %s", s.Height, s.Codec)
			}
			return s.Codec
		}
	}
	return "Default"
}
