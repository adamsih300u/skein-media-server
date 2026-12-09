package native

import (
	"context"

	"github.com/adamsih300u/skein/internal/auth"
	"github.com/adamsih300u/skein/internal/media"
)

// audioPick is the audio track a plan starts in (ADR 0047). A track the
// viewer chose in the player wins. Otherwise the first main track in the
// person's language, else 0 so the file's default plays.
func (s *Server) audioPick(ctx context.Context, chosen *int, streams media.Streams) int {
	if chosen != nil {
		return *chosen
	}
	p, ok := auth.FromContext(ctx)
	if !ok {
		return 0
	}
	pr, err := s.Auth.Preferences(ctx, p)
	if err != nil || pr.AudioLanguage == "" {
		return 0 // a failed read plays the default; it never blocks playback
	}
	if st, ok := streams.AudioIn(pr.AudioLanguage); ok {
		return st.Index
	}
	return 0
}
