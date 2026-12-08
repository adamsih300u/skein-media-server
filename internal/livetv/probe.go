package livetv

import (
	"context"
	"os/exec"
	"strconv"
	"strings"
	"time"

	"github.com/adamsih300u/skein/internal/db/dbq"
)

// LearnCodec asks ffprobe what a playlist channel sends, once, so H.264 can
// be passed through. It must run before the stream, which needs the tuner.
// Unknown is fine: the channel is converted.
func (s *Service) LearnCodec(ctx context.Context, ffprobe string, c dbq.GetLiveChannelRow) string {
	if c.VideoCodec != "" {
		return c.VideoCodec
	}
	ctx, cancel := context.WithTimeout(ctx, 8*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, ffprobe, "-v", "error", "-protocol_whitelist", "http,https,tcp,tls,crypto,udp,rtp",
		"-select_streams", "v", "-show_entries", "stream=codec_name,width,height", "-of", "csv=p=0", c.StreamUrl).Output()
	codec := bestCodec(string(out))
	if err != nil || codec == "" {
		return ""
	}
	_ = s.q.SetLiveChannelCodec(ctx, dbq.SetLiveChannelCodecParams{ID: c.ID, VideoCodec: codec})
	return codec
}

// bestCodec is the codec of the largest picture in ffprobe's
// "codec,width,height" lines: the one FFmpeg will pick to play.
func bestCodec(out string) (codec string) {
	best := -1
	for _, line := range strings.Split(out, "\n") {
		f := strings.Split(strings.TrimSpace(line), ",")
		if len(f) < 3 || f[0] == "" {
			continue
		}
		w, _ := strconv.Atoi(f[1])
		h, _ := strconv.Atoi(f[2])
		if w*h > best {
			best, codec = w*h, f[0]
		}
	}
	return codec
}
