package scanner

import (
	"context"
	"os"
	"sync"
	"time"

	"github.com/google/uuid"

	"github.com/adamsih300u/skein/internal/apitypes"
	"github.com/adamsih300u/skein/internal/nfo"
	"github.com/adamsih300u/skein/internal/scanstore"
)

// nfoWorkers bounds concurrent .nfo reads over NFS.
const nfoWorkers = 8

// writeNFO reads the .nfo files of items not read since the last reset, or
// edited since they were read, and stores their ids and text. An .nfo with
// no usable fields is still recorded, so it is not read again on every scan.
func (s *Scanner) writeNFO(ctx context.Context, libID uuid.UUID, nfos []nfoRef, ids map[string]uuid.UUID) error {
	keys := make([]string, 0, len(nfos))
	for _, n := range nfos {
		if _, ok := ids[n.key]; ok {
			keys = append(keys, n.key)
		}
	}
	rows, err := s.st.NfoStates(ctx, libID, keys)
	if err != nil || len(rows) == 0 {
		return err
	}
	need := make(map[uuid.UUID]apitypes.ScannerNfoState, len(rows))
	readAt := make(map[string]*time.Time, len(rows))
	for _, r := range rows {
		need[r.Id] = r
		readAt[r.Key] = r.NfoAt
	}
	stale := staleNFOKeys(ctx, nfos, readAt)
	var todo []nfoRef
	for _, n := range nfos {
		if stale[n.key] {
			todo = append(todo, n)
		}
	}
	if len(todo) == 0 {
		return nil
	}
	found := readNFOs(ctx, todo)
	docs := make([]apitypes.ScannerNfoDocument, 0, len(found))
	for key, doc := range found {
		id := ids[key]
		d := apitypes.ScannerNfoDocument{ItemId: id, Nfo: doc.Meta}
		if merged := doc.IDs.Merge(need[id].ProviderIds); merged != need[id].ProviderIds {
			d.ProviderIds = &merged
		}
		docs = append(docs, d)
	}
	if err := s.st.WriteNfo(ctx, libID, docs); err != nil {
		return err
	}
	return s.refresh(ctx, libID, nil, scanstore.StepTags)
}

// readNFOs parses .nfo files concurrently, keyed by item key. Files that
// can't be opened are left out, so the next scan tries them again.
func readNFOs(ctx context.Context, refs []nfoRef) map[string]nfo.Doc {
	out := map[string]nfo.Doc{}
	var mu sync.Mutex
	var wg sync.WaitGroup
	sem := make(chan struct{}, nfoWorkers)
	for _, ref := range refs {
		if ctx.Err() != nil {
			break
		}
		sem <- struct{}{}
		wg.Go(func() {
			defer func() { <-sem }()
			f, err := os.Open(ref.path)
			if err != nil {
				return
			}
			doc := nfo.Parse(f)
			f.Close()
			mu.Lock()
			out[ref.key] = out[ref.key].Merge(doc)
			mu.Unlock()
		})
	}
	wg.Wait()
	return out
}
