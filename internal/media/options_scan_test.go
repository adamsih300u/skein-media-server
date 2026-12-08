package media

import "testing"

func TestScanInterval(t *testing.T) {
	var o LibraryOptions
	if err := o.UnmarshalJSON([]byte(`{}`)); err != nil || o.ScanIntervalMinutes != DefaultScanMinutes {
		t.Fatalf("unset: %d %v", o.ScanIntervalMinutes, err)
	}
	for n, ok := range map[int]bool{0: true, 15: true, 10080: true, 5: false, -1: false, 10081: false} {
		o.ScanIntervalMinutes = n
		if got := o.Validate() == nil; got != ok {
			t.Errorf("%d minutes: accepted=%v", n, got)
		}
	}
}
