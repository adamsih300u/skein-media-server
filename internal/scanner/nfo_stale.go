package scanner

import (
	"context"
	"os"
	"sync"
	"time"
)

// staleNFOKeys returns the keys with an .nfo that is newer than the time it
// was last read (readAt), or that was never read. Files that can't be
// stat'ed are skipped, so the next scan tries them again.
func staleNFOKeys(ctx context.Context, refs []nfoRef, readAt map[string]*time.Time) map[string]bool {
	stale := map[string]bool{}
	var mu sync.Mutex
	var wg sync.WaitGroup
	sem := make(chan struct{}, nfoWorkers)
	for _, ref := range refs {
		at, known := readAt[ref.key]
		if !known {
			continue
		}
		if at == nil {
			mu.Lock()
			stale[ref.key] = true
			mu.Unlock()
			continue
		}
		if ctx.Err() != nil {
			break
		}
		sem <- struct{}{}
		wg.Go(func() {
			defer func() { <-sem }()
			info, err := os.Stat(ref.path)
			if err != nil || !info.ModTime().After(*at) {
				return
			}
			mu.Lock()
			stale[ref.key] = true
			mu.Unlock()
		})
	}
	wg.Wait()
	return stale
}
