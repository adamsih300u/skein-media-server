package playback

import (
	"fmt"
	"slices"
)

// Codecs HLS can carry when copied, in either segment container, so one list
// covers every client. AC-3 is absent: a Roku reports it as decodable, then
// plays an fMP4 HLS copy without sound. Whether it plays in MPEG-TS is not
// tested yet.
var (
	hlsVideo = []string{"h264", "hevc"}
	hlsAudio = []string{"aac", "mp3"}
)

// hlsFit downgrades copied streams HLS can't carry to encode, with a reason.
// It runs only when the file is repackaged, since direct play never uses HLS.
func hlsFit(p *Plan, video, audio string) {
	if p.Video == Copy && !slices.Contains(hlsVideo, video) {
		p.Video = Encode
		p.Reasons = append(p.Reasons, Reason{"video", fmt.Sprintf("%s in HLS", video)})
	}
	if p.Audio == Copy && !slices.Contains(hlsAudio, audio) {
		p.Audio = Encode
		p.Reasons = append(p.Reasons, Reason{"audio", fmt.Sprintf("%s in HLS", audio)})
	}
}
