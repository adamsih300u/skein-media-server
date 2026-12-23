package subtitles

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/adamsih300u/skein/internal/media"
)

const (
	aheadDelay = 2 * time.Minute // lets a starting server serve viewers first
	aheadEvery = 30 * time.Minute
	aheadPoll  = time.Minute // how often it looks whether viewers are done
)

// Title is one video and the streams the catalog has for it.
type Title struct {
	Path    string
	Streams media.Streams
}

// Ahead reads the subtitles of videos whose index leaves them out, so the
// first viewer does not wait for a read of the whole file. It works on one
// file at a time and waits between files while someone watches.
type Ahead struct {
	Subtitles *Service
	List      func(ctx context.Context) ([]Title, error)
	Watching  func(ctx context.Context) (bool, error)

	// settled is the state of each file that needs no more work. A failed
	// file is settled too: it is read again when it changes or the server
	// restarts.
	settled map[string]string
}

// Run sweeps the catalog now and then until ctx ends.
func (a *Ahead) Run(ctx context.Context) {
	for wait := aheadDelay; sleep(ctx, wait); wait = aheadEvery {
		a.sweep(ctx)
	}
}

func (a *Ahead) sweep(ctx context.Context) {
	titles, err := a.List(ctx)
	if err != nil {
		slog.Warn("subtitles ahead: list", "err", err)
		return
	}
	if a.settled == nil {
		a.settled = map[string]string{}
	}
	start, read, failed := time.Now(), 0, 0
	for _, t := range titles {
		if ctx.Err() != nil {
			return
		}
		done, err := a.prepare(ctx, t)
		switch {
		case ctx.Err() != nil:
			return
		case err != nil:
			failed++
			slog.Warn("subtitles ahead: not read", "file", t.Path, "err", err)
		case done:
			read++
		}
	}
	if read+failed > 0 {
		slog.Info("subtitles ahead: sweep done", "titles", len(titles), "read", read, "failed", failed, "took", time.Since(start).Round(time.Second))
	}
}

// prepare reads one video if it needs it. read is false when it did not.
func (a *Ahead) prepare(ctx context.Context, t Title) (read bool, err error) {
	text := t.Streams.Text()
	if len(text) == 0 {
		return false, nil
	}
	v, err := versionOf(t.Path)
	if err != nil {
		return false, nil // gone, or its share is offline: look again next sweep
	}
	if a.settled[t.Path] == v.state {
		return false, nil
	}
	missing, err := a.Subtitles.missing(v, t.Path, text)
	if err != nil {
		return false, nil
	}
	if want, ok := Pick(missing); ok {
		if !a.waitForViewers(ctx) {
			return false, ctx.Err()
		}
		err = a.Subtitles.readFile(v, text, t.Path, want)
		read = err == nil
	}
	if !errors.Is(err, context.Canceled) {
		a.settled[t.Path] = v.state
	}
	return read, err
}

// waitForViewers returns when nobody watches a video, or false when ctx ends.
func (a *Ahead) waitForViewers(ctx context.Context) bool {
	for {
		busy, err := a.Watching(ctx)
		if err != nil {
			slog.Warn("subtitles ahead: cannot see who is watching", "err", err)
		}
		if err == nil && !busy {
			return ctx.Err() == nil
		}
		if !sleep(ctx, aheadPoll) {
			return false
		}
	}
}

// missing is the tracks that only a read of the whole file can give.
func (s *Service) missing(v version, path string, text media.Streams) (media.Streams, error) {
	var unread media.Streams
	for _, t := range text {
		if !s.store.has(v, t.Index) {
			unread = append(unread, t)
		}
	}
	if len(unread) == 0 {
		return nil, nil
	}
	return unindexed(path, unread)
}

// sleep waits for d. It returns false when ctx ends first.
func sleep(ctx context.Context, d time.Duration) bool {
	select {
	case <-ctx.Done():
		return false
	case <-time.After(d):
		return true
	}
}
