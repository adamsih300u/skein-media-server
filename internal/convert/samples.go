package convert

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strconv"

	"github.com/adamsih300u/skein/internal/media"
)

// sampleSet is the samples cut from one source into a folder beside it. The
// VMAF search and the CRF estimate both use it (ADR 0089).
type sampleSet struct {
	dir  string
	refs []string
	base sampleSizes
	// streams is each sample's one video stream, at index 0.
	streams media.Streams
}

// cutSamples copies the stretches Samples picks out of the source without
// re-encoding them. Call remove when done, also after an error.
func (l Local) cutSamples(ctx context.Context, path string, v media.Stream, srcMs int64) (sampleSet, error) {
	set := sampleSet{dir: filepath.Join(filepath.Dir(path), ".skein-convert-"+filepath.Base(path)+".samples")}
	if err := os.MkdirAll(set.dir, 0o755); err != nil {
		return set, fmt.Errorf("make the sample folder: %w", err)
	}
	for i, s := range Samples(srcMs) {
		ref := filepath.Join(set.dir, "ref"+strconv.Itoa(i)+".mkv")
		if err := encode(ctx, l.FFmpeg, SampleArgs(path, ref, s, v), 0, nil); err != nil {
			return set, fmt.Errorf("cut a sample: %w", err)
		}
		set.refs = append(set.refs, ref)
		set.base.RefBytes += fileSize(ref)
		set.base.RefMs += s.LenMs
	}
	one := v
	one.Index = 0
	set.streams = media.Streams{one}
	return set, nil
}

// remove deletes the sample folder and everything in it.
func (s sampleSet) remove() {
	if s.dir != "" {
		os.RemoveAll(s.dir)
	}
}

// encoded is where sample i's encode goes.
func (s sampleSet) encoded(i int) string {
	return filepath.Join(s.dir, "enc"+strconv.Itoa(i)+".mkv")
}
