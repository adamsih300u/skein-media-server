package artwork

import (
	"context"
	"errors"
	"log/slog"
	"slices"
	"time"

	"github.com/google/uuid"

	"github.com/adamsih300u/skein/internal/db/dbq"
	"github.com/adamsih300u/skein/internal/media"
	"github.com/adamsih300u/skein/internal/providers"
	"github.com/adamsih300u/skein/internal/providers/httpx"
)

// item refreshes one queued item's art and metadata, each only if it is due.
// It returns an error only for failures that should stop the whole job.
func (w *Worker) item(ctx context.Context, st *jobState, row dbq.ArtCandidatesRow) error {
	defer st.items.Add(1)
	artDue := st.force || stale(row.ArtCheckedAt, st.cutoff)
	needArt := artDue && (st.force || !hasAll(row))
	needMeta := st.fetchMeta() && (st.force || stale(row.MetaFetchedAt, st.cutoff))
	artOK := true
	if needArt || needMeta {
		j, err := w.itemJob(ctx, st, row)
		if err != nil {
			return fatal(err)
		}
		if needArt {
			var stop error
			if artOK, stop = w.art(ctx, st, row, j); stop != nil {
				return stop
			}
		}
		if needMeta {
			if err := w.meta(ctx, st, row, j); err != nil {
				return err
			}
		}
	}
	if artDue && artOK {
		return w.q.MarkArtChecked(ctx, row.ID)
	}
	return nil
}

// art fills the item's missing images. ok is false when the item should be
// tried again next time; stop is set for failures that end the whole job.
func (w *Worker) art(ctx context.Context, st *jobState, row dbq.ArtCandidatesRow, j ItemJob) (ok bool, stop error) {
	n, err := w.r.Item(ctx, j)
	st.saved.Add(int32(n))
	if err != nil {
		if f := fatal(err); f != nil {
			return false, f
		}
		slog.Warn("art: item failed", "item", row.ID, "name", row.Name, "err", w.r.HTTP.Redact(err.Error()))
		return false, nil
	}
	return true, nil
}

func stale(t *time.Time, cutoff time.Time) bool { return t == nil || t.Before(cutoff) }

// itemJob builds the provider target and disk placement for a row,
// resolving and saving missing ids for movies and series.
func (w *Worker) itemJob(ctx context.Context, st *jobState, row dbq.ArtCandidatesRow) (ItemJob, error) {
	j := ItemJob{
		ID: row.ID, Opts: st.lib.Options, Force: st.force,
		Target: providers.Target{Kind: row.Kind, Name: row.Name, Year: int(deref(row.Year)), IDs: row.ProviderIds},
		Place:  placement{kind: row.Kind, path: derefStr(row.Path), roots: st.lib.Paths},
	}
	switch row.Kind {
	case media.Movie, media.Series:
		ids, err := w.resolve(ctx, j.Target)
		if err != nil {
			return j, err
		}
		if ids != row.ProviderIds {
			if err := w.saveIDs(ctx, row.ID, ids); err != nil {
				return j, err
			}
		}
		j.Target.IDs = ids
		if row.Kind == media.Series {
			st.mu.Lock()
			st.series[row.ID] = seriesInfo{ids: ids, path: j.Place.path}
			st.mu.Unlock()
		}
	case media.Season, media.Episode:
		if row.SeriesID == nil {
			return j, nil
		}
		s, err := w.seriesOf(ctx, st, *row.SeriesID)
		if err != nil {
			return j, err
		}
		j.Target.IDs, j.Place.seriesDir = s.ids, s.path
		if row.Kind == media.Season {
			j.Target.Season = int(deref(row.IndexNumber))
		} else {
			j.Target.Season, j.Target.Episode = int(deref(row.ParentIndexNumber)), int(deref(row.IndexNumber))
		}
		j.Place.season = j.Target.Season
	}
	return j, nil
}

// resolve fills missing ids and saves them. A lookup failure is logged and
// the item continues with the ids it has.
func (w *Worker) resolve(ctx context.Context, t providers.Target) (media.ProviderIDs, error) {
	if t.IDs.TMDB != "" && (t.Kind != media.Series || t.IDs.TVDB != "") {
		return t.IDs, nil
	}
	ids, err := w.r.Providers.ResolveIDs(ctx, t)
	if err != nil {
		if f := fatal(err); f != nil {
			return t.IDs, f
		}
		slog.Warn("art: id lookup failed", "name", t.Name, "err", w.r.HTTP.Redact(err.Error()))
		return t.IDs, nil
	}
	return ids, nil
}

// seriesOf returns a series' ids and folder, from this job or the database.
func (w *Worker) seriesOf(ctx context.Context, st *jobState, id uuid.UUID) (seriesInfo, error) {
	st.mu.Lock()
	s, ok := st.series[id]
	st.mu.Unlock()
	if ok {
		return s, nil
	}
	it, err := w.q.GetItem(ctx, id)
	if err != nil {
		return s, err
	}
	s = seriesInfo{ids: it.ProviderIds, path: derefStr(it.Path)}
	st.mu.Lock()
	st.series[id] = s
	st.mu.Unlock()
	return s, nil
}

// saveIDs persists resolved ids.
func (w *Worker) saveIDs(ctx context.Context, id uuid.UUID, ids media.ProviderIDs) error {
	var first error
	w.q.SetProviderIDs(ctx, []dbq.SetProviderIDsParams{{ID: id, ProviderIds: ids}}).Exec(func(_ int, err error) {
		if err != nil && first == nil {
			first = err
		}
	})
	return first
}

// hasAll reports whether the row already has every wanted kind.
func hasAll(row dbq.ArtCandidatesRow) bool {
	for _, k := range media.WantedImages[row.Kind] {
		if !slices.Contains(row.Have, string(k)) {
			return false
		}
	}
	return true
}

// fatal keeps errors that should stop a job: bad keys and cancellation.
func fatal(err error) error {
	if errors.Is(err, httpx.ErrUnauthorized) || errors.Is(err, context.Canceled) {
		return err
	}
	return nil
}

func deref(p *int32) int32 {
	if p == nil {
		return 0
	}
	return *p
}

func derefStr(p *string) string {
	if p == nil {
		return ""
	}
	return *p
}
