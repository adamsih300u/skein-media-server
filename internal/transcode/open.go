package transcode

import (
	"crypto/rand"
	"encoding/hex"
	"log/slog"

	"github.com/adamsih300u/skein/internal/media"
	"github.com/adamsih300u/skein/internal/playback"
)

// Owner says whose session this is and for which item. Only that user may
// fetch its files, for that item.
type Owner struct {
	User string
	Item string
}

// Begin starts an ffmpeg session for a remux or transcode plan over the
// probed streams of input, and returns its id. The id is 128 random bits:
// unguessable, so the owner check is a second lock and not the only one.
// startSec is where in the file output begins; 0 means the start.
func (m *Manager) Begin(o Owner, input string, streams media.Streams, plan playback.Plan, startSec float64) (string, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	id := hex.EncodeToString(b)
	job := Job{Input: input, Plan: plan, StartSec: max(startSec, 0), Encoder: m.enc.get()}
	job.Video, _ = streams.First(media.Video)
	job.Audio, _ = streams.ByIndex(plan.AudioIdx, media.Audio)
	sess, err := m.Open(id, job)
	if err != nil {
		return "", err
	}
	sess.Owner, sess.Item = o.User, o.Item
	slog.Info("transcode session", "session", id[:8], "mode", plan.Mode, "video", plan.Video, "audio", plan.Audio,
		"encoder", job.Encoder, "start", job.StartSec, "why", plan.Reasons)
	return id, nil
}
