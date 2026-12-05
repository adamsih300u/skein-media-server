// Package transcode turns a playback.Plan into an ffmpeg HLS job. It makes no
// decisions: each stream is copied or encoded exactly as the Plan says.
package transcode

import (
	"errors"
	"fmt"
	"path/filepath"
	"strconv"

	"github.com/adamsih300u/skein/internal/media"
	"github.com/adamsih300u/skein/internal/playback"
)

// SegmentSeconds is the target HLS segment length. Copied video can only be
// cut on source keyframes, so it is a minimum there.
const SegmentSeconds = 6

// Playlist and InitFile are the names ffmpeg writes inside a job's Dir.
const (
	Playlist = "index.m3u8"
	InitFile = "init.mp4"
)

// ErrDirect means the plan needs no ffmpeg: the file is served as it is.
var ErrDirect = errors.New("transcode: plan is direct play")

// Job is one ffmpeg run: the source file, the plan for it, the probed streams
// the plan refers to, and where the output goes.
type Job struct {
	Input    string  // absolute path of the source file
	Dir      string  // scratch directory for playlist and segments
	StartSec float64 // where in the file to begin
	Encoder  string  // H.264 encoder when the plan encodes video; empty = Software
	Plan     playback.Plan
	Video    media.Stream // zero value when the file has no video
	Audio    media.Stream // zero value when the plan has no audio
}

// Args builds the ffmpeg argument list (without the binary name).
func Args(j Job) ([]string, error) {
	if j.Plan.Mode == playback.Direct {
		return nil, ErrDirect
	}
	args := []string{"-nostdin", "-hide_banner", "-loglevel", "error", "-y"}
	if j.StartSec > 0 {
		args = append(args, "-ss", strconv.FormatFloat(j.StartSec, 'f', 3, 64))
	}
	args = append(args, "-i", j.Input)

	v, err := videoArgs(j)
	if err != nil {
		return nil, err
	}
	a, err := audioArgs(j)
	if err != nil {
		return nil, err
	}
	args = append(args, v...)
	args = append(args, a...)
	return append(args, hlsArgs(j.Dir)...), nil
}

// hlsArgs is the muxer half: fMP4 segments (needed for HEVC copy) in a
// growing event playlist.
func hlsArgs(dir string) []string {
	return []string{
		"-f", "hls",
		"-hls_time", strconv.Itoa(SegmentSeconds),
		"-hls_playlist_type", "event",
		"-hls_list_size", "0",
		"-hls_segment_type", "fmp4",
		"-hls_fmp4_init_filename", InitFile,
		"-hls_flags", "independent_segments+temp_file",
		"-hls_segment_filename", filepath.Join(dir, "seg%05d.m4s"),
		filepath.Join(dir, Playlist),
	}
}

func unknown(kind string, a playback.Action) error {
	return fmt.Errorf("transcode: no %s arguments for action %q", kind, a)
}
