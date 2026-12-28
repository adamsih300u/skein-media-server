package markers

import (
	"bytes"
	"context"
	"fmt"
	"os/exec"
	"strconv"
)

// Trickplay layout (ADR 0059): one frame every 10 seconds, 320 px wide, in
// sheets of 10 by 10 frames. Every client reads the same layout.
const (
	TrickplayIntervalMs = 10_000
	TrickplayWidth      = 320
	TrickplayGrid       = 10
)

// TrickplayFrames is how many frames a title of durationMs has.
func TrickplayFrames(durationMs int64) int {
	if durationMs <= 0 {
		return 0
	}
	return int(durationMs/TrickplayIntervalMs) + 1
}

// trickplay cuts one frame per interval from the key frames and packs them
// into JPEG sheets. It returns the sheets in order.
func (l Local) trickplay(ctx context.Context, path string, decode []string) ([][]byte, error) {
	filter := fmt.Sprintf("fps=1/%d,scale=%d:-2,tile=%dx%d",
		TrickplayIntervalMs/1000, TrickplayWidth, TrickplayGrid, TrickplayGrid)
	args := append([]string{"-hide_banner", "-v", "error", "-nostdin"}, decode...)
	args = append(args, "-skip_frame", "nokey", "-i", path, "-map", "0:v:0", "-an", "-sn", "-dn",
		"-vf", filter, "-q:v", "6", "-f", "image2pipe", "-c:v", "mjpeg", "-")
	cmd := exec.CommandContext(ctx, l.FFmpeg, args...)
	var out, errb bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errb
	if err := cmd.Run(); err != nil {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		return nil, fmt.Errorf("trickplay %s: %s", path, firstLine(errb.String()))
	}
	sheets := SplitJPEGs(out.Bytes())
	if len(sheets) == 0 {
		return nil, fmt.Errorf("trickplay %s: the file has no video frames", path)
	}
	return sheets, nil
}

// SplitJPEGs cuts a stream of JPEG files at each end marker. FFmpeg's JPEG
// data never holds FF D9 except at the end of a picture.
func SplitJPEGs(b []byte) [][]byte {
	var out [][]byte
	for len(b) > 0 {
		i := bytes.Index(b, []byte{0xFF, 0xD9})
		if i < 0 {
			break
		}
		out = append(out, b[:i+2:i+2])
		b = b[i+2:]
	}
	return out
}

// SheetName is the file name of sheet n.
func SheetName(n int) string { return strconv.Itoa(n) + ".jpg" }
