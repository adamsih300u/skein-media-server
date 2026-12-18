package convert

import (
	"errors"

	"github.com/adamsih300u/skein/internal/media"
)

// SourceType tells the encoder what kind of picture a profile converts
// (ADR 0088).
type SourceType string

const (
	Standard  SourceType = "standard"
	FilmGrain SourceType = "grain"
	Animation SourceType = "animation"
)

// grainLevel is SVT-AV1's film-grain denoise and synthesis strength.
const grainLevel = "8"

// validSource checks the source type and the HDR setting against the method
// and codec.
func (p Profile) validSource() error {
	switch p.Source {
	case "", Standard, Animation:
	case FilmGrain:
		if p.Encodes() && p.Codec == AV1 && p.Mode != CRF {
			return errors.New("AV1 film grain needs CRF: VMAF scores the redrawn grain as damage")
		}
	default:
		return errors.New("the source type is Standard, Film grain or Animation")
	}
	if p.Source != "" && p.Source != Standard && !p.Encodes() {
		return errors.New("a source type needs an encoding method: copy does not encode")
	}
	if !p.HDR {
		return nil
	}
	if p.Mode != CRF {
		return errors.New("Convert HDR needs CRF: VMAF scores are not valid for HDR video")
	}
	if p.Codec != H265 && p.Codec != AV1 {
		return errors.New("Convert HDR needs H.265 or AV1: H.264 cannot keep HDR")
	}
	return nil
}

// software says why a file must use a software encoder, or "" when hardware
// may encode it.
func (p Profile) software(v media.Stream) string {
	switch {
	case p.SoftwareOnly:
		return "the profile is software only"
	case p.Source == FilmGrain:
		return "film grain needs a software encoder"
	case v.HDR():
		return "HDR needs a software encoder"
	}
	return ""
}

// tune returns the encoder flags for the profile's source type.
func (p Profile) tune(enc Encoder) []string {
	switch {
	case enc.Hardware:
		return nil
	case enc.Name == "libsvtav1" && p.Source == FilmGrain:
		return []string{"-svtav1-params", "film-grain=" + grainLevel}
	case enc.Name == "libsvtav1":
		return nil
	case p.Source == FilmGrain:
		return []string{"-tune", "grain"}
	case p.Source == Animation:
		return []string{"-tune", "animation"}
	}
	return nil
}

// CheckSource refuses a file the profile must not convert: HDR on a profile
// without Convert HDR, and any Dolby Vision file.
func CheckSource(p Profile, v media.Stream) error {
	switch {
	case v.DolbyVision:
		return errors.New("the file has Dolby Vision, which a re-encode loses: the original is unchanged")
	case v.HDR() && !p.HDR && p.Encodes():
		return errors.New("the file is HDR and the profile does not convert HDR: turn on Convert HDR in a CRF profile")
	}
	return nil
}

// deinterlace is the filter for an interlaced stream: bwdif on the frames
// marked interlaced, one frame out for each frame in.
const deinterlace = "bwdif=mode=send_frame:parity=auto:deint=interlaced"
