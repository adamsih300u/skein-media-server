package tagwrite

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"testing"

	"go.senan.xyz/taglib"
)

// TestFileKeepsAudioAndOtherTags writes tags into real files and checks the
// audio, the untouched tags and the file mode survive. It needs ffmpeg.
func TestFileKeepsAudioAndOtherTags(t *testing.T) {
	ffmpeg, err := exec.LookPath("ffmpeg")
	if err != nil {
		t.Skip("ffmpeg not installed")
	}
	ctx := context.Background()
	for _, ext := range []string{".flac", ".mp3", ".m4a", ".ogg", ".opus"} {
		t.Run(ext, func(t *testing.T) {
			dir := t.TempDir()
			path := filepath.Join(dir, "song"+ext)
			if out, err := exec.Command(ffmpeg, "-v", "error", "-f", "lavfi", "-i", "sine=d=1", "-strict", "-2",
				"-metadata", "title=Old", "-metadata", "composer=Keep Me", path).CombinedOutput(); err != nil {
				t.Skipf("cannot make %s: %s", ext, out)
			}
			if err := os.Chmod(path, 0o640); err != nil {
				t.Fatal(err)
			}
			want, err := audioHash(ctx, ffmpeg, path)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := File(ctx, ffmpeg, path, map[string][]string{"TITLE": {"New"}, "GENRE": {"Rock", "Jazz"}}); err != nil {
				t.Fatal(err)
			}
			tags, err := taglib.ReadTags(path)
			if err != nil {
				t.Fatal(err)
			}
			got, _ := audioHash(ctx, ffmpeg, path)
			st, _ := os.Stat(path)
			if got != want || st.Mode().Perm() != 0o640 {
				t.Errorf("audio or mode changed: %v", st.Mode())
			}
			if !slices.Equal(tags["TITLE"], []string{"New"}) || !slices.Equal(tags["COMPOSER"], []string{"Keep Me"}) || len(tags["GENRE"]) != 2 {
				t.Errorf("tags = %v", tags)
			}
			if left, _ := os.ReadDir(dir); len(left) != 1 {
				t.Errorf("working files left behind: %v", left)
			}
		})
	}
}
