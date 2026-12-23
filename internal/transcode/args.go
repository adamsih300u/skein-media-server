// Package transcode turns a playback.Plan into an ffmpeg HLS job. It makes no
// decisions: each stream is copied or encoded exactly as the Plan says.
package transcode

import (
	"errors"
	"fmt"
	"path/filepath"
	"strconv"

	"github.com/adamsih300u/skein/internal/hwenc"
	"github.com/adamsih300u/skein/internal/media"
	"github.com/adamsih300u/skein/internal/playback"
)

// SegmentSeconds is the target HLS segment length. Copied video can only be
// cut on source keyframes, so a segment runs longer where they are far apart.
const SegmentSeconds = 6

// Playlist and InitFile are the names a session serves besides segments.
const (
	Playlist = "index.m3u8"
	InitFile = "init.mp4"
)

// copySeekPad is added when seeking copied video: ffmpeg seeks slightly
// short of the target, which would land on the keyframe before.
const copySeekPad = 0.2

// ErrDirect means the plan needs no ffmpeg: the file is served as it is.
var ErrDirect = errors.New("transcode: plan is direct play")

// Job is one ffmpeg run: the source file, the plan for it, the probed streams
// the plan refers to, and where the output goes.
type Job struct {
	Input    string  // absolute path of the source file
	Dir      string  // scratch directory for this run's pieces
	StartSec float64 // where in the file to begin
	Encoder  string  // H.264 encoder when the plan encodes video; empty = Software
	// DecodeVAAPI decodes the source video on the GPU. Frames return to system
	// memory, so the filter chain is the same as for software decode.
	DecodeVAAPI bool
	Plan        playback.Plan
	Video       media.Stream // zero value when the file has no video
	Audio       media.Stream // zero value when the plan has no audio
}

// Args builds the ffmpeg argument list (without the binary name). Output
// timestamps stay on the source's clock, so runs started at different places
// produce pieces that fit one timeline.
func Args(j Job) ([]string, error) {
	if j.Plan.Mode == playback.Direct {
		return nil, ErrDirect
	}
	args := []string{"-nostdin", "-hide_banner", "-loglevel", "error", "-y"}
	if j.StartSec > 0 {
		at := j.StartSec
		if j.Plan.Video == playback.Copy {
			at += copySeekPad
			args = append(args, "-noaccurate_seek")
		}
		args = append(args, "-ss", strconv.FormatFloat(at, 'f', 3, 64))
	}
	if j.Plan.Video == playback.Encode && isVAAPI(j.Encoder) {
		args = append(args, "-vaapi_device", hwenc.VAAPIDevice)
	}
	if j.DecodeVAAPI && j.Plan.Video == playback.Encode {
		args = append(args, "-hwaccel", "vaapi", "-hwaccel_device", hwenc.VAAPIDevice)
	}
	args = append(args, "-copyts", "-start_at_zero", "-i", j.Input)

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
	args = append(args, "-avoid_negative_ts", "disabled")
	return append(args, hlsArgs(j)...), nil
}

// hlsArgs is the muxer half: one piece per keyframe, fMP4 or MPEG-TS as the
// plan says. The session joins pieces into the planned segments.
func hlsArgs(j Job) []string {
	each := "0.001"
	if j.Plan.Video == playback.None { // every audio packet is a keyframe
		each = "1"
	}
	args := []string{
		"-f", "hls",
		"-hls_time", each,
		"-hls_playlist_type", "event",
		"-hls_list_size", "0",
	}
	if isTS(j.Plan) {
		// -muxdelay pins the timestamp shift that mpegtsOffset undoes.
		args = append([]string{"-muxdelay", strconv.FormatFloat(mpegtsDelay, 'f', 1, 64)}, args...)
		args = append(args, "-hls_segment_type", "mpegts")
	} else {
		args = append(args,
			"-hls_segment_type", "fmp4",
			"-hls_fmp4_init_filename", InitFile,
			"-hls_segment_options", "movflags=+frag_discont")
	}
	return append(args,
		"-hls_flags", "independent_segments+temp_file",
		"-hls_segment_filename", filepath.Join(j.Dir, "p%06d."+segmentExt(j.Plan)),
		filepath.Join(j.Dir, Playlist),
	)
}

func unknown(kind string, a playback.Action) error {
	return fmt.Errorf("transcode: no %s arguments for action %q", kind, a)
}
