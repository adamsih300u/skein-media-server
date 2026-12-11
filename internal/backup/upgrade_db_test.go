package backup_test

import (
	"context"
	"strings"
	"testing"

	"github.com/adamsih300u/skein/internal/backup"
	"github.com/adamsih300u/skein/internal/db/dbtest"
)

func TestTrackShowsNoticeOnlyAfterARise(t *testing.T) {
	ctx := context.Background()
	p := backup.NewProbe(dbtest.Fresh(t, 2))
	for _, major := range []int{16, 16} {
		if n, err := p.Track(ctx, major); err != nil || n != "" {
			t.Fatalf("start at %d: %q, %v", major, n, err)
		}
	}
	n, err := p.Track(ctx, 18)
	if err != nil || !strings.Contains(n, "from version 16 to version 18") {
		t.Fatalf("rise: %q, %v", n, err)
	}
	if again, _ := p.Track(ctx, 18); again != n {
		t.Fatalf("notice changed on the next start: %q", again)
	}
}
