package subtitles

import (
	"context"
	"errors"
	"log/slog"
	"path/filepath"
	"strconv"
	"time"

	"github.com/adamsih300u/skein/internal/media"
	"github.com/adamsih300u/skein/internal/transcode"
)

// embedded returns a track inside the file: from disk, through the file's
// index, or by reading the whole file. The read goes on when the caller gives
// up, so asking again joins it or finds it done.
func (s *Service) embedded(ctx context.Context, text media.Streams, path string, index int) ([]byte, error) {
	v, err := versionOf(path)
	if err != nil {
		return nil, err
	}
	if vtt, err := s.store.load(v, index); err == nil {
		return vtt, nil
	}
	done := s.tracks.DoChan(v.key()+"|"+strconv.Itoa(index), func() (any, error) {
		if vtt, err := indexed(path, index); err == nil {
			if err := s.store.save(v, index, vtt); err != nil {
				slog.Warn("subtitle track not kept", "file", path, "track", index, "err", err)
			}
			return vtt, nil
		}
		if err := s.readFile(v, text, path, index); err != nil {
			return nil, err
		}
		return s.store.load(v, index)
	})
	select {
	case r := <-done:
		if r.Err != nil {
			return nil, r.Err
		}
		return r.Val.([]byte), nil
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

// readFile is readAll, joined with any read of the same file under way.
func (s *Service) readFile(v version, text media.Streams, path string, want int) error {
	_, err, _ := s.files.Do(v.key(), func() (any, error) {
		return nil, s.readAll(v, text, path, want)
	})
	return err
}

// readAll reads the whole file once and keeps every text track, so the next
// language costs nothing. If one broken track fails the lot, it reads the
// wanted track alone.
func (s *Service) readAll(v version, text media.Streams, path string, want int) error {
	if s.store.has(v, want) { // another request's read just ended
		return nil
	}
	all := make([]int, len(text))
	for i, t := range text {
		all[i] = t.Index
	}
	start := time.Now()
	err := s.read(v, path, all)
	stopped := errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled)
	if err != nil && !stopped && len(all) > 1 {
		slog.Warn("subtitle tracks failed together; reading one", "file", path, "track", want, "err", err)
		all = []int{want}
		err = s.read(v, path, all)
	}
	if err == nil {
		slog.Info("subtitles read from the whole file", "file", path, "tracks", len(all), "took", time.Since(start).Round(time.Second))
	}
	return err
}

func (s *Service) read(v version, path string, tracks []int) error {
	return s.store.fill(v, tracks, func(dir string) error {
		outs := make([]transcode.SubtitleOut, len(tracks))
		for i, n := range tracks {
			outs[i] = transcode.SubtitleOut{Index: n, Path: filepath.Join(dir, trackFile(n))}
		}
		return s.ffmpeg.Subtitles(path, outs)
	})
}
