package convertjobs_test

import (
	"context"
	"testing"

	"github.com/google/uuid"

	"github.com/adamsih300u/skein/internal/convert"
)

// The queue skips HDR files unless the profile has Convert HDR, and the
// profile keeps its source type and HDR switch (ADR 0088).
func TestQueueSkipsHDR(t *testing.T) {
	f := seed(t)
	ctx := context.Background()
	if _, err := f.pool.Exec(ctx, `UPDATE items SET streams = CASE WHEN kind = 'movie'
		THEN '[{"type":"video","codec":"mjpeg"},{"type":"video","codec":"hevc","colorTransfer":"smpte2084"}]'::jsonb
		ELSE '[{"type":"video","codec":"h264","colorTransfer":"bt709"}]'::jsonb END`); err != nil {
		t.Fatal(err)
	}
	sdr, err := f.svc.Create(ctx, convert.Profile{Name: "SDR", Mode: convert.CRF, Codec: convert.H265, CRF: 23, Output: convert.KeepBoth})
	if err != nil {
		t.Fatal(err)
	}
	if n, skipped, err := f.svc.Queue(ctx, uuid.MustParse(sdr.ID), []uuid.UUID{f.series, f.movie}); err != nil || n != 2 || skipped != 1 {
		t.Fatalf("two episodes queue and the HDR movie is skipped, got %d queued, %d skipped: %v", n, skipped, err)
	}
	hdr, err := f.svc.Create(ctx, convert.Profile{Name: "HDR grain", Mode: convert.CRF, Codec: convert.AV1, CRF: 30,
		Output: convert.KeepBoth, HDR: true, Source: convert.FilmGrain})
	if err != nil {
		t.Fatal(err)
	}
	if hdr.Source != convert.FilmGrain || !hdr.HDR {
		t.Fatalf("stored profile lost its settings: %+v", hdr)
	}
	if n, skipped, err := f.svc.Queue(ctx, uuid.MustParse(hdr.ID), []uuid.UUID{f.movie}); err != nil || n != 1 || skipped != 0 {
		t.Fatalf("the HDR profile queues the HDR movie, got %d queued, %d skipped: %v", n, skipped, err)
	}
	if sdr.Source != convert.Standard {
		t.Fatalf("a profile without a source type reads back %q, want standard", sdr.Source)
	}
}
