package backup

import (
	"archive/tar"
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/klauspost/compress/zstd"
)

type fakeDB struct {
	dumped   string
	restored string
	failWith error
}

func (f *fakeDB) Dump(_ context.Context, file string) error {
	return os.WriteFile(file, []byte(f.dumped), 0o600)
}

func (f *fakeDB) Restore(_ context.Context, file string) error {
	if f.failWith != nil {
		return f.failWith
	}
	b, err := os.ReadFile(file)
	f.restored = string(b)
	return err
}

type fakeKeep struct{ n int }

func (k *fakeKeep) Keep(context.Context) (int, error) { return k.n, nil }
func (k *fakeKeep) SetKeep(_ context.Context, n int) error {
	if n < MinKeep || n > MaxKeep {
		return ErrKeep
	}
	k.n = n
	return nil
}

type rig struct {
	svc      *Service
	db       *fakeDB
	data     string
	clock    time.Time
	migrated int
}

func newRig(t *testing.T, keep int) *rig {
	t.Helper()
	r := &rig{db: &fakeDB{dumped: "rows-v1"}, data: t.TempDir(), clock: time.Date(2026, 12, 1, 3, 0, 0, 0, time.UTC), migrated: 47}
	for name, body := range map[string]string{"key-secret": "s3cret", "server-id": "abc", "language/scratch.wav": "x", "cache/pic.jpg": "y"} {
		p := filepath.Join(r.data, name)
		os.MkdirAll(filepath.Dir(p), 0o755)
		os.WriteFile(p, []byte(body), 0o600)
	}
	r.svc = &Service{
		Store: NewStore(t.TempDir()), DB: r.db, Setting: &fakeKeep{keep}, DataDir: r.data,
		Skip: SkipDirs(r.data, filepath.Join(r.data, "cache")), Version: "test", Newest: 47,
		Migration: func(context.Context) (int, error) { return r.migrated, nil },
		Now:       func() time.Time { r.clock = r.clock.Add(time.Hour); return r.clock },
	}
	return r
}

func TestCreateVerifyAndSkip(t *testing.T) {
	r := newRig(t, 7)
	in, err := r.svc.Create(context.Background(), Manual)
	if err != nil {
		t.Fatal(err)
	}
	if in.Kind != Manual || in.Migration != 47 || !strings.HasSuffix(in.Name, "-manual.tar.zst") {
		t.Fatalf("info = %+v", in)
	}
	for _, want := range []string{dumpEntry, "config/key-secret", "config/server-id"} {
		if in.Files[want] == "" {
			t.Errorf("archive lacks %s", want)
		}
	}
	for _, not := range []string{"config/language/scratch.wav", "config/cache/pic.jpg"} {
		if in.Files[not] != "" {
			t.Errorf("archive holds %s", not)
		}
	}
	path, _ := r.svc.Store.Path(in.Name)
	if err := verifyFile(path); err != nil {
		t.Fatal(err)
	}
}

func TestVerifyRejectsDamage(t *testing.T) {
	r := newRig(t, 7)
	in, _ := r.svc.Create(context.Background(), Manual)
	path, _ := r.svc.Store.Path(in.Name)
	raw, _ := os.ReadFile(path)
	raw[len(raw)/2] ^= 0xff
	if _, err := Verify(bytes.NewReader(raw)); !errors.Is(err, ErrCorrupt) {
		t.Fatalf("damaged archive: err = %v", err)
	}
	if _, err := Verify(strings.NewReader("not an archive")); !errors.Is(err, ErrCorrupt) {
		t.Fatalf("junk: err = %v", err)
	}
}

func TestUploadChecksAndKeepsName(t *testing.T) {
	src := newRig(t, 7)
	in, _ := src.svc.Create(context.Background(), Nightly)
	path, _ := src.svc.Store.Path(in.Name)
	raw, _ := os.ReadFile(path)

	dst := NewStore(t.TempDir())
	got, err := dst.Add("skein-moved.tar.zst", bytes.NewReader(raw))
	if err != nil || got.Kind != Uploaded {
		t.Fatalf("add: %+v, %v", got, err)
	}
	if _, err := dst.Add("skein-moved.tar.zst", bytes.NewReader(raw)); !errors.Is(err, ErrExists) {
		t.Fatalf("second add: %v", err)
	}
	if _, err := dst.Add("skein-bad.tar.zst", strings.NewReader("junk")); !errors.Is(err, ErrCorrupt) {
		t.Fatalf("bad add: %v", err)
	}
	if list, _ := dst.List(); len(list) != 1 {
		t.Fatalf("a failed upload stays: %d archives", len(list))
	}
	if _, err := dst.Add("../escape.tar.zst", bytes.NewReader(raw)); !errors.Is(err, ErrBadName) {
		t.Fatalf("bad name: %v", err)
	}
}

