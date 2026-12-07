package keyframes

import (
	"context"
	"math"
	"os/exec"
	"path/filepath"
	"testing"
)

// The container index must agree with a full packet scan.
func TestIndexMatchesPackets(t *testing.T) {
	if _, err := exec.LookPath("ffmpeg"); err != nil {
		t.Skip("ffmpeg not installed")
	}
	for _, name := range []string{"a.mkv", "a.mp4"} {
		t.Run(name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), name)
			out, err := exec.Command("ffmpeg", "-loglevel", "error", "-f", "lavfi", "-i", "testsrc=size=160x120:rate=24:duration=40",
				"-c:v", "libx264", "-preset", "ultrafast", "-bf", "3", "-g", "70", path).CombinedOutput()
			if err != nil {
				t.Fatalf("sample: %v: %s", err, out)
			}
			index, err := fromIndex(path)
			if err != nil {
				t.Fatalf("index: %v", err)
			}
			packets, err := fromPackets(context.Background(), path, "ffprobe")
			if err != nil {
				t.Fatal(err)
			}
			if len(index) != len(packets) {
				t.Fatalf("index %v, packets %v", index, packets)
			}
			for i := range index {
				if math.Abs(index[i]-packets[i]) > 0.1 {
					t.Errorf("keyframe %d: index %v, packet %v", i, index[i], packets[i])
				}
			}
		})
	}
}
