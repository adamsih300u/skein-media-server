package playback

import (
	"errors"
	"io/fs"
	"log/slog"
	"net/http"
	"os"
)

// ServeFile sends the media file at path as it is, which is direct play.
// http.ServeContent does byte ranges (206, 416), If-Range, conditional GETs
// and HEAD. A file the catalog lists but the disk lost (an unmounted share, a
// deletion the scanner hasn't seen yet) is a 404, not a crash.
func ServeFile(w http.ResponseWriter, r *http.Request, path, container string) {
	file, err := os.Open(path)
	if err == nil {
		defer file.Close()
		var st fs.FileInfo
		if st, err = file.Stat(); err == nil && !st.IsDir() {
			w.Header().Set("Content-Type", MIME(Family(container)))
			w.Header().Set("Cache-Control", "private, no-cache")
			http.ServeContent(w, r, "", st.ModTime(), file)
			return
		}
	}
	if err == nil || errors.Is(err, fs.ErrNotExist) {
		http.Error(w, "file is not available", http.StatusNotFound)
		return
	}
	slog.Error("open media file", "path", path, "err", err)
	http.Error(w, "file is not readable", http.StatusInternalServerError)
}
