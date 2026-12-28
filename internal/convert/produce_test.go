package convert

import (
	"context"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/adamsih300u/skein/internal/media"
)

func rockchipDecode(context.Context, media.Stream) []string { return []string{"-hwaccel", "rkmpp"} }

// failHardware makes the stand-in FFmpeg fail when it is asked for hardware decode.
func failHardware(t *testing.T, bin string) {
	t.Helper()
	b, err := os.ReadFile(bin)
	if err != nil {
		t.Fatal(err)
	}
	s := strings.Replace(string(b), "#!/bin/sh\n", "#!/bin/sh\ncase \"$*\" in *-hwaccel*) echo broken >&2; exit 1;; esac\n", 1)
	if err := os.WriteFile(bin, []byte(s), 0o755); err != nil {
		t.Fatal(err)
	}
}

func notes(req *Request) *[]string {
	var got []string
	req.Status = func(s Status) { got = append(got, s.Note) }
	return &got
}

func TestAFailedHardwareDecodeConvertsOnTheCPU(t *testing.T) {
	_, path := setup(t, "Title.2020.x264-GRP.mp4")
	l := engine(t, srcStreams, 60_300)
	l.Decode = rockchipDecode
	failHardware(t, l.FFmpeg)
	req := Request{Path: path, Profile: enc}
	said := notes(&req)
	if _, err := l.Convert(context.Background(), req); err != nil {
		t.Fatal(err)
	}
	if !slices.ContainsFunc(*said, func(n string) bool { return strings.Contains(n, "Hardware decode failed") }) {
		t.Errorf("notes: %q", *said)
	}
}

func TestDecodeFlagsComeBeforeTheSource(t *testing.T) {
	e := encoders["hevc_rkmpp"]
	e.Decode = rockchipDecode(context.Background(), media.Stream{})
	a := Args(enc, "in.mkv", "out.mkv", srcStreams, e, 28)
	if i := slices.Index(a, "-hwaccel"); i < 0 || i > slices.Index(a, "-i") {
		t.Errorf("args: %v", a)
	}
	g := strings.Join(ScoreArgs("enc", "ref", media.Stream{}, 4, 0, e.Decode), " ")
	if !strings.Contains(g, "-i enc -hwaccel rkmpp -i ref") {
		t.Errorf("only the reference uses the source's decoder: %s", g)
	}
}
