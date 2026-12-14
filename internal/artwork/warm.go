package artwork

import (
	"context"
	"log/slog"
	"sync"
	"sync/atomic"
	"time"

	"github.com/adamsih300u/skein/internal/media"
)

// warmWorkers is deliberately small: warming runs beside real traffic.
const warmWorkers = 2

// warmWidths are the ladder rungs clients land on, by item kind. Grid tiles
// round to 180 (web 1x), 360 (web 2x, iPhone) and 480 (Roku, iPad, title
// pages). Music also uses the 96 px mini player.
func warmWidths(k media.ItemKind) []int {
	switch k {
	case media.Album, media.Artist, media.Author, media.Book:
		return []int{96, 180, 360, 480}
	}
	return []int{180, 360, 480}
}

// warmLogEvery is how many items pass between progress lines.
const warmLogEvery = 500

// warmEvery is how often the sweep looks for pictures added since the last one.
const warmEvery = 30 * time.Minute

// KeepWarm runs Warm now and then every warmEvery, so titles the scanner adds
// are drawn before anyone opens them. A sweep over drawn pictures only checks
// files. It returns when ctx ends.
func (s *Service) KeepWarm(ctx context.Context) {
	t := time.NewTicker(warmEvery)
	defer t.Stop()
	for {
		s.Warm(ctx)
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
	}
}

// Warm resizes covers and posters before anyone asks, so a first visit to a
// page reads cached files instead of decoding full-size originals. It skips
// what is already cached, so a restart costs little. It returns when done or
// when ctx ends.
func (s *Service) Warm(ctx context.Context) {
	rows, err := s.q.WarmImageCandidates(ctx)
	if err != nil {
		slog.Warn("art warm: list", "err", err)
		return
	}
	start := time.Now()
	jobs := make(chan int)
	var wg sync.WaitGroup
	var done atomic.Int64
	for range warmWorkers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range jobs {
				for _, w := range warmWidths(media.ItemKind(rows[i].ItemKind)) {
					_, _ = s.variant(ctx, Request{ItemID: rows[i].ItemID, Kind: media.ImagePrimary, MaxWidth: w})
				}
				if n := done.Add(1); n%warmLogEvery == 0 {
					slog.Info("art warm: progress", "items", n, "of", len(rows), "took", time.Since(start).Round(time.Second))
				}
			}
		}()
	}
	for i := range rows {
		select {
		case jobs <- i:
		case <-ctx.Done():
			close(jobs)
			wg.Wait()
			return
		}
	}
	close(jobs)
	wg.Wait()
	slog.Info("art warm: done", "items", len(rows), "took", time.Since(start).Round(time.Second))
}
