package hear

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"
)

// Local hears files with the speech service on this machine. The extracted
// audio waits in Scratch while the service hears it.
type Local struct {
	FFmpeg  string
	Scratch string  // a folder with room for the audio of a film: about 230 MB per two hours
	Speech  *Speech // nil: no service here
	Node    string  // this machine's name, shown to the admin
}

// Ready implements Engine.
func (l Local) Ready(ctx context.Context) bool { return l.Speech.Ready(ctx) }

// Present implements Presence. One local service is either there or not.
func (l Local) Present(ctx context.Context) bool { return l.Ready(ctx) }

// Hear implements Engine.
func (l Local) Hear(ctx context.Context, req Request, sink Sink) error {
	if err := os.MkdirAll(l.Scratch, 0o700); err != nil {
		return err
	}
	f, err := os.CreateTemp(l.Scratch, "hear-*.pcm")
	if err != nil {
		return err
	}
	pcm := f.Name()
	f.Close()
	defer os.Remove(pcm)
	if err := extract(ctx, l.FFmpeg, req, pcm); err != nil {
		return err
	}
	if sink.Start != nil {
		sink.Start(l.Node)
	}
	return l.Speech.Transcribe(ctx, pcm, req.FromMs, sink.Word)
}

// extract writes the speech to out as 16 kHz mono samples on the file's own
// clock. In surround sound the dialogue is on the centre channel, so only that
// is heard, away from the music and effects.
func extract(ctx context.Context, ffmpeg string, req Request, out string) error {
	filter := "aresample=16000:async=1:first_pts=0"
	if req.Surround {
		filter = "pan=mono|c0=FC," + filter
	}
	_, err := RunFFmpeg(ctx, ffmpeg, "-y", "-i", req.Path, "-map", "0:"+strconv.Itoa(req.AudioIndex),
		"-af", filter, "-ac", "1", "-f", "s16le", out)
	if err != nil {
		return fmt.Errorf("could not read the audio: %w", err)
	}
	return nil
}

// RunFFmpeg runs ffmpeg quietly and returns what it writes to standard output.
// A failure carries ffmpeg's own message.
func RunFFmpeg(ctx context.Context, ffmpeg string, args ...string) ([]byte, error) {
	cmd := exec.CommandContext(ctx, ffmpeg, append([]string{"-nostdin", "-hide_banner", "-loglevel", "error"}, args...)...)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("%w: %s", err, strings.TrimSpace(stderr.String()))
	}
	return out, nil
}
