package scanner

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/google/uuid"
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
func (s *Scanner) extractCovers(ctx context.Context, lib uuid.UUID, candidates []coverJob) {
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
	missing, err := s.st.WithoutCover(ctx, lib, ids)
	if err != nil {
		slog.Warn("scan: covers", "err", err)
		return
	}
	for _, id := range missing {
		out, err := s.extractCover(ctx, jobs[id])
		if err == nil {
			err = s.putCover(ctx, id, out)
		}
		if err != nil && ctx.Err() == nil {
			slog.Warn("scan: embedded cover", "track", jobs[id].path, "err", err)
		}
	}
}

func (s *Scanner) extractCover(ctx context.Context, j coverJob) (string, error) {
	ext, codec := ".jpg", "mjpeg"
	switch j.codec {
	case "png":
		ext, codec = ".png", "copy"
	case "mjpeg":
		codec = "copy"
	}
	dest, err := s.scratchImage(j.album, ext)
	if err != nil {
		return "", err
	}
	ctx, cancel := context.WithTimeout(ctx, coverTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, s.opts.FFmpeg, "-v", "error", "-y", "-i", j.path,
		"-an", "-sn", "-map", "0:v:0", "-frames:v", "1", "-c:v", codec, "-f", "image2", "-update", "1", dest)
	if out, err := cmd.CombinedOutput(); err != nil {
		_ = os.Remove(dest)
		return "", fmt.Errorf("ffmpeg: %w: %s", err, out)
	}
	return dest, nil
}

// scratchImage is where an extracted image waits until the Store takes it.
func (s *Scanner) scratchImage(id uuid.UUID, ext string) (string, error) {
	dir := filepath.Join(s.opts.DataDir, "scan-covers")
	return filepath.Join(dir, id.String()+ext), os.MkdirAll(dir, 0o755)
}

// putCover hands the image at path to the Store as the item's cover, then removes the file.
func (s *Scanner) putCover(ctx context.Context, id uuid.UUID, path string) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer os.Remove(path)
	defer f.Close()
	return s.st.PutCover(ctx, id, strings.TrimPrefix(filepath.Ext(path), "."), f)
}
