package native

import (
	"context"

	"github.com/adamsih300u/skein/internal/apitypes"
	"github.com/adamsih300u/skein/internal/auth"
	"github.com/adamsih300u/skein/internal/catalog"
	"github.com/adamsih300u/skein/internal/langjobs"
)

// itemFilterMark is the language filter mark for the title page: set for a
// movie or episode when the caller's filter is on, nil for everything else.
// The player shows no mark; the title page is where a viewer learns that a
// title plays unmuted.
func (s *Server) itemFilterMark(ctx context.Context, it catalog.Item) (*apitypes.LanguageMark, error) {
	p, ok := auth.FromContext(ctx)
	if !ok || s.Language == nil || !it.Kind.Playable() || it.Kind.IsAudio() {
		return nil, nil
	}
	heard, err := s.Language.ForPlayback(ctx, p.UserID, it.ID)
	if err != nil || heard.Mark == langjobs.Off {
		return nil, err
	}
	mark := apitypes.LanguageMark(heard.Mark)
	return &mark, nil
}
