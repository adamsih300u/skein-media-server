package hwenc

import (
	"errors"
	"reflect"
	"testing"
)

// gar01Vainfo is the decode and encode entries `vainfo` listed on
// k8-amd64-gar-01 (i5-8400T, iHD 23.1.1).
const gar01Vainfo = `vainfo: Supported profile and entrypoints
      VAProfileMPEG2Simple            :	VAEntrypointVLD
      VAProfileMPEG2Main              :	VAEntrypointVLD
      VAProfileH264Main               :	VAEntrypointVLD
      VAProfileH264Main               :	VAEntrypointEncSliceLP
      VAProfileH264High               :	VAEntrypointVLD
      VAProfileH264High               :	VAEntrypointEncSliceLP
      VAProfileJPEGBaseline           :	VAEntrypointVLD
      VAProfileJPEGBaseline           :	VAEntrypointEncPicture
      VAProfileH264ConstrainedBaseline:	VAEntrypointVLD
      VAProfileH264ConstrainedBaseline:	VAEntrypointEncSliceLP
      VAProfileVP8Version0_3          :	VAEntrypointVLD
      VAProfileHEVCMain               :	VAEntrypointVLD
      VAProfileHEVCMain10             :	VAEntrypointVLD
      VAProfileVP9Profile0            :	VAEntrypointVLD
      VAProfileVP9Profile2            :	VAEntrypointVLD
`

const decodersList = `Decoders:
 V....D = Video
 ------
 V....D h264                 H.264 / AVC
 V....D hevc                 HEVC
 V....D vp9                  Google VP9
 V....D mpeg2video           MPEG-2 video
 V....D libdav1d             dav1d AV1 decoder
 V....D av1_rkmpp            Rockchip MPP AV1 decoder
`

func TestParseVainfoKeepsDecodeEntriesOnly(t *testing.T) {
	got := ParseVainfo(gar01Vainfo)
	want := map[string][]string{
		"mpeg2video": {"Simple", "Main"},
		"h264":       {"Main", "High", "ConstrainedBaseline"},
		"hevc":       {"Main", "Main10"},
		"vp9":        {"Profile0", "Profile2"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestDecodersOnGAR01(t *testing.T) {
	// The ffmpeg list has libdav1d only: no hardware AV1 on this iGPU.
	names := ParseDecoders(decodersList)
	delete(names, "av1_rkmpp")
	byCodec := map[string]Decoder{}
	for _, d := range Decoders(ParseVainfo(gar01Vainfo), names) {
		byCodec[d.Codec] = d
	}
	for codec, status := range map[string]DecodeStatus{
		"h264": DecodeHardware, "hevc": DecodeHardware, "vp9": DecodeHardware,
		"mpeg2video": DecodeHardware, "av1": DecodeSoftware,
	} {
		if byCodec[codec].Status != status {
			t.Errorf("%s = %q, want %q", codec, byCodec[codec].Status, status)
		}
	}
	if d := byCodec["av1"]; d.Via != "libdav1d" {
		t.Errorf("av1 via = %q, want libdav1d", d.Via)
	}
	if d := byCodec["hevc"]; d.Via != "vaapi" || !reflect.DeepEqual(d.Profiles, []string{"Main", "Main10"}) {
		t.Errorf("hevc = %+v", d)
	}
}

func TestRockchipDecoderNamesCountAsHardware(t *testing.T) {
	var av1 Decoder
	for _, d := range Decoders(nil, ParseDecoders(decodersList)) {
		if d.Codec == "av1" {
			av1 = d
		}
	}
	if av1.Status != DecodeHardware || av1.Via != "rkmpp" {
		t.Errorf("av1 = %+v, want hardware via rkmpp", av1)
	}
}

func TestNoDecoderIsNone(t *testing.T) {
	for _, d := range Decoders(nil, map[string]bool{}) {
		if d.Status != DecodeNone {
			t.Errorf("%s = %q, want none", d.Codec, d.Status)
		}
	}
}

func TestReportDecodesVAAPI(t *testing.T) {
	rep := Report{Decoders: Decoders(ParseVainfo(gar01Vainfo), ParseDecoders(decodersList))}
	if !rep.DecodesVAAPI("hevc") || rep.DecodesVAAPI("av1") || rep.DecodesVAAPI("nope") {
		t.Errorf("VAAPI decode: hevc yes, av1 no, unknown no: %+v", rep.Decoders)
	}
}

func TestFailedEncodeShowsTheCause(t *testing.T) {
	out := `[hevc_vaapi @ 0x1] No usable encoding entrypoint found for profile VAProfileHEVCMain (17).
[vost#0:0/hevc_vaapi @ 0x2] [enc:hevc_vaapi @ 0x3] Error while opening encoder - maybe incorrect parameters.
[out#0/null @ 0x4] Nothing was written into output file, because at least one of its streams received no packets.`
	want := "[hevc_vaapi @ 0x1] No usable encoding entrypoint found for profile VAProfileHEVCMain (17)."
	if got := lastLine(out, errors.New("exit 1")); got != want {
		t.Errorf("got %q, want %q", got, want)
	}
	if got := lastLine("", errors.New("exit 1")); got != "exit 1" {
		t.Errorf("empty output must give the error, got %q", got)
	}
	if got := lastLine("Nothing was written", errors.New("x")); got != "Nothing was written" {
		t.Errorf("only wrap-up lines must give the last line, got %q", got)
	}
}
