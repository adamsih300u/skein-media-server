package transcode

import (
	"io/fs"
	"log/slog"
)

// endedShort handles run r exiting without an error before it made segment n.
// ffmpeg can take a read that fails partway for the end of the file, so n gets
// one more run before it is refused. The caller holds s.mu.
func (s *Session) endedShort(r *run, n int) error {
	again := !s.retried[n]
	slog.Warn("transcode: ffmpeg ended before the planned end", "session", s.ID, "file", s.job.Input,
		"segment", n, "segments", s.plan.count(), "at", s.plan.start(n), "retry", again, "ffmpeg", r.errs.String())
	if !again {
		return fs.ErrNotExist
	}
	s.retried[n] = true
	s.dropDecode() // hardware decode may be what ended the run
	return s.restart(n)
}

// dropDecode moves the rest of the session to CPU decode (ADR 0095). It
// reports false when the session already decodes on the CPU. The caller holds
// s.mu.
func (s *Session) dropDecode() bool {
	if len(s.job.Decode) == 0 {
		return false
	}
	slog.Warn("transcode: a run with hardware decode ended early; the CPU decodes from here", "session", s.ID, "file", s.job.Input)
	s.job.Decode = nil
	return true
}
