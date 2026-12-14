package convertjobs_test

import (
	"context"
	"testing"

	"github.com/google/uuid"

	"github.com/adamsih300u/skein/internal/convert"
)

// A profile with source codecs queues only matching files, counts the rest
// and applies the same rule to auto-queue (ADR 0081).
func TestSourceCodecs(t *testing.T) {
	f := seed(t)
	ctx := context.Background()
	// The movie is AV1 with a cover picture first; the episodes are H.264.
	set := func(where, streams string) {
		t.Helper()
		if _, err := f.pool.Exec(ctx, `UPDATE items SET streams = $1::jsonb WHERE `+where, streams); err != nil {
			t.Fatal(err)
		}
	}
	set(`kind = 'movie'`, `[{"type":"video","codec":"mjpeg"},{"type":"video","codec":"av1"}]`)
	set(`kind = 'episode'`, `[{"type":"video","codec":"h264"}]`)
	p, err := f.svc.Create(ctx, convert.Profile{Name: "From H.264", Mode: convert.CRF, Codec: convert.H265, CRF: 23,
		Output: convert.KeepBoth, SourceCodecs: []string{"h264"}})
	if err != nil {
		t.Fatal(err)
	}
	pid := uuid.MustParse(p.ID)
	if n, skipped, err := f.svc.Queue(ctx, pid, []uuid.UUID{f.series, f.movie}); err != nil || n != 2 || skipped != 1 {
		t.Fatalf("two episodes queue and the AV1 movie is skipped, got %d queued, %d skipped: %v", n, skipped, err)
	}
	if _, err := f.svc.Create(ctx, convert.Profile{Name: "Bad", Mode: convert.Copy, Output: convert.Replace, SourceCodecs: []string{"divx3"}}); err == nil {
		t.Fatal("an unknown source codec is invalid")
	}

	if err := f.svc.SetAuto(ctx, f.series, pid); err != nil {
		t.Fatal(err)
	}
	var season uuid.UUID
	if err := f.pool.QueryRow(ctx, `SELECT parent_id FROM items WHERE series_id = $1 AND kind = 'episode' LIMIT 1`, f.series).Scan(&season); err != nil {
		t.Fatal(err)
	}
	add := func(key, streams string) {
		t.Helper()
		if _, err := f.pool.Exec(ctx, `INSERT INTO items (id, library_id, parent_id, series_id, kind, key, path, name, sort_name, index_number, size_bytes, streams, date_added)
			SELECT $1, library_id, $2, $3, 'episode', $4, $4, 'N', 'n', 9, 1000, $5::jsonb, now() + interval '1 hour' FROM items WHERE id = $3`,
			uuid.New(), season, f.series, key, streams); err != nil {
			t.Fatal(err)
		}
	}
	add("/new-av1.mkv", `[{"type":"video","codec":"av1"}]`)
	add("/new-h264.mkv", `[{"type":"video","codec":"h264"}]`)
	if n, err := f.svc.QueueAuto(ctx); err != nil || n != 1 {
		t.Fatalf("auto-queue takes only the H.264 episode, got %d: %v", n, err)
	}
}

func TestDefaultSources(t *testing.T) {
	cases := map[convert.Codec][]string{
		convert.H265: {"h264", "mpeg4", "vc1", "mpeg2video"},
		convert.H264: {"mpeg4", "vc1", "mpeg2video"},
		convert.AV1:  {"hevc", "vp9", "h264", "mpeg4", "vc1", "mpeg2video"},
	}
	for target, want := range cases {
		got := convert.DefaultSources(target)
		if len(got) != len(want) {
			t.Fatalf("%s: got %v want %v", target, got, want)
		}
		for i := range want {
			if got[i] != want[i] {
				t.Fatalf("%s: got %v want %v", target, got, want)
			}
		}
	}
}
