package scanner

import (
	"maps"
	"testing"

	"github.com/adamsih300u/skein/internal/media"
)

func TestReplacements(t *testing.T) {
	const wheel, benny = "/m/Wheel (1983)/Season 44/", "/m/Jack Benny/"
	for _, c := range []struct {
		name          string
		lib           media.LibraryKind
		stay, out, in []string
		want          map[string]string
	}{
		{"dated episode converted", media.Shows, nil,
			[]string{wheel + "Wheel - 2026-12-21 - Storybook WEBDL-1080p - h264.mkv"},
			[]string{wheel + "Wheel - 2026-12-21 - Storybook WEBDL-1080p - h265.mkv"},
			map[string]string{wheel + "Wheel - 2026-12-21 - Storybook WEBDL-1080p - h264.mkv": wheel + "Wheel - 2026-12-21 - Storybook WEBDL-1080p - h265.mkv"}},
		{"dated episode upgraded with a new title", media.Shows,
			[]string{wheel + "Wheel - 2026-12-22 - Winter.mkv"},
			[]string{wheel + "Wheel - 2026-12-21 - TBA HDTV-720p.mkv"},
			[]string{wheel + "Wheel - 2026-12-21 - Storybook WEBDL-1080p.mkv"},
			map[string]string{wheel + "Wheel - 2026-12-21 - TBA HDTV-720p.mkv": wheel + "Wheel - 2026-12-21 - Storybook WEBDL-1080p.mkv"}},
		{"many files on one date, one converted", media.Shows,
			[]string{benny + "2021-04-27 - Episode 15 - 1.mp4"},
			[]string{benny + "2021-04-27 - Episode 15 - 2.mp4"},
			[]string{benny + "2021-04-27 - Episode 15 - 2 - HEVC.mkv"},
			map[string]string{benny + "2021-04-27 - Episode 15 - 2.mp4": benny + "2021-04-27 - Episode 15 - 2 - HEVC.mkv"}},
		{"many files on one date, another arrives", media.Shows,
			[]string{benny + "2021-04-27 - Episode 15 - 1.mp4"},
			[]string{benny + "2021-04-27 - Episode 15 - 2.mp4"},
			[]string{benny + "2021-04-27 - Episode 20 - 6.mp4"}, nil},
		{"a converted neighbour still shares the date", media.Shows, nil,
			[]string{benny + "2021-04-27 - A.mp4", benny + "2021-04-27 - B.mp4"},
			[]string{benny + "2021-04-27 - A - HEVC.mkv", benny + "2021-04-27 - C.mp4"},
			map[string]string{benny + "2021-04-27 - A.mp4": benny + "2021-04-27 - A - HEVC.mkv"}},
		{"episode with no number or date", media.Shows, nil,
			[]string{"/m/Password Plus/Password Plus 1981 #2-IvhB4J.mp4"},
			[]string{"/m/Password Plus/Password Plus 1981 #2-IvhB4J - AV1.mkv"},
			map[string]string{"/m/Password Plus/Password Plus 1981 #2-IvhB4J.mp4": "/m/Password Plus/Password Plus 1981 #2-IvhB4J - AV1.mkv"}},
		{"movie with no folder", media.Movies, nil,
			[]string{"/m/Heat.1995.x264-GRP.mkv"}, []string{"/m/Heat.1995.x265-GRP.mkv"},
			map[string]string{"/m/Heat.1995.x264-GRP.mkv": "/m/Heat.1995.x265-GRP.mkv"}},
		{"video named after its file", media.Videos, nil,
			[]string{"/m/Misc/Silkworms.mp4"}, []string{"/m/Misc/Silkworms - HEVC.mkv"},
			map[string]string{"/m/Misc/Silkworms.mp4": "/m/Misc/Silkworms - HEVC.mkv"}},
		{"a different video", media.Videos, nil,
			[]string{"/m/Misc/Silkworms.mp4"}, []string{"/m/Misc/Bees.mp4"}, nil},
	} {
		plan := newPlanner(c.lib)
		kind := media.Movie
		if c.lib == media.Shows {
			kind = media.Episode
		}
		known, seen := map[string]existing{}, map[string]bool{}
		for _, p := range c.stay {
			known[p], seen[p] = existing{kind: kind}, true
		}
		for _, p := range c.out {
			known[p] = existing{kind: kind}
		}
		var added []entry
		for _, p := range c.in {
			seen[p] = true
			added = append(added, plan.entry(file{root: "/m", path: p}))
		}
		if got := replacements(plan, []string{"/m"}, known, added, seen, guard{}); !maps.Equal(got, c.want) {
			t.Errorf("%s:\n got %v\nwant %v", c.name, got, c.want)
		}
	}
}
