package backup

import (
	"context"
	"testing"
)

func TestRunningShowsDuringCreate(t *testing.T) {
	r := newRig(t, 7)
	var during bool
	r.svc.Migration = func(context.Context) (int, error) {
		during = r.svc.Running()
		return r.migrated, nil
	}
	if r.svc.Running() {
		t.Fatal("running before Create")
	}
	if _, err := r.svc.Create(context.Background(), Manual); err != nil {
		t.Fatal(err)
	}
	if !during {
		t.Error("not running during Create")
	}
	if r.svc.Running() {
		t.Error("still running after Create")
	}
}