func TestPruneKeepsNewestAndSafetyBackups(t *testing.T) {
	r := newRig(t, 2)
	ctx := context.Background()
	for i := 0; i < 4; i++ {
		r.svc.Create(ctx, Nightly)
	}
	for i := 0; i < 5; i++ {
		r.svc.Create(ctx, BeforeRestore)
	}
	list, _ := r.svc.Store.List()
	var nightly, safety int
	for _, in := range list {
		if in.Kind == Nightly {
			nightly++
		} else {
			safety++
		}
	}
	if nightly != 2 || safety != keepBeforeRestore {
		t.Fatalf("nightly %d, safety %d", nightly, safety)
	}
	if err := r.svc.SetKeep(ctx, 1); err != nil {
		t.Fatal(err)
	}
	if list, _ = r.svc.Store.List(); len(list) != 1+keepBeforeRestore {
		t.Fatalf("after keep=1: %d archives", len(list))
	}
	if err := r.svc.SetKeep(ctx, 0); !errors.Is(err, ErrKeep) {
		t.Fatalf("keep 0: %v", err)
	}
}

func TestStageThenApplyRestoresDatabaseAndConfig(t *testing.T) {
	r := newRig(t, 7)
	ctx := context.Background()
	in, _ := r.svc.Create(ctx, Manual)

	os.WriteFile(filepath.Join(r.data, "key-secret"), []byte("changed"), 0o600)
	os.WriteFile(filepath.Join(r.data, "new-file"), []byte("later"), 0o600)
	r.db.dumped = "rows-v2"

	if err := r.svc.Stage(ctx, in.Name, "admin"); err != nil {
		t.Fatal(err)
	}
	if list, _ := r.svc.Store.List(); len(list) != 2 || list[0].Kind != BeforeRestore {
		t.Fatalf("no safety backup: %+v", list)
	}
	applied, err := Apply(ctx, r.svc.Store, r.db, r.data, r.svc.Skip)
	if err != nil || !applied {
		t.Fatalf("apply: %v, %v", applied, err)
	}
	if r.db.restored != "rows-v1" {
		t.Errorf("database restored from %q", r.db.restored)
	}
	if b, _ := os.ReadFile(filepath.Join(r.data, "key-secret")); string(b) != "s3cret" {
		t.Errorf("key-secret = %q", b)
	}
	if _, err := os.Stat(filepath.Join(r.data, "new-file")); err == nil {
		t.Error("a file made after the backup survived")
	}
	if _, err := os.Stat(filepath.Join(r.data, "language", "scratch.wav")); err != nil {
		t.Error("skipped folder was removed")
	}
	if again, _ := Apply(ctx, r.svc.Store, r.db, r.data, r.svc.Skip); again {
		t.Error("marker survived")
	}
}

func TestFailedRestoreKeepsConfigAndRecordsReason(t *testing.T) {
	r := newRig(t, 7)
	ctx := context.Background()
	in, _ := r.svc.Create(ctx, Manual)
	os.WriteFile(filepath.Join(r.data, "key-secret"), []byte("changed"), 0o600)
	r.svc.Stage(ctx, in.Name, "admin")
	r.db.failWith = errors.New("pg_restore failed: boom")

	applied, err := Apply(ctx, r.svc.Store, r.db, r.data, r.svc.Skip)
	if !applied || err == nil {
		t.Fatalf("apply: %v, %v", applied, err)
	}
	if b, _ := os.ReadFile(filepath.Join(r.data, "key-secret")); string(b) != "changed" {
		t.Errorf("config touched after a database failure: %q", b)
	}
	if got := r.svc.Store.LastFailure(); !strings.Contains(got, "boom") {
		t.Errorf("LastFailure = %q", got)
	}
}

func TestStageRefusesNewerArchive(t *testing.T) {
	r := newRig(t, 7)
	r.migrated = 99
	in, _ := r.svc.Create(context.Background(), Manual)
	if r.svc.Restorable(in) {
		t.Fatal("a newer archive is restorable")
	}
	if err := r.svc.Stage(context.Background(), in.Name, "admin"); !errors.Is(err, ErrTooNew) {
		t.Fatalf("stage: %v", err)
	}
}

func TestExtractRefusesEscapingPaths(t *testing.T) {
	var buf bytes.Buffer
	zw, _ := zstd.NewWriter(&buf)
	tw := tar.NewWriter(zw)
	body := []byte("evil")
	tw.WriteHeader(&tar.Header{Name: "config/../evil", Mode: 0o644, Size: int64(len(body))})
	tw.Write(body)
	tw.Close()
	zw.Close()

	root := t.TempDir()
	cfg := filepath.Join(root, "cfg")
	err := extract(&buf, filepath.Join(root, "dump"), cfg)
	if !errors.Is(err, ErrCorrupt) {
		t.Fatalf("err = %v", err)
	}
	if _, err := os.Stat(filepath.Join(root, "evil")); err == nil {
		t.Fatal("a file escaped the config folder")
	}
}

func TestNextRun(t *testing.T) {
	loc := time.FixedZone("x", -5*3600)
	if got := nextRun(time.Date(2026, 12, 1, 1, 0, 0, 0, loc)); got.Day() != 1 || got.Hour() != 3 {
		t.Errorf("before 3 AM: %v", got)
	}
	if got := nextRun(time.Date(2026, 12, 1, 3, 0, 0, 0, loc)); got.Day() != 2 {
		t.Errorf("at 3 AM: %v", got)
	}
}
