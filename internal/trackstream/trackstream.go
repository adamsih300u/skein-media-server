// Package trackstream answers a request for a music track's audio: the file
// as it is, or converted by ffmpeg. The Jellyfin and Subsonic adapters both
// end here, so a rule about what is copied and what is converted lives once.
package trackstream

import (
	"net/http"

	"github.com/adamsih300u/skein/internal/catalog"
	"github.com/adamsih300u/skein/internal/playback"
	"github.com/adamsih300u/skein/internal/transcode"
)

// Options say where to start and how much to compress a converted stream.
type Options struct {
	StartMs int64
	Kbps    int // 0 for the encoder's default
}

// Serve writes the track as plan says. m is nil on a pod without the
// transcode role, which can still direct-play.
func Serve(w http.ResponseWriter, r *http.Request, m *transcode.Manager, f catalog.File, plan playback.Plan, o Options) {
	if plan.Mode == playback.Direct {
		playback.ServeFile(w, r, f.Path, f.Container)
		return
	}
	if m == nil {
		http.Error(w, "music conversion is not available", http.StatusServiceUnavailable)
		return
	}
	audio, _ := f.Streams.PrimaryAudio()
	m.Audio.Serve(r.Context(), w, r.Method == http.MethodHead, transcode.AudioJob{
		Path: f.Path, AudioIdx: audio.Index, Codec: audio.Codec, Target: plan.Target,
		StartMs: o.StartMs, Kbps: o.Kbps,
	})
}
