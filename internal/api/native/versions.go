package native

import (
	"context"

	"github.com/adamsih300u/skein/internal/apitypes"
	"github.com/adamsih300u/skein/internal/catalog"
	"github.com/adamsih300u/skein/internal/langjobs"
	"github.com/adamsih300u/skein/internal/playback"
)

// bestVersion plans every file of the title f belongs to and returns the one
// this device plays most easily (ADR 0080). Extras and single files come back
// as they are.
func (s *Server) bestVersion(ctx context.Context, f catalog.File, limit int64, body *apitypes.PlaybackRequest) (catalog.File, playback.Plan, langjobs.Playback, error) {
	versions := []catalog.File{f}
	if !f.Extra {
		var err error
		if versions, err = s.Catalog.Versions(ctx, f.ID); err != nil {
			return f, playback.Plan{}, langjobs.Playback{}, err
		}
	}
	caps := capsFrom(body.Capabilities)
	heards := make([]langjobs.Playback, len(versions))
	var failed error
	i, plan := playback.Best(versions, func(v catalog.File) playback.Plan {
		src := v.Source(limit)
		src.AudioPick = s.audioPick(ctx, body.AudioIndex, src.Streams)
		h, err := s.filtering(ctx, v, body.LanguageFilter)
		if err != nil {
			failed = err
		}
		for j := range versions {
			if versions[j].ID == v.ID {
				heards[j] = h
			}
		}
		src.AudioFilter = h.AudioFilter
		return playback.Decide(src, caps)
	}, func(v catalog.File) int64 { return v.SizeBytes })
	return versions[i], plan, heards[i], failed
}

// versionsBody lists the files of a title for its detail page. A single file
// returns nil, so the field is absent. Only admins see paths.
func versionsBody(files []catalog.File, admin bool) *[]apitypes.ItemVersion {
	if len(files) < 2 {
		return nil
	}
	out := make([]apitypes.ItemVersion, len(files))
	for i, f := range files {
		v := apitypes.ItemVersion{Id: f.ID, Name: f.Label(), Lead: i == 0, SizeBytes: &f.SizeBytes, Streams: streamsBody(f.Streams)}
		if f.Container != "" {
			v.Container = &f.Container
		}
		if admin {
			v.Path = &f.Path
		}
		out[i] = v
	}
	return &out
}
