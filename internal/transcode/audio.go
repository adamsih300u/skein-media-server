package transcode

import (
	"strconv"

	"github.com/adamsih300u/skein/internal/playback"
)

// Encoded audio is stereo or 5.1, at 64 kbit/s per channel.
const (
	maxChannels  = 6
	stereo       = 2
	bitratePerCh = 64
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

// outChannels keeps mono and stereo, and maps anything larger (or unknown
// as stereo) to 5.1.
func outChannels(in int) int {
	switch {
	case in <= 0:
		return stereo
	case in <= stereo:
		return in
	default:
		return maxChannels
	}
}
