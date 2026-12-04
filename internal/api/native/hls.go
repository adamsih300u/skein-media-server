package native

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/adamsih300u/skein/internal/apitypes"
	"github.com/adamsih300u/skein/internal/auth"
	"github.com/adamsih300u/skein/internal/catalog"
	"github.com/adamsih300u/skein/internal/media"
	"github.com/adamsih300u/skein/internal/playback"
	"github.com/adamsih300u/skein/internal/transcode"
)

// playlistWait bounds how long the first playlist request waits for ffmpeg
// to write it.
const playlistWait = 30 * time.Second

// startHLS starts an ffmpeg session for a remux or transcode plan and
// returns the playlist URL. The session is bound to the caller and the item.
func (s *Server) startHLS(ctx context.Context, f catalog.File, plan playback.Plan) (string, error) {
	p, ok := auth.FromContext(ctx)
	if !ok {
		return "", errors.New("hls: no caller")
	}
	id, err := sessionID()
	if err != nil {
		return "", err
	}
	job := transcode.Job{Input: f.Path, Plan: plan}
	job.Video, _ = f.Streams.First(media.Video)
	job.Audio, _ = f.Streams.ByIndex(plan.AudioIdx, media.Audio)
	sess, err := s.Transcode.Open(id, job)
	if err != nil {
		return "", err
	}
	sess.Owner, sess.Item = p.UserID.String(), f.ID.String()
	return hlsURL(f.ID.String(), id, transcode.Playlist), nil
}

func hlsURL(item, session, name string) string {
	return Prefix + "/items/" + item + "/hls/" + session + "/" + name
}

// sessionID is 128 random bits: unguessable, so the owner check is a second
// lock and not the only one.
func sessionID() (string, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

// GetHlsFile serves one file of an HLS session. The catalog read applies
// row-level security, so an item in a hidden library is a 404 here too; the
// session must also be the caller's, for this item.
func (s *Server) GetHlsFile(ctx context.Context, req apitypes.GetHlsFileRequestObject) (apitypes.GetHlsFileResponseObject, error) {
	p, ok := auth.FromContext(ctx)
	if !ok || s.Transcode == nil {
		return apitypes.GetHlsFile404Response{}, nil
	}
	if _, err := s.Catalog.File(ctx, req.Id); errors.Is(err, catalog.ErrNotFound) {
		return apitypes.GetHlsFile404Response{}, nil
	} else if err != nil {
		return nil, err
	}
	sess, found := s.Transcode.Get(req.Session)
	if !found || sess.Owner != p.UserID.String() || sess.Item != req.Id.String() {
		return apitypes.GetHlsFile404Response{}, nil
	}
	path, err := sess.Path(req.Name)
	if err != nil {
		return apitypes.GetHlsFile404Response{}, nil
	}
	if req.Name == transcode.Playlist {
		wait, cancel := context.WithTimeout(ctx, playlistWait)
		defer cancel()
		if err := sess.Ready(wait); err != nil {
			return nil, err
		}
	}
	return hlsFile{r: requestFrom(ctx), path: path, name: req.Name}, nil
}

// hlsFile streams one session file. The playlist grows while ffmpeg runs,
// so it is never cached; segments never change once written.
type hlsFile struct {
	r    *http.Request
	path string
	name string
}

func (v hlsFile) VisitGetHlsFileResponse(w http.ResponseWriter) error {
	file, err := os.Open(v.path)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			http.Error(w, "not available yet", http.StatusNotFound)
			return nil
		}
		return err
	}
	defer file.Close()
	st, err := file.Stat()
	if err != nil {
		return err
	}
	w.Header().Set("Content-Type", hlsType(v.name))
	if v.name == transcode.Playlist {
		w.Header().Set("Cache-Control", "no-store")
	} else {
		w.Header().Set("Cache-Control", "private, max-age=3600")
	}
	http.ServeContent(w, v.r, "", st.ModTime(), file)
	return nil
}

func hlsType(name string) string {
	switch filepath.Ext(name) {
	case ".m3u8":
		return "application/vnd.apple.mpegurl"
	case ".m4s":
		return "video/iso.segment"
	default:
		return "video/mp4"
	}
}
