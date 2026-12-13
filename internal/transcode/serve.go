package transcode

import (
	"context"
	"errors"
	"io/fs"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"time"
)

// mediaWait bounds how long a request waits for ffmpeg to make its file.
const mediaWait = 30 * time.Second

// Serve writes one file of session id to w for owner o. A session that is
// unknown, someone else's, or for another item, and a name a session never
// serves, are all 404. The caller has already checked the user may see the
// item.
func (m *Manager) Serve(w http.ResponseWriter, r *http.Request, o Owner, id, name string) {
	sess, ok := m.Get(id)
	if !ok || sess.Owner != o.User || sess.Item != o.Item {
		http.NotFound(w, r)
		return
	}
	wait, cancel := context.WithTimeout(r.Context(), mediaWait)
	defer cancel()
	path, err := sess.Wait(wait, name)
	switch {
	case errors.Is(err, ErrBadName), errors.Is(err, fs.ErrNotExist), errors.Is(err, errClosed):
		http.NotFound(w, r)
	case errors.Is(err, errSuperseded), errors.Is(err, context.Canceled):
		http.Error(w, "not wanted any more", http.StatusServiceUnavailable)
	case err != nil:
		slog.Error("hls file not ready", "session", id, "name", name, "err", err)
		http.Error(w, "transcode failed", http.StatusBadGateway)
	default:
		serveFile(w, r, path, name)
	}
}

// serveFile streams one session file. A segment remade after a seek holds
// the same stretch of film, so it may be cached.
func serveFile(w http.ResponseWriter, r *http.Request, path, name string) {
	file, err := os.Open(path)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			http.Error(w, "not available yet", http.StatusNotFound)
			return
		}
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	defer file.Close()
	st, err := file.Stat()
	if err != nil {
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", contentType(name))
	if name == Playlist {
		w.Header().Set("Cache-Control", "no-store")
	} else {
		w.Header().Set("Cache-Control", "private, max-age=3600")
	}
	http.ServeContent(w, r, "", st.ModTime(), file)
}

func contentType(name string) string {
	switch filepath.Ext(name) {
	case ".m3u8":
		return "application/vnd.apple.mpegurl"
	case ".m4s":
		return "video/iso.segment"
	case ".ts":
		return "video/mp2t"
	default:
		return "video/mp4"
	}
}
