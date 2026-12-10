package transcode

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"log/slog"
	"path/filepath"

	"github.com/adamsih300u/skein/internal/keyframes"
	"github.com/adamsih300u/skein/internal/media"
	"github.com/adamsih300u/skein/internal/playback"
)

// Owner says whose session this is and for which item. Only that user may
// fetch its files, for that item.
type Owner struct {
	User string
	Item string
}

// Source is the file a session plays.
type Source struct {
	Path       string
	Streams    media.Streams
	DurationMs int64
}

// Begin plans an HLS session for a remux or transcode of src and returns its
// id. ffmpeg starts when the player first asks for media. The id is 128
// random bits: unguessable, so the owner check is a second lock and not the
// only one. startSec is where the player is expected to begin.
func (m *Manager) Begin(ctx context.Context, o Owner, src Source, plan playback.Plan, startSec float64) (string, error) {
	if plan.Mode == playback.Direct {
		return "", ErrDirect
	}
	duration := float64(src.DurationMs) / 1000
	if duration <= 0 {
		return "", errors.New("transcode: the file's duration is unknown; rescan it")
	}
	if m.Refresh != nil {
		m.Refresh(ctx)
	}
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	id := hex.EncodeToString(b)
	job := Job{Input: src.Path, Plan: plan, StartSec: max(startSec, 0), Encoder: m.enc.get()}
	job.Video, _ = src.Streams.First(media.Video)
	job.DecodeVAAPI = plan.Video == playback.Encode && m.DecodeVAAPI != nil && m.DecodeVAAPI(job.Video.Codec)
	job.Audio, _ = src.Streams.ByIndex(plan.AudioIdx, media.Audio)
	if plan.Video == playback.None {
		job.Video = media.Stream{}
	}

	cuts := gridLayout(duration)
	if plan.Video == playback.Copy {
		keys, err := keyframes.Read(ctx, src.Path, m.Probe)
		if err != nil {
			return "", fmt.Errorf("transcode: keyframes: %w", err)
		}
		cuts = keyLayout(keys, duration)
	}
	sess, err := newSession(m.ctx, id, filepath.Join(m.Root, id), job, cuts, m)
	if err != nil {
		return "", err
	}
	sess.Owner, sess.Item = o.User, o.Item
	m.add(sess)
	slog.Info("transcode session", "session", id[:8], "mode", plan.Mode, "video", plan.Video, "audio", plan.Audio,
		"encoder", job.Encoder, "start", job.StartSec, "segments", cuts.count(), "why", plan.Reasons)
	return id, nil
}
