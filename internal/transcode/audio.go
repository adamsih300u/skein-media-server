package transcode

import (
	"strconv"

	"github.com/adamsih300u/skein/internal/playback"
)

// Encoded audio is mono or stereo, at 96 kbit/s per channel (192k stereo).
// Roku plays no sound from 5.1 AAC in HLS; stereo plays everywhere.
const (
	stereo       = 2
	bitratePerCh = 96
)

func audioArgs(j Job) ([]string, error) {
	switch j.Plan.Audio {
	case playback.None:
		return []string{"-an"}, nil
	case playback.Copy:
		return []string{"-map", "0:" + strconv.Itoa(j.Plan.AudioIdx), "-c:a", "copy"}, nil
	case playback.Encode:
		ch := audioChannels(j.Audio.Channels, j.Plan.MaxBitRate)
		args := []string{
			"-map", "0:" + strconv.Itoa(j.Plan.AudioIdx),
			"-c:a", "aac",
			"-ac", strconv.Itoa(ch),
			"-b:a", strconv.Itoa(ch*bitratePerCh) + "k",
		}
		if j.Plan.AudioFilter != "" { // its times are the source's, which -copyts keeps
			args = append(args, "-af", j.Plan.AudioFilter)
		}
		return args, nil
	}
	return nil, unknown("audio", j.Plan.Audio)
}

// outChannels keeps mono and stereo, and mixes anything larger (or unknown)
// down to stereo.
func outChannels(in int) int {
	if in <= 0 || in > stereo {
		return stereo
	}
	return in
}
