package trackstream

import (
	"net/http"

	"github.com/adamsih300u/skein/internal/catalog"
	"github.com/adamsih300u/skein/internal/playback"
	"github.com/adamsih300u/skein/internal/transcode"
)

// ServeAsIs answers a request for the file itself under a bitrate limit
// (ADR 0013): music over it is converted, video over it is refused. muted is a
// video the caller may only hear through the language filter (ADR 0026).
func ServeAsIs(w http.ResponseWriter, r *http.Request, m *transcode.Manager, f catalog.File, limit int64, muted bool) {
	src := f.Source(limit)
	if f.Kind.IsAudio() {
		Serve(w, r, m, f, playback.CapAudio(src, playback.Plan{Mode: playback.Direct}), Options{})
		return
	}
	if muted {
		http.Error(w, "the language filter is on for you, so the original file is not available. Play the title instead.", http.StatusForbidden)
		return
	}
	if src.OverLimit() {
		http.Error(w, "this file is over the limit for streams away from home", http.StatusForbidden)
		return
	}
	playback.ServeFile(w, r, f.Path, f.Container)
}
