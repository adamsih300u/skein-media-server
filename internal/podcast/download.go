package podcast

import (
	"context"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"

	"github.com/google/uuid"
)

// Limits on a downloaded episode.
const (
	maxEpisodeBytes  = 2 << 30
	downloadTimeout  = 30 * time.Minute
	maxLiveDownloads = 4 // at once in one process, worker and on-demand together
)

var downloadSlots = make(chan struct{}, maxLiveDownloads)

// download is what fetching an episode needs to know about it.
type download struct {
	ID, FeedID   uuid.UUID
	URL, Mime    string
}

// extension picks a file extension from the audio type, then the URL.
func extension(mimeType, rawURL string) string {
	switch strings.ToLower(strings.TrimSpace(strings.SplitN(mimeType, ";", 2)[0])) {
	case "audio/mpeg", "audio/mp3":
		return ".mp3"
	case "audio/mp4", "audio/x-m4a", "audio/m4a", "audio/aac":
		return ".m4a"
	case "audio/ogg", "application/ogg", "audio/opus":
		return ".ogg"
	case "audio/wav", "audio/x-wav":
		return ".wav"
	case "audio/flac":
		return ".flac"
	}
	switch ext := strings.ToLower(path.Ext(strings.SplitN(rawURL, "?", 2)[0])); ext {
	case ".mp3", ".m4a", ".aac", ".ogg", ".opus", ".wav", ".flac", ".mp4":
		return ext
	}
	return ".mp3"
}

// relPath is where an episode's file lives, relative to the data directory.
func (d download) relPath() string {
	return filepath.Join("podcasts", d.FeedID.String(), d.ID.String()+extension(d.Mime, d.URL))
}

// fetchFile downloads the episode and returns its path under the data directory.
func (s *Service) fetchFile(ctx context.Context, d download) (string, error) {
	select {
	case downloadSlots <- struct{}{}:
		defer func() { <-downloadSlots }()
	case <-ctx.Done():
		return "", ctx.Err()
	}
	ctx, cancel := context.WithTimeout(ctx, downloadTimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, d.URL, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", "Skein")
	resp, err := s.client.Do(req)
	if err != nil {
		return "", fmt.Errorf("the audio could not be reached: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("the audio answered %s", resp.Status)
	}
	if t, _, _ := mime.ParseMediaType(resp.Header.Get("Content-Type")); strings.HasPrefix(t, "text/") {
		return "", errors.New("the link is a web page, not audio")
	}
	rel := d.relPath()
	final := filepath.Join(s.dir, rel)
	if err := os.MkdirAll(filepath.Dir(final), 0o755); err != nil {
		return "", err
	}
	tmp, err := os.CreateTemp(filepath.Dir(final), ".part-*")
	if err != nil {
		return "", err
	}
	defer os.Remove(tmp.Name()) // a no-op once renamed
	n, err := io.Copy(tmp, io.LimitReader(resp.Body, maxEpisodeBytes+1))
	if cerr := tmp.Close(); err == nil {
		err = cerr
	}
	switch {
	case err != nil:
		return "", err
	case n > maxEpisodeBytes:
		return "", errors.New("the audio is larger than the limit")
	case n == 0:
		return "", errors.New("the audio is empty")
	}
	if err := os.Chmod(tmp.Name(), 0o644); err != nil {
		return "", err
	}
	if err := os.Rename(tmp.Name(), final); err != nil {
		return "", err
	}
	return rel, nil
}

// safePath resolves a stored relative path inside the data directory, or ""
// if it would leave it.
func (s *Service) safePath(rel string) string {
	if rel == "" || filepath.IsAbs(rel) || !strings.HasPrefix(filepath.Clean(rel), "podcasts"+string(filepath.Separator)) {
		return ""
	}
	return filepath.Join(s.dir, filepath.Clean(rel))
}
