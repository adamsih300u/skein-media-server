package convert

import (
	"errors"
	"os"
)

// errReplaced means the source changed while it was being converted.
var errReplaced = errors.New("the file was replaced during conversion: the result is deleted and the new file is unchanged; retry to convert the new file")

// unchanged checks that src is still the file the encode read. Sonarr or
// Radarr may swap it during a long encode, and placing the result then would
// put the old episode back beside the new one.
func unchanged(src string, was os.FileInfo) error {
	now, err := os.Stat(src)
	if err != nil {
		return errReplaced
	}
	if !os.SameFile(now, was) || now.Size() != was.Size() || !now.ModTime().Equal(was.ModTime()) {
		return errReplaced
	}
	return nil
}
