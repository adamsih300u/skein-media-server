package scanner

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
	"time"

	"github.com/google/uuid"

	"github.com/adamsih300u/skein/internal/artwork"
	"github.com/adamsih300u/skein/internal/db/dbq"
	"github.com/adamsih300u/skein/internal/media"
)

// coverTimeout bounds one ffmpeg extraction on a slow mount.
const coverTimeout = 30 * time.Second

// musicCovers lists the tracks of a chunk that carry embedded art.
func musicCovers(w *musicWriter, tracks []musicTrack) []coverJob {
	var out []coverJob
	for _, t := range tracks {
		if id, ok := w.ids[t.album]; ok && t.r.coverCodec != "" {
			out = append(out, coverJob{album: id, path: t.path, codec: t.r.coverCodec})
		}
	}
	return out
}

// coverJob is a track file whose attached picture can serve as its album's cover.
type coverJob struct {
	album uuid.UUID
	path  string
	codec string
}

// extractCovers gives albums that have no cover the picture embedded in
// their first track that has one. Folder art is never replaced: it is read
// later in the scan and takes over from an embedded cover.
func (s *Scanner) extractCovers(ctx context.Context, candidates []coverJob) {
	if s.opts.DataDir == "" {
		return
	}
	jobs := map[uuid.UUID]coverJob{}
	var ids []uuid.UUID
	for _, c := range candidates {
		if _, dup := jobs[c.album]; !dup {
			jobs[c.album] = c
			ids = append(ids, c.album)
		}
	}
	if len(ids) == 0 {
		return
	}
	missing, err := s.q.AlbumsWithoutCover(ctx, ids)
	if err != nil {
		slog.Warn("scan: covers", "err", err)
		return
	}
	for _, id := range missing {
		out, err := s.extractCover(ctx, jobs[id])
		if err == nil {
			err = s.q.InsertEmbeddedCover(ctx, dbq.InsertEmbeddedCoverParams{ItemID: id, Path: out})
		}
		if err != nil && ctx.Err() == nil {
			slog.Warn("scan: embedded cover", "track", jobs[id].path, "err", err)
		}
	}
}

// extractCover writes the picture to the central store and returns its path.
// JPEG and PNG are copied as they are; other formats are converted to JPEG.
func (s *Scanner) extractCover(ctx context.Context, j coverJob) (string, error) {
	ext, codec := ".jpg", "mjpeg"
	switch j.codec {
	case "png":
		ext, codec = ".png", "copy"
	case "mjpeg":
		codec = "copy"
	}
	dest := artwork.CentralPath(s.opts.DataDir, j.album, media.ImagePrimary, 0, ext)
	if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
		return "", err
	}
	part := dest + ".part"
	ctx, cancel := context.WithTimeout(ctx, coverTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, s.opts.FFmpeg, "-v", "error", "-y", "-i", j.path,
		"-an", "-sn", "-map", "0:v:0", "-frames:v", "1", "-c:v", codec, "-f", "image2", "-update", "1", part)
	if out, err := cmd.CombinedOutput(); err != nil {
		_ = os.Remove(part)
		return "", fmt.Errorf("ffmpeg: %w: %s", err, out)
	}
	return dest, os.Rename(part, dest)
}
