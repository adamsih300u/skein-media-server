package transcode

import (
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"slices"
	"time"
)

// Limits bounds how much of the sessions is on disk at once.
type Limits struct {
	Ahead  time.Duration // ffmpeg is suspended this far past the player
	Behind time.Duration // segments kept for a short rewind
	Bytes  int64         // per session: its share of the scratch space
}

// DefaultLimits apply until settings say otherwise. Bytes is used only when
// the size of the scratch space can't be read.
var DefaultLimits = Limits{Ahead: 2 * time.Minute, Behind: time.Minute, Bytes: 2 << 30}

// keep is how many segments either side of the player are never deleted for
// size.
const keep = 2

// step takes in what ffmpeg has finished, then paces it and prunes. The
// caller holds s.mu.
func (s *Session) step() {
	r := s.run
	if r == nil {
		return
	}
	s.limits = s.budget.share(s)
	exited := r.exited() // read before the playlist, so nothing is missed
	for _, p := range r.pieces() {
		if err := s.take(r, p); err != nil {
			slog.Warn("transcode piece", "session", s.ID, "err", err)
			return
		}
	}
	if exited && r.err == nil && len(r.held) > 0 {
		s.finish(r)
	}
	s.pace(r)
	s.prune()
}

// take files one piece under its planned segment.
func (s *Session) take(r *run, p piece) error {
	if r.clock < 0 {
		init := filepath.Join(r.dir, InitFile)
		if isTS(s.job.Plan) { // MPEG-TS pieces carry their own headers
			init = ""
		}
		at, err := s.origin(s.ctx, init, p.path, s.job.Video.Codec != "")
		if err != nil {
			return err
		}
		r.clock = max(at-clockShift(s.job.Plan), 0)
		if !s.hasInit {
			if init != "" {
				if err := copyFile(filepath.Join(s.Dir, InitFile), init); err != nil {
					return err
				}
			}
			s.hasInit = true
		}
	}
	for r.next < s.plan.count()-1 && r.clock >= s.plan.end(r.next)-slack {
		s.finish(r)
	}
	// A seek can land before the wanted segment; those pieces are dropped.
	if r.clock >= s.plan.start(r.next)-slack {
		r.held = append(r.held, p.path)
	} else {
		_ = os.Remove(p.path)
	}
	r.clock += p.seconds
	r.read++
	// Don't wait for the following keyframe to publish a full segment.
	if r.next < s.plan.count()-1 && r.clock >= s.plan.end(r.next)-slack {
		s.finish(r)
	}
	return nil
}

func (s *Session) finish(r *run) {
	if len(r.held) > 0 {
		size, err := join(filepath.Join(s.Dir, segmentName(r.next, s.job.Plan)), r.held, !isTS(s.job.Plan))
		if err != nil {
			slog.Warn("transcode segment", "session", s.ID, "err", err)
		} else {
			s.have[r.next] = size
		}
		r.held = nil
	}
	r.next++
}

func (s *Session) total() (n int64) {
	for _, size := range s.have {
		n += size
	}
	return n
}

// pace suspends ffmpeg when it is far enough ahead of the player.
func (s *Session) pace(r *run) {
	if r.next >= s.plan.count() {
		return
	}
	ahead := s.plan.start(r.next) - s.plan.start(s.playhead)
	full := s.total() >= s.limits.Bytes && r.next > s.playhead+keep
	r.pause(ahead >= s.limits.Ahead.Seconds() || full)
}

// prune deletes segments the player has left behind and, over budget, the
// oldest of those and then any left far ahead by an earlier run.
func (s *Session) prune() {
	horizon := s.plan.start(s.playhead) - s.limits.Behind.Seconds()
	var behind, stray []int
	for i := range s.have {
		switch {
		case s.plan.end(i) < horizon:
			s.drop(i)
		case i < s.playhead-keep:
			behind = append(behind, i)
		case s.run != nil && i >= s.run.next && i > s.playhead+keep:
			stray = append(stray, i)
		}
	}
	slices.Sort(behind)
	slices.Sort(stray)
	slices.Reverse(stray)
	for _, i := range append(behind, stray...) {
		if s.total() <= s.limits.Bytes {
			return
		}
		s.drop(i)
	}
}

func copyFile(dst, src string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		return err
	}
	return out.Close()
}
