package native

import (
	"github.com/adamsih300u/skein/internal/apitypes"
	"github.com/adamsih300u/skein/internal/convert"
)

func audioIn(in *apitypes.ConvertAudio) convert.Audio {
	if in == nil {
		return convert.Audio{}
	}
	a := convert.Audio{Channels: int(deref(in.Channels)), KbpsPerChannel: deref(in.KbpsPerChannel),
		KeepOriginal: deref(in.KeepOriginal), DropExtras: deref(in.DropExtras)}
	if in.Mode != nil {
		a.Mode = convert.AudioMode(*in.Mode)
	}
	if in.Codec != nil {
		a.Codec = convert.AudioCodec(*in.Codec)
	}
	for _, s := range deref(in.Sources) {
		a.Sources = append(a.Sources, string(s))
	}
	return a
}

func audioOut(a convert.Audio) *apitypes.ConvertAudio {
	mode, ch, kbps := apitypes.ConvertAudioMode(a.Mode), apitypes.ConvertAudioChannels(a.Channels), a.KbpsPerChannel
	if mode == "" {
		mode = apitypes.ConvertAudioMode(convert.AudioCopy)
	}
	src := make([]apitypes.ConvertAudioSources, len(a.Sources))
	for i, s := range a.Sources {
		src[i] = apitypes.ConvertAudioSources(s)
	}
	out := &apitypes.ConvertAudio{Mode: &mode, Channels: &ch, KbpsPerChannel: &kbps,
		KeepOriginal: &a.KeepOriginal, DropExtras: &a.DropExtras, Sources: &src}
	if a.Codec != "" {
		c := apitypes.ConvertAudioCodec(a.Codec)
		out.Codec = &c
	}
	return out
}

func scheduleIn(in *[]apitypes.ConvertWindow) []convert.Window {
	var out []convert.Window
	for _, w := range deref(in) {
		out = append(out, convert.Window{Days: w.Days, Start: w.Start, End: w.End})
	}
	return out
}

func scheduleOut(in []convert.Window) *[]apitypes.ConvertWindow {
	out := make([]apitypes.ConvertWindow, len(in))
	for i, w := range in {
		out[i] = apitypes.ConvertWindow{Days: w.Days, Start: w.Start, End: w.End}
	}
	return &out
}
