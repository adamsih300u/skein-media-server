package scanstore_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/google/uuid"

	"github.com/adamsih300u/skein/internal/api/native"
	"github.com/adamsih300u/skein/internal/auth"
	"github.com/adamsih300u/skein/internal/db"
	"github.com/adamsih300u/skein/internal/db/dbq"
	"github.com/adamsih300u/skein/internal/db/dbtest"
	"github.com/adamsih300u/skein/internal/media"
	"github.com/adamsih300u/skein/internal/scanner"
	"github.com/adamsih300u/skein/internal/scanstore"
	"github.com/adamsih300u/skein/internal/services"
)

// TestRemoteScanMatchesLocal scans a folder through the API with a worker key
// and holds no database connection. It checks the same items land as in a
// local scan, and that any other key scope is refused.
func TestRemoteScanMatchesLocal(t *testing.T) {
	pool := dbtest.Fresh(t, 4)
	ctx := db.WithScope(context.Background(), db.Scope{UserID: uuid.New(), AllLibraries: true})
	asm := auth.NewService(pool, t.TempDir())
	var admin auth.Principal
	if err := pool.QueryRow(ctx, `INSERT INTO users (id, name, password_hash, is_admin) VALUES (gen_random_uuid(), 'admin', 'x', true) RETURNING id`).Scan(&admin.UserID); err != nil {
		t.Fatal(err)
	}
	admin.IsAdmin = true
	workerKey, _, err := asm.CreateKey(ctx, admin, "scanner box", auth.WorkerKey)
	if err != nil {
		t.Fatal(err)
	}
	serverKey, _, err := asm.CreateKey(ctx, admin, "jellyfin tool", auth.ServerKey)
	if err != nil {
		t.Fatal(err)
	}

	mux := http.NewServeMux()
	native.Register(mux, services.Services{Auth: asm, ScanStore: scanstore.NewLocal(pool, t.TempDir())})
	api := httptest.NewServer(mux)
	defer api.Close()

	root := t.TempDir()
	for _, rel := range []string{"Shorts/Elf [HD] 2004-12-25.mp4", "Specials/rudolph.mp4"} {
		p := filepath.Join(root, rel)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	q := dbq.New(pool)
	id := uuid.New()
	if _, err := q.CreateLibrary(ctx, dbq.CreateLibraryParams{ID: id, Name: "Christmas", Kind: media.Videos, Paths: []string{root}}); err != nil {
		t.Fatal(err)
	}
	row, err := q.GetLibrary(ctx, id)
	if err != nil {
		t.Fatal(err)
	}

	if _, err := scanstore.NewRemote(api.URL, serverKey).Claim(ctx); err == nil {
		t.Error("a server key reached the scanner operations")
	}
	if _, err := scanstore.NewRemote(api.URL, "nope").Claim(ctx); err == nil {
		t.Error("an unknown key reached the scanner operations")
	}

	remote := scanstore.NewRemote(api.URL, workerKey)
	lib, err := remote.Library(ctx, id)
	if err != nil {
		t.Fatal(err)
	}
	sc := scanner.New(remote, scanner.Options{FFprobe: "/nonexistent-ffprobe", Workers: 2})
	if err := sc.Scan(ctx, lib, &scanner.Progress{}); err != nil {
		t.Fatal(err)
	}
	var got []string
	if err := pool.QueryRow(ctx, `SELECT array_agg(name ORDER BY name COLLATE "C") FROM items`).Scan(&got); err != nil {
		t.Fatal(err)
	}
	want := []string{"Elf [HD] 2004-12-25", "rudolph"}
	if !slices.Equal(got, want) {
		t.Fatalf("items after a remote scan = %v, want %v (library %v)", got, want, row.Name)
	}
	// A second scan finds nothing to change.
	if err := sc.Scan(ctx, lib, &scanner.Progress{}); err != nil {
		t.Fatal(err)
	}
	var n int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM items`).Scan(&n); err != nil || n != len(want) {
		t.Errorf("items after a rescan = %d, %v", n, err)
	}
}
