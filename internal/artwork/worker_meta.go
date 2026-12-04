package artwork

import (
	"context"
	"log/slog"

	"github.com/adamsih300u/skein/internal/db/dbq"
)

// fetchMeta reports whether this job should ask providers for descriptive
// text: the library's metadata source must allow it.
func (st *jobState) fetchMeta() bool { return st.lib.Options.MetadataSource.UsesFetch() }

// meta fetches one item's plot, genres and cast and stores them. An item the
// provider knows nothing about is stored empty, so it is not asked again
// until the next recheck. Only failures that end the job are returned.
func (w *Worker) meta(ctx context.Context, st *jobState, row dbq.ArtCandidatesRow, j ItemJob) error {
	m, err := w.r.Providers.Metadata(ctx, j.Target, st.lib.Options.Language)
	if err != nil {
		if f := fatal(err); f != nil {
			return f
		}
		slog.Warn("metadata: item failed", "item", row.ID, "name", row.Name, "err", w.r.HTTP.Redact(err.Error()))
		return nil // try again next time
	}
	return w.q.UpsertFetchedMetadata(ctx, dbq.UpsertFetchedMetadataParams{ItemID: row.ID, LibraryID: st.lib.ID, Fetched: m})
}
