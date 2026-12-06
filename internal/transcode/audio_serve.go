package transcode

import (
	"context"
	"log/slog"
	"net/http"
	"strconv"
	"strings"

	"github.com/adamsih300u/skein/internal/playback"
)

// Bounds for converted music streams. Slots limit how many ffmpeg processes
// one pod runs for music at once, so a library page can't start hundreds.
const (
	audioSlots       = 8
	DefaultAudioKbps = 256
	MinAudioKbps     = 64
	MaxAudioKbps     = 512
)

// dsdRate is what DSD audio is resampled to: DSD's own rate is far above
// anything a client plays.
const dsdRate = 96000

// AudioJob is one music conversion.
type AudioJob struct {
	Path     string
	AudioIdx int
	Codec    string // source codec, to tell DSD from the rest
	Target   string // playback.TargetFLAC, TargetAAC or TargetMP3
	StartMs  int64
	Kbps     int // lossy targets only
}

// musicArgs builds the ffmpeg arguments: one audio stream in, one stream out
// on stdout. A start offset is applied before the input, which seeks fast.
func musicArgs(j AudioJob) []string {
	args := []string{"-v", "error", "-nostdin"}
	if j.StartMs > 0 {
		args = append(args, "-ss", strconv.FormatFloat(float64(j.StartMs)/1000, 'f', 3, 64))
	}
	args = append(args, "-i", j.Path, "-map", "0:"+strconv.Itoa(j.AudioIdx), "-vn", "-sn")
	if strings.HasPrefix(j.Codec, "dsd_") {
		args = append(args, "-ar", strconv.Itoa(dsdRate))
	}
	if j.Target == playback.TargetFLAC {
		return append(args, "-c:a", "flac", "-sample_fmt", "s32", "-f", "flac", "pipe:1")
	}
	kbps := min(max(j.Kbps, MinAudioKbps), MaxAudioKbps)
	if j.Kbps == 0 {
		kbps = DefaultAudioKbps
	}
	b := strconv.Itoa(kbps) + "k"
	if j.Target == playback.TargetMP3 {
		return append(args, "-c:a", "libmp3lame", "-b:a", b, "-f", "mp3", "pipe:1")
	}
	return append(args, "-c:a", "aac", "-b:a", b, "-f", "adts", "pipe:1")
}

// AudioServer runs music conversions for the HTTP layer.
type AudioServer struct {
	cmd   Command
	slots chan struct{}
}

// NewAudioServer returns a server that runs conversions with cmd.
func NewAudioServer(cmd Command) *AudioServer {
	return &AudioServer{cmd: cmd, slots: make(chan struct{}, audioSlots)}
}

// countingWriter remembers whether anything was sent, so a failure before
// the first byte can still become an error status.
type countingWriter struct {
	w http.ResponseWriter
	n int64
}

func (c *countingWriter) Write(p []byte) (int, error) {
	n, err := c.w.Write(p)
	c.n += int64(n)
	return n, err
}

// Serve converts the track and streams the result until it ends or the
// client goes away. There is no length or range: a client that wants to jump
// asks again with a new start offset.
func (a *AudioServer) Serve(ctx context.Context, w http.ResponseWriter, head bool, j AudioJob) {
	w.Header().Set("Content-Type", playback.AudioMIME(j.Target))
	w.Header().Set("Cache-Control", "private, no-store")
	if head {
		return
	}
	select {
	case a.slots <- struct{}{}:
		defer func() { <-a.slots }()
	default:
		w.Header().Set("Retry-After", "5")
		http.Error(w, "too many music conversions running", http.StatusServiceUnavailable)
		return
	}
	out := &countingWriter{w: w}
	cmd := a.cmd(ctx, musicArgs(j))
	cmd.Stdout = out
	err := cmd.Run()
	if err != nil && ctx.Err() == nil {
		slog.Warn("music conversion failed", "path", j.Path, "target", j.Target, "err", err)
		if out.n == 0 {
			http.Error(w, "could not convert this track", http.StatusInternalServerError)
		}
	}
}
