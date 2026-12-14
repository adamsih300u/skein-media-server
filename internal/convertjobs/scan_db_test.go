package convertjobs_test

import (
	"context"
	"testing"
)

func TestKeepBothFilesCoalesceIntoOneScan(t *testing.T) {
	f := seed(t)
	ctx := context.Background()
	for i := 0; i < 3; i++ {
		if err := f.svc.RequestScan(ctx, f.movie); err != nil {
			t.Fatal(err)
		}
	}
	var n int
	err := f.pool.QueryRow(ctx, `SELECT count(*) FROM scan_jobs WHERE state = 'queued'`).Scan(&n)
	if err != nil || n != 1 {
		t.Fatalf("three finished files queue one scan, got %d (%v)", n, err)
	}
}
