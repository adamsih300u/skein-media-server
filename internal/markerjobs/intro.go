package markerjobs

import (
	"context"
	"log/slog"

	"github.com/google/uuid"

	"github.com/adamsih300u/skein/internal/db/dbq"
	"github.com/adamsih300u/skein/internal/markers"
)

// saveFingerprint keeps an episode's fingerprint and works out its intro. The
// third fingerprinted episode of a season also settles the two before it,
// because they had too few to compare with.
func (w *Worker) saveFingerprint(ctx context.Context, job dbq.ClaimMarkerJobRow, src dbq.GetMarkerSourceRow, fp []byte) error {
	err := w.s.q.SaveMarkerFingerprint(ctx, dbq.SaveMarkerFingerprintParams{ItemID: job.ItemID, Attempt: job.Attempt, Fingerprint: fp})
	if err != nil {
		return err
	}
	w.deriveIntro(ctx, job.ItemID, src.ParentID, src.IndexNumber)
	ids, err := w.s.q.ListSeasonFingerprinted(ctx, src.ParentID)
	if err != nil || len(ids) != markers.MinEpisodes {
		return err
	}
	for _, id := range ids {
		if id == job.ItemID {
			continue
		}
		other, err := w.s.q.GetMarkerSource(ctx, id)
		if err != nil {
			return err
		}
		w.deriveIntro(ctx, id, other.ParentID, other.IndexNumber)
	}
	return nil
}

// deriveIntro compares an episode with the nearest others of its season and
// saves the intro, or clears it when they do not agree.
func (w *Worker) deriveIntro(ctx context.Context, id uuid.UUID, season *uuid.UUID, index *int32) {
	span, ok, err := w.intro(ctx, id, season, index)
	if err != nil {
		if ctx.Err() == nil {
			slog.Warn("markers: intro not worked out", "item", id, "err", err)
		}
		return
	}
	p := dbq.SetMarkerIntroParams{ItemID: id}
	if ok {
		p.IntroStartMs, p.IntroEndMs = &span.StartMs, &span.EndMs
	}
	if err := w.s.q.SetMarkerIntro(ctx, p); err != nil && ctx.Err() == nil {
		slog.Warn("markers: intro not saved", "item", id, "err", err)
	}
}

func (w *Worker) intro(ctx context.Context, id uuid.UUID, season *uuid.UUID, index *int32) (markers.Span, bool, error) {
	own, err := w.s.q.GetMarkerFingerprint(ctx, id)
	if err != nil || own == nil {
		return markers.Span{}, false, err
	}
	rows, err := w.s.q.ListSeasonFingerprints(ctx, dbq.ListSeasonFingerprintsParams{Season: season, ItemID: id, IndexNumber: index})
	if err != nil {
		return markers.Span{}, false, err
	}
	others := make([][]uint32, len(rows))
	for i, r := range rows {
		others[i] = markers.Decode(r.Fingerprint)
	}
	span, ok := markers.Intro(markers.Decode(own), others)
	return span, ok, nil
}
