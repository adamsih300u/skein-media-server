package convert

import (
	"slices"
	"strings"
	"testing"

	"github.com/adamsih300u/skein/internal/media"
)

func crfProfile(c Codec) Profile {
	return Profile{Name: "p", Mode: CRF, Codec: c, CRF: 22, Output: KeepBoth}
}

var (
	sdr        = media.Stream{Index: 0, Type: media.Video, Codec: "h264", Height: 1080}
	hdr10      = media.Stream{Index: 0, Type: media.Video, Codec: "hevc", Height: 2160, BitDepth: 10, ColorTrans: "smpte2084"}
	interlaced = media.Stream{Index: 0, Type: media.Video, Codec: "mpeg2video", Height: 480, FieldOrder: "tt"}
)

func TestValidSourceRules(t *testing.T) {
	vmafAV1 := crfProfile(AV1)
	vmafAV1.Mode, vmafAV1.VMAF = VMAF, 94
	cases := []struct {
		name string
		edit func(*Profile)
		ok   bool
	}{
		{"x265 grain on VMAF", func(p *Profile) { p.Source, p.Mode, p.VMAF = FilmGrain, VMAF, 94 }, true},
		{"AV1 grain on CRF", func(p *Profile) { p.Codec, p.Source = AV1, FilmGrain }, true},
		{"AV1 grain on VMAF", func(p *Profile) { *p = vmafAV1; p.Source = FilmGrain }, false},
		{"grain on copy", func(p *Profile) { p.Mode, p.Source = Copy, FilmGrain }, false},
		{"unknown type", func(p *Profile) { p.Source = "cartoon" }, false},
		{"HDR on H.265 CRF", func(p *Profile) { p.HDR = true }, true},
		{"HDR on H.264", func(p *Profile) { p.Codec, p.HDR = H264, true }, false},
		{"HDR on VMAF", func(p *Profile) { p.Mode, p.VMAF, p.HDR = VMAF, 94, true }, false},
	}
	for _, c := range cases {
		p := crfProfile(H265)
		c.edit(&p)
		if err := p.Validate(); (err == nil) != c.ok {
			t.Errorf("%s: Validate() = %v, want ok=%v", c.name, err, c.ok)
		}
	}
}

func TestChooseUsesSoftwareForGrainAndHDR(t *testing.T) {
	ready := []string{"hevc_rkmpp", "hevc_vaapi"}
	grain := crfProfile(H265)
	grain.Source = FilmGrain
	if enc, why := Choose(grain, sdr, ready); enc.Hardware || !strings.Contains(why, "film grain") {
		t.Errorf("grain chose %s (%q)", enc.Name, why)
	}
	h := crfProfile(H265)
	h.HDR = true
	if enc, why := Choose(h, hdr10, ready); enc.Hardware || !strings.Contains(why, "HDR") {
		t.Errorf("HDR file chose %s (%q)", enc.Name, why)
	}
	if enc, _ := Choose(h, sdr, ready); !enc.Hardware {
		t.Errorf("SDR file on an HDR profile chose %s, want hardware", enc.Name)
	}
}

func TestTuneFlags(t *testing.T) {
	cases := []struct {
		src  SourceType
		enc  string
		want string
	}{
		{FilmGrain, "libx265", "-tune grain"},
		{FilmGrain, "libx264", "-tune grain"},
		{FilmGrain, "libsvtav1", "-svtav1-params film-grain=8"},
		{Animation, "libx265", "-tune animation"},
		{Animation, "libsvtav1", ""},
		{Animation, "hevc_rkmpp", ""},
		{Standard, "libx265", ""},
	}
	for _, c := range cases {
		p := Profile{Source: c.src}
		if got := strings.Join(p.tune(encoders[c.enc]), " "); got != c.want {
			t.Errorf("%s on %s: %q, want %q", c.src, c.enc, got, c.want)
		}
	}
}

func TestArgsDeinterlaceBeforeScaling(t *testing.T) {
	p := crfProfile(H265)
	p.MaxHeight = 480
	a := Args(p, "in.mpg", "out.mkv", media.Streams{interlaced}, encoders["libx265"], 22)
	i := slices.Index(a, "-filter:v:0")
	if i < 0 || !strings.HasPrefix(a[i+1], deinterlace+",scale=") {
		t.Fatalf("filter = %v", a)
	}
	a = Args(p, "in.mkv", "out.mkv", media.Streams{sdr}, encoders["libx265"], 22)
	if strings.Contains(strings.Join(a, " "), "bwdif") {
		t.Errorf("progressive source got bwdif: %v", a)
	}
}

func TestScoreArgsDeinterlaceTheReferenceOnly(t *testing.T) {
	g := ScoreArgs("enc", "ref", interlaced, 4, 0, nil)
	graph := g[slices.Index(g, "-lavfi")+1]
	if strings.Count(graph, "bwdif") != 1 || !strings.Contains(graph, "[1:v]"+deinterlace) {
		t.Errorf("graph = %s", graph)
	}
}

func TestCheckSource(t *testing.T) {
	p := crfProfile(H265)
	if err := CheckSource(p, hdr10); err == nil {
		t.Error("HDR file passed a profile without Convert HDR")
	}
	p.HDR = true
	if err := CheckSource(p, hdr10); err != nil {
		t.Errorf("HDR profile refused HDR: %v", err)
	}
	dv := hdr10
	dv.DolbyVision = true
	if err := CheckSource(p, dv); err == nil {
		t.Error("Dolby Vision passed")
	}
	remux := Profile{Name: "r", Mode: Copy, Output: KeepBoth}
	if err := CheckSource(remux, hdr10); err != nil {
		t.Errorf("copy refused HDR: %v", err)
	}
}

func TestVerifyFailsWhenHDRIsLost(t *testing.T) {
	p := crfProfile(H265)
	p.HDR = true
	lost := hdr10
	lost.ColorTrans = "bt709"
	if err := Verify(p, media.Streams{hdr10}, 0, media.Streams{lost}, 0); err == nil {
		t.Error("a result without PQ passed")
	}
	if err := Verify(p, media.Streams{hdr10}, 0, media.Streams{hdr10}, 0); err != nil {
		t.Errorf("a result with PQ failed: %v", err)
	}
}
