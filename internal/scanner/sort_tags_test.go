package scanner

import (
	"context"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/adamsih300u/skein/internal/media"
	"github.com/adamsih300u/skein/internal/probe"
	"github.com/adamsih300u/skein/internal/tagwrite"
)

// TestSortTagsRoundTrip checks the scanner reads the sort tags Skein writes,
// which ffprobe names differently per format. It needs ffmpeg.
func TestSortTagsRoundTrip(t *testing.T) {
	ffmpeg, err := exec.LookPath("ffmpeg")
	if err != nil {
		t.Skip("ffmpeg not installed")
	}
	ctx := context.Background()
	for _, ext := range []string{".flac", ".mp3", ".m4a", ".ogg", ".opus"} {
		t.Run(ext, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "song"+ext)
			if out, err := exec.Command(ffmpeg, "-v", "error", "-f", "lavfi", "-i", "sine=d=1", "-strict", "-2", path).CombinedOutput(); err != nil {
				t.Skipf("cannot make %s: %s", ext, out)
			}
			title, album := "Title Key", "Album Key"
			if _, err := tagwrite.File(ctx, ffmpeg, path, media.MusicEdit{TitleSort: &title, AlbumSort: &album}.Tags()); err != nil {
				t.Fatal(err)
			}
			pr, err := probe.Run(ctx, "ffprobe", path)
			r := fromProbe(pr)
			if err != nil {
				t.Fatal(err)
			}
			if got := media.ParseMusicTags(r.tags); got.TitleSort != title || got.AlbumSort != album {
				t.Errorf("sort = %q %q from %v", got.TitleSort, got.AlbumSort, r.tags)
			}
		})
	}
}
