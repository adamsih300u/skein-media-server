package convert

import (
	"os"
	"path/filepath"
	"testing"
)

func TestCheckSaving(t *testing.T) {
	cases := []struct {
		name     string
		min      int
		src, got int
		keep     bool
	}{
		{"off keeps a larger file", 0, 100, 150, true},
		{"exact saving passes", 20, 100, 80, true},
		{"just short fails", 20, 100, 81, false},
		{"larger fails", 10, 100, 120, false},
		{"big saving passes", 50, 1000, 300, true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "out.mkv")
			if err := os.WriteFile(path, make([]byte, c.got), 0o644); err != nil {
				t.Fatal(err)
			}
			err := CheckSaving(Profile{MinSavingPercent: c.min}, int64(c.src), path)
			_, statErr := os.Stat(path)
			if c.keep && (err != nil || statErr != nil) {
				t.Fatalf("want kept, got err=%v stat=%v", err, statErr)
			}
			if !c.keep && (err == nil || !os.IsNotExist(statErr)) {
				t.Fatalf("want failed and deleted, got err=%v stat=%v", err, statErr)
			}
		})
	}
}

func TestMinSavingRange(t *testing.T) {
	p := Profile{Name: "x", Mode: CRF, Codec: H265, CRF: 23, Output: KeepBoth, MinSavingPercent: 91}
	if p.Validate() == nil {
		t.Fatal("91 should be refused")
	}
	p.MinSavingPercent = 30
	if err := p.Validate(); err != nil {
		t.Fatal(err)
	}
}
