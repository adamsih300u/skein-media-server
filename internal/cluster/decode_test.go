package cluster

import (
	"testing"

	"github.com/adamsih300u/skein/internal/hwenc"
	"github.com/adamsih300u/skein/internal/media"
	"github.com/adamsih300u/skein/internal/playback"
	"github.com/adamsih300u/skein/internal/transcode"
)

// worker is a connected member with a decode report: hw lists the codecs its
// VA-API driver decodes.
func worker(name string, active int, hw ...string) *member {
	rep := &hwenc.Report{}
	for _, c := range hw {
		rep.Decoders = append(rep.Decoders, hwenc.Decoder{Codec: c, Status: hwenc.DecodeHardware, Via: "vaapi"})
	}
	return &member{name: name, status: Status{Active: active}, report: rep}
}

func names(ts []target) []string {
	out := make([]string, len(ts))
	for i, t := range ts {
		out[i] = "local"
		if t.worker != nil {
			out[i] = t.worker.name
		}
	}
	return out
}

func sameNames(got []target, want ...string) bool {
	g := names(got)
	if len(g) != len(want) {
		return false
	}
	for i := range g {
		if g[i] != want[i] {
			return false
		}
	}
	return true
}

func TestHardwareDecodeNodeWinsAtEqualLoad(t *testing.T) {
	pi, gar := worker("pi", 0), worker("gar", 0, "hevc")
	got := preferDecode(order(nil, []*member{pi, gar}), media.Stream{Codec: "hevc"})
	if !sameNames(got, "gar", "pi") {
		t.Errorf("got %v", names(got))
	}
}

func TestHardwareDecodeNodeWinsWithinSlack(t *testing.T) {
	pi, gar := worker("pi", 0), worker("gar", decodeSlack, "hevc")
	got := preferDecode(order(nil, []*member{pi, gar}), media.Stream{Codec: "hevc"})
	if !sameNames(got, "gar", "pi") {
		t.Errorf("a decode node %d sessions busier still wins: %v", decodeSlack, names(got))
	}
}

func TestHardwareDecodeNodeLosesWhenTooBusy(t *testing.T) {
	pi, gar := worker("pi", 0), worker("gar", decodeSlack+1, "hevc")
	got := preferDecode(order(nil, []*member{pi, gar}), media.Stream{Codec: "hevc"})
	if !sameNames(got, "pi", "gar") {
		t.Errorf("past the slack, least busy wins: %v", names(got))
	}
}

func TestNoPreferenceForACodecNobodyDecodes(t *testing.T) {
	pi, gar := worker("pi", 0), worker("gar", 1, "hevc")
	got := preferDecode(order(nil, []*member{pi, gar}), media.Stream{Codec: "av1"})
	if !sameNames(got, "pi", "gar") {
		t.Errorf("av1 has no hardware decoder here: %v", names(got))
	}
}

func TestThisProcessNeverMovesUp(t *testing.T) {
	local := 0
	gar := worker("gar", 1, "av1")
	got := preferDecode(order(&local, []*member{gar}), media.Stream{Codec: "av1"})
	if !sameNames(got, "gar", "local") {
		t.Errorf("got %v", names(got))
	}
	got = preferDecode(order(&local, []*member{worker("pi", 0)}), media.Stream{Codec: "av1"})
	if !sameNames(got, "pi", "local") {
		t.Errorf("a worker still wins an equal load: %v", names(got))
	}
}

func TestMemberWithoutAReportDecodesInSoftware(t *testing.T) {
	m := &member{name: "new"}
	if m.decodes(media.Stream{Codec: "h264"}) {
		t.Error("no report yet: software")
	}
}

func TestOnlyEncodedVideoNeedsADecoder(t *testing.T) {
	src := transcode.Source{Streams: media.Streams{{Type: media.Video, Codec: "av1"}}}
	if c := decodeStream(src, playback.Plan{Video: playback.Encode}).Codec; c != "av1" {
		t.Errorf("encode: %q", c)
	}
	for _, a := range []playback.Action{playback.Copy, playback.None} {
		if c := decodeStream(src, playback.Plan{Video: a}).Codec; c != "" {
			t.Errorf("%s needs no decoder, got %q", a, c)
		}
	}
}
