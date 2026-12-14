package jellyfin

import (
	"fmt"
	"net/http"

	"github.com/google/uuid"

	"github.com/adamsih300u/skein/internal/auth"
	"github.com/adamsih300u/skein/internal/catalog"
	"github.com/adamsih300u/skein/internal/langjobs"
	"github.com/adamsih300u/skein/internal/media"
	"github.com/adamsih300u/skein/internal/playback"
)

// chosenVersion is the file a PlaybackInfo call plays, with the other files of
// the same title (ADR 0080).
type chosenVersion struct {
	file   catalog.File
	plan   playback.Plan
	heard  langjobs.Playback
	others []catalog.File
}

// pickVersion plans every file of f's title for the caller's device and picks
// the one that plays most easily. A client that names a MediaSourceId gets
// that file.
func (a *api) pickVersion(r *http.Request, p auth.Principal, f catalog.File, limit int64, req PlaybackInfoRequest) (chosenVersion, error) {
	versions := []catalog.File{f}
	if !f.Extra {
		var err error
		if versions, err = a.Catalog.Versions(r.Context(), f.ID); err != nil {
			return chosenVersion{}, err
		}
	}
	candidates := versions
	if want, err := parseID(readParams(r).str("MediaSourceId")); err == nil {
		if v, ok := byID(versions, want); ok {
			candidates = []catalog.File{v}
		}
	}
	heards := map[string]langjobs.Playback{}
	var failed error
	i, plan := playback.Best(candidates, func(v catalog.File) playback.Plan {
		src := v.Source(limit)
		if req.AudioStreamIndex != nil {
			src.AudioPick = *req.AudioStreamIndex
		}
		h, err := a.filtering(r.Context(), p, v)
		if err != nil {
			failed = err
		}
		heards[v.ID.String()] = h
		src.AudioFilter = h.AudioFilter
		return playback.Decide(src, req.DeviceProfile.capsFor(v.Streams, v.Container))
	}, func(v catalog.File) int64 { return v.SizeBytes })
	if failed != nil {
		return chosenVersion{}, failed
	}
	best := candidates[i]
	out := chosenVersion{file: best, plan: plan, heard: heards[best.ID.String()]}
	for _, v := range versions {
		if v.ID != best.ID {
			out.others = append(out.others, v)
		}
	}
	return out, nil
}

func byID(files []catalog.File, id uuid.UUID) (catalog.File, bool) {
	for _, f := range files {
		if f.ID == id {
			return f, true
		}
	}
	return catalog.File{}, false
}

// otherSources lists the files a client may pick instead, named so a person
// can tell them apart.
func otherSources(files []catalog.File) []MediaSourceInfo {
	out := make([]MediaSourceInfo, len(files))
	for i, f := range files {
		m := sourceInfo(source{id: f.ID, container: f.Container, streams: f.Streams, durationMs: f.DurationMs}, nil, "")
		m.Name = versionName(f)
		out[i] = m
	}
	return out
}

// versionName reads like "1080p HEVC" from the file's first video stream.
func versionName(f catalog.File) string {
	for _, s := range f.Streams {
		if s.Type == media.Video {
			if s.Height > 0 {
				return fmt.Sprintf("%dp %s", s.Height, s.Codec)
			}
			return s.Codec
		}
	}
	return "Default"
}
