package scanner

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/exec"
	"strconv"

	"github.com/google/uuid"

	"github.com/adamsih300u/skein/internal/apitypes"
	"github.com/adamsih300u/skein/internal/media"
	"github.com/adamsih300u/skein/internal/scanstore"
)

// finishVideos applies .nfo names, folder tags and posters after a scan.
func (s *Scanner) finishVideos(ctx context.Context, lib Library) error {
	if err := s.nameVideos(ctx, lib); err != nil {
		return err
	}
	if err := s.refresh(ctx, lib.Id, nil, scanstore.StepTags); err != nil {
		return err
	}
	return s.grabPosters(ctx, lib.Id)
}

// nameVideos gives each video its .nfo title and year, else its file name.
func (s *Scanner) nameVideos(ctx context.Context, lib Library) error {
	rows, err := s.st.VideoNames(ctx, lib.Id)
	if err != nil {
		return err
	}
	var names []apitypes.ScannerName
	for _, r := range rows {
		var meta media.Metadata
		if lib.ReadNfo {
			meta = r.Nfo
		}
		name, sort, year := media.VideoName(r.Path, meta)
		if name == r.Name && sort == r.SortName && equalYear(year, r.Year) {
			continue
		}
		names = append(names, apitypes.ScannerName{Id: r.Id, Name: name, SortName: sort, Year: year})
	}
	if len(names) == 0 {
		return nil
	}
	return s.st.SetNames(ctx, lib.Id, names)
}

// grabPosters takes a frame for each video that has no image beside it. A
// sidecar image found later replaces the frame.
func (s *Scanner) grabPosters(ctx context.Context, libID uuid.UUID) error {
	if s.opts.DataDir == "" {
		return nil
	}
	rows, err := s.st.WithoutPoster(ctx, libID)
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
		out, err := s.grabFrame(ctx, r.Id, r.Path, ms)
		if err == nil {
			err = s.putCover(ctx, r.Id, out)
		}
		if err != nil && ctx.Err() == nil {
			slog.Warn("scan: poster frame", "path", r.Path, "err", err)
		}
	}
	return nil
}

// grabFrame writes one frame from a fifth of the way in, past title cards.
func (s *Scanner) grabFrame(ctx context.Context, id uuid.UUID, path string, durationMs int64) (string, error) {
	dest, err := s.scratchImage(id, ".jpg")
	if err != nil {
		return "", err
	}
	ctx, cancel := context.WithTimeout(ctx, coverTimeout)
	defer cancel()
	at := strconv.FormatFloat(float64(durationMs)/5000, 'f', 2, 64)
	cmd := exec.CommandContext(ctx, s.opts.FFmpeg, "-v", "error", "-y", "-ss", at, "-i", path,
		"-an", "-sn", "-map", "0:v:0", "-frames:v", "1", "-vf", "scale='min(960,iw)':-2",
		"-c:v", "mjpeg", "-f", "image2", "-update", "1", dest)
	if out, err := cmd.CombinedOutput(); err != nil {
		_ = os.Remove(dest)
		return "", fmt.Errorf("ffmpeg: %w: %s", err, out)
	}
	return dest, nil
}

func equalYear(a, b *int32) bool {
	return (a == nil && b == nil) || (a != nil && b != nil && *a == *b)
}
