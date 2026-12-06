package artwork

import (
	"context"
	"log/slog"
	"sync"
	"time"

	"github.com/adamsih300u/skein/internal/media"
)

// warmWorkers is deliberately small: warming runs beside real traffic.
const warmWorkers = 2

// warmWidths are the sizes the web client asks for, by item kind: grid tiles,
// the mini player and the album header.
func warmWidths(k media.ItemKind) []int {
	switch k {
	case media.Album, media.Artist, media.Author, media.Book:
		return []int{96, 240, 400}
	}
	return []int{240}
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
	for range warmWorkers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range jobs {
				for _, w := range warmWidths(media.ItemKind(rows[i].ItemKind)) {
					_, _ = s.variant(ctx, Request{ItemID: rows[i].ItemID, Kind: media.ImagePrimary, MaxWidth: w})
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
