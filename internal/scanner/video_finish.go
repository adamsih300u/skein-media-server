package scanner

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"

	"github.com/google/uuid"

	"github.com/adamsih300u/skein/internal/artwork"
	"github.com/adamsih300u/skein/internal/db/dbq"
	"github.com/adamsih300u/skein/internal/media"
)

// finishVideos applies .nfo names, folder tags and posters after a scan.
func (s *Scanner) finishVideos(ctx context.Context, lib dbq.Library) error {
	if err := s.nameVideos(ctx, lib); err != nil {
		return err
	}
	if err := s.q.RefreshItemTags(ctx, dbq.RefreshItemTagsParams{LibraryID: lib.ID}); err != nil {
		return err
	}
	return s.grabPosters(ctx, lib.ID)
}

// nameVideos gives each video its .nfo title and year, else its file name.
func (s *Scanner) nameVideos(ctx context.Context, lib dbq.Library) error {
	rows, err := s.q.VideoNames(ctx, lib.ID)
	if err != nil {
		return err
	}
	for _, r := range rows {
		var meta media.Metadata
		if lib.Options.ReadNFO {
			if err := json.Unmarshal(r.Nfo, &meta); err != nil {
				return err
			}
		}
		name, sort, year := media.VideoName(r.Path, r.Year, meta)
		if name == r.Name && sort == r.SortName && equalYear(year, r.Year) {
			continue
		}
		if err := s.q.SetScannedName(ctx, dbq.SetScannedNameParams{ID: r.ID, Name: name, SortName: sort, Year: year}); err != nil {
			return err
		}
	}
	return nil
}

// grabPosters takes a frame for each video that has no image beside it. A
// sidecar image found later replaces the frame.
func (s *Scanner) grabPosters(ctx context.Context, libID uuid.UUID) error {
	if s.opts.DataDir == "" {
		return nil
	}
	rows, err := s.q.VideosWithoutPoster(ctx, libID)
	if err != nil {
		return err
	}
	for _, r := range rows {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		var ms int64
		if r.DurationMs != nil {
			ms = *r.DurationMs
		}
		out, err := s.grabFrame(ctx, r.ID, r.Path, ms)
		if err == nil {
			err = s.q.InsertEmbeddedCover(ctx, dbq.InsertEmbeddedCoverParams{ItemID: r.ID, Path: out})
		}
		if err != nil && ctx.Err() == nil {
			slog.Warn("scan: poster frame", "path", r.Path, "err", err)
		}
	}
	return nil
}

// grabFrame writes one frame from a fifth of the way in, past title cards.
func (s *Scanner) grabFrame(ctx context.Context, id uuid.UUID, path string, durationMs int64) (string, error) {
	dest := artwork.CentralPath(s.opts.DataDir, id, media.ImagePrimary, 0, ".jpg")
	if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
		return "", err
	}
	part := dest + ".part"
	ctx, cancel := context.WithTimeout(ctx, coverTimeout)
	defer cancel()
	at := strconv.FormatFloat(float64(durationMs)/5000, 'f', 2, 64)
	cmd := exec.CommandContext(ctx, s.opts.FFmpeg, "-v", "error", "-y", "-ss", at, "-i", path,
		"-an", "-sn", "-map", "0:v:0", "-frames:v", "1", "-vf", "scale='min(960,iw)':-2",
		"-c:v", "mjpeg", "-f", "image2", "-update", "1", part)
	if out, err := cmd.CombinedOutput(); err != nil {
		_ = os.Remove(part)
		return "", fmt.Errorf("ffmpeg: %w: %s", err, out)
	}
	return dest, os.Rename(part, dest)
}

func equalYear(a, b *int32) bool {
	return (a == nil && b == nil) || (a != nil && b != nil && *a == *b)
}
