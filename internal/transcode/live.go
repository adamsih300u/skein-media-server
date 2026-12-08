package transcode

import (
	"fmt"
	"path/filepath"
	"strconv"
)

// Live TV (ADR 0022): a source with no end, kept as a short sliding window.
const (
	LiveSegmentSeconds = 4
	liveWindow         = 15 // segments listed: a minute of pause or rewind
)

// liveProtocols are all FFmpeg may open for a channel. There is no "file":
// a hostile playlist must not be able to read the server.
const liveProtocols = "http,https,tcp,tls,crypto,udp,rtp"

// LiveJob is one running channel.
type LiveJob struct {
	Input      string // the channel's address
	Dir        string
	Encoder    string // H.264 encoder; empty = Software
	VideoCodec string // what the source sends, if known
	MaxBitRate int64  // the viewers' limit in bits per second, 0 for none
}

// Copies reports whether the picture is passed through unconverted.
func (j LiveJob) Copies() bool { return j.VideoCodec == "h264" && j.MaxBitRate == 0 }

// LiveArgs builds the ffmpeg argument list for a channel: H.264 and stereo
// AAC in MPEG-TS segments, which every client plays.
func LiveArgs(j LiveJob) []string {
	args := []string{"-nostdin", "-hide_banner", "-loglevel", "error", "-y",
		"-protocol_whitelist", liveProtocols, "-fflags", "+genpts+discardcorrupt",
		// No -map: a playlist channel may offer several qualities, often the
		// lowest first, and FFmpeg's own choice is the best picture and sound.
		"-i", j.Input, "-sn", "-dn"}
	if j.Copies() {
		args = append(args, "-c:v", "copy")
	} else {
		var budget int64
		if j.MaxBitRate > 0 {
			budget = max(j.MaxBitRate*19/20-stereo*bitratePerCh*1000, videoFloor)
		}
		args = append(args, encoderFlags(j.Encoder)...)
		args = append(args, rateFlags(j.Encoder, budget)...)
		args = append(args, "-pix_fmt", "yuv420p",
			// Broadcast TV is often interlaced; progressive frames pass untouched.
			"-vf", fmt.Sprintf("bwdif=mode=send_frame:deint=interlaced,scale=-2:'min(ih,%d)'", height(budget)),
			"-sc_threshold", "0",
			"-force_key_frames", fmt.Sprintf("expr:gte(t,n_forced*%d)", LiveSegmentSeconds))
	}
	return append(args,
		"-c:a", "aac", "-ac", strconv.Itoa(stereo), "-b:a", strconv.Itoa(stereo*bitratePerCh)+"k", "-af", "aresample=async=1",
		"-f", "hls",
		"-hls_time", strconv.Itoa(LiveSegmentSeconds),
		"-hls_list_size", strconv.Itoa(liveWindow),
		"-hls_delete_threshold", "4",
		"-hls_flags", "delete_segments+temp_file+omit_endlist",
		"-hls_segment_filename", filepath.Join(j.Dir, "seg%d.ts"),
		filepath.Join(j.Dir, Playlist))
}
