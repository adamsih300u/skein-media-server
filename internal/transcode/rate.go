package transcode

import "strconv"

// Keeping a conversion under a bitrate limit (ADR 0013).

const (
	surroundFloor = 4_000_000 // below this limit, audio is stereo
	videoFloor    = 400_000
)

// audioChannels is how many channels encoded audio gets under limit.
func audioChannels(in int, limit int64) int {
	if limit > 0 && limit < surroundFloor {
		return min(outChannels(in), stereo)
	}
	return outChannels(in)
}

// videoBudget is the bits per second left for video: the limit less the
// audio and a twentieth for the container. 0 for no limit.
func videoBudget(j Job) int64 {
	limit := j.Plan.MaxBitRate
	if limit <= 0 {
		return 0
	}
	audio := int64(audioChannels(j.Audio.Channels, limit)*bitratePerCh) * 1000
	return max(limit*19/20-audio, videoFloor)
}

// rateFlags go after the encoder's own. With no budget the encoder runs in
// its quality mode; with one it stays under the budget and no more.
func rateFlags(encoder string, budget int64) []string {
	name, p := resolve(encoder)
	if budget <= 0 {
		return p.quality
	}
	kbps := func(n int64) string { return strconv.FormatInt(n/1000, 10) + "k" }
	flags := []string{"-maxrate", kbps(budget), "-bufsize", kbps(2 * budget)}
	if name != Software { // bitrate-driven hardware encoders
		flags = append(flags, "-b:v", kbps(budget*4/5))
	}
	return flags
}

// height is the tallest picture worth encoding within budget.
func height(budget int64) int {
	switch {
	case budget <= 0 || budget >= 3_500_000:
		return MaxHeight
	case budget >= 1_400_000:
		return 720
	}
	return 480
}
