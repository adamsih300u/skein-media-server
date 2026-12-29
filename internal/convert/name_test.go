package convert

import "testing"

func TestOutputName(t *testing.T) {
	h265 := Profile{Mode: CRF, Codec: H265}
	h264 := Profile{Mode: CRF, Codec: H264}
	av1 := Profile{Mode: CRF, Codec: AV1}
	for _, c := range []struct {
		name string
		in   string
		p    Profile
		hw   bool
		want string
	}{
		{"x264 swaps", "Title.2020.1080p.BluRay.x264-GRP.mp4", h265, false, "Title.2020.1080p.BluRay.x265-GRP.mkv"},
		{"x264 on hardware", "Title.2020.1080p.BluRay.x264-GRP.mkv", h265, true, "Title.2020.1080p.BluRay.H.265-GRP.mkv"},
		{"H.264 swaps", "Title (2020) [H.264].mp4", h265, false, "Title (2020) [H.265].mkv"},
		{"H264 swaps", "Title.H264.mkv", h265, false, "Title.H265.mkv"},
		{"AVC swaps", "Title 2020 AVC.mkv", h265, false, "Title 2020 HEVC.mkv"},
		{"lower case kept", "title.h264.mkv", h265, false, "title.h265.mkv"},
		{"to AV1", "Title.x265.mkv", av1, false, "Title.AV1.mkv"},
		{"to H264", "Title.HEVC.mkv", h264, false, "Title.AVC.mkv"},
		{"scene without token", "Title.2020.1080p.BluRay-GRP.mkv", h265, false, "Title.2020.1080p.BluRay.HEVC-GRP.mkv"},
		{"scene without group", "Title.2020.1080p.mkv", h265, false, "Title.2020.1080p.HEVC.mkv"},
		{"plex without token", "Title (2020).mp4", h265, false, "Title (2020) - HEVC.mkv"},
		{"copy keeps the name", "Title.x264-GRP.mp4", Profile{Mode: Copy}, false, "Title.x264-GRP.mkv"},
		{"a word that holds a codec is left alone", "Avcado.2020.mkv", h265, false, "Avcado.2020.HEVC.mkv"},
	} {
		if got := OutputName(c.in, c.p, c.hw); got != c.want {
			t.Errorf("%s: OutputName(%q) = %q, want %q", c.name, c.in, got, c.want)
		}
		if a, b := StemWithoutCodec(c.in), StemWithoutCodec(c.want); a != b {
			t.Errorf("%s: a file and its conversion differ: %q and %q", c.name, a, b)
		}
	}
}

func TestSidecars(t *testing.T) {
	got := Sidecars("Title (2020)", "Title (2020) - HEVC", []string{
		"Title (2020).mp4", "Title (2020).en.srt", "Title (2020).nfo", "Title (2020)-poster.jpg", "Other.nfo", "Title (2020).mkv",
	})
	want := map[string]string{
		"Title (2020).en.srt": "Title (2020) - HEVC.en.srt",
		"Title (2020).nfo":    "Title (2020) - HEVC.nfo",
	}
	if len(got) != len(want) {
		t.Fatalf("Sidecars = %v, want %v", got, want)
	}
	for k, v := range want {
		if got[k] != v {
			t.Errorf("Sidecars[%q] = %q, want %q", k, got[k], v)
		}
	}
}
