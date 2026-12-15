package convert

import (
	"fmt"
	"os"
)

// savedPercent is how much smaller got is than src, in whole percent. A
// larger result gives a negative number.
func savedPercent(src, got int64) int {
	if src <= 0 {
		return 0
	}
	return int((src - got) * 100 / src)
}

// meetsSaving reports whether a result of got bytes is at least the
// profile's minimum saving smaller than src bytes.
func meetsSaving(p Profile, src, got int64) bool {
	return p.MinSavingPercent == 0 || (src-got)*100 >= src*int64(p.MinSavingPercent)
}

// CheckSaving applies the profile's minimum saving (ADR 0085) to the result
// at path. When the result is too large it deletes the file and returns the
// reason, so the original stays the only copy.
func CheckSaving(p Profile, srcSize int64, path string) error {
	if p.MinSavingPercent == 0 {
		return nil
	}
	fi, err := os.Stat(path)
	if err != nil {
		return err
	}
	if meetsSaving(p, srcSize, fi.Size()) {
		return nil
	}
	if err := os.Remove(path); err != nil {
		return fmt.Errorf("the result is too large and could not be deleted: %w", err)
	}
	return fmt.Errorf("the result saves %d%% (%d bytes became %d bytes), below the %d%% minimum. The result is deleted and the original stays. Lower the minimum saving or pick another method",
		savedPercent(srcSize, fi.Size()), srcSize, fi.Size(), p.MinSavingPercent)
}
