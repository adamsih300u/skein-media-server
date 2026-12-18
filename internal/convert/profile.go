// Package convert holds the rules of conversion profiles (ADR 0074): what a
// profile asks for, whether a file already matches it, what the output file
// is called and which ffmpeg arguments produce it. It has no database and
// runs no process, so the server and the workers share it.
package convert

import (
	"errors"
	"fmt"
	"strings"
)

// VideoMode says how a profile treats the video stream.
type VideoMode string

const (
	Copy VideoMode = "copy" // remux only
	CRF  VideoMode = "crf"  // encode at a constant rate factor
	VMAF VideoMode = "vmaf" // encode at the lowest CRF that meets a VMAF score
)

// Codec is a target video codec.
type Codec string

const (
	H264 Codec = "h264"
	H265 Codec = "h265"
	AV1  Codec = "av1"
)

// Output says where the converted file goes.
type Output string

const (
	Replace  Output = "replace" // swap the original after the check passes
	KeepBoth Output = "both"    // write next to the original
)

// Profile is a named set of conversion choices.
type Profile struct {
	ID           string    `json:"id"`
	Name         string    `json:"name"`
	Mode         VideoMode `json:"mode"`
	Codec        Codec     `json:"codec,omitempty"`
	CRF          int       `json:"crf,omitempty"`
	VMAF         float64   `json:"vmaf,omitempty"`
	Languages    []string  `json:"languages,omitempty"` // empty keeps every audio and subtitle stream
	Output       Output    `json:"output"`
	SoftwareOnly bool      `json:"softwareOnly"`
	// SourceCodecs limits conversion to files whose video codec is listed
	// (ADR 0081). Empty converts any codec.
	SourceCodecs []string `json:"sourceCodecs,omitempty"`
	// MaxHeight scales video down to this many lines. 0 keeps the size. A
	// smaller source is never scaled up (ADR 0083).
	MaxHeight int `json:"maxHeight,omitempty"`
	// MinSavingPercent is the least the result must shrink, in percent of the
	// original. A larger result is deleted and the job fails. 0 accepts any
	// size (ADR 0085).
	MinSavingPercent int `json:"minSavingPercent,omitempty"`
	// Schedule lists when the profile may start work. Empty means always.
	Schedule []Window `json:"schedule,omitempty"`
	// Audio says how audio tracks are encoded and which are dropped.
	Audio Audio `json:"audio"`
	// Source tunes the encoder for film grain or animation. Empty is
	// Standard (ADR 0088).
	Source SourceType `json:"source,omitempty"`
	// HDR lets the profile convert HDR files, in software and keeping their
	// colour data. Without it they are skipped (ADR 0088).
	HDR bool `json:"hdr,omitempty"`
}

// Validate reports the first problem with p, worded for the admin.
func (p Profile) Validate() error {
	if strings.TrimSpace(p.Name) == "" {
		return errors.New("the profile needs a name")
	}
	if err := validSources(p.SourceCodecs); err != nil {
		return err
	}
	if err := p.validSchedule(); err != nil {
		return err
	}
	if err := p.Audio.validate(); err != nil {
		return err
	}
	if err := p.validHeight(); err != nil {
		return err
	}
	if err := p.validSource(); err != nil {
		return err
	}
	if p.MinSavingPercent < 0 || p.MinSavingPercent > 90 {
		return errors.New("the minimum saving is a number from 0 to 90")
	}
	switch p.Output {
	case Replace, KeepBoth:
	default:
		return errors.New("choose Replace the original or Keep both")
	}
	switch p.Mode {
	case Copy:
		return nil
	case CRF:
		if p.CRF < 0 || p.CRF > 51 {
			return errors.New("CRF is a number from 0 to 51")
		}
	case VMAF:
		if p.VMAF < 80 || p.VMAF > 99 {
			return errors.New("the VMAF target is a number from 80 to 99")
		}
	default:
		return fmt.Errorf("unknown video mode %q", p.Mode)
	}
	switch p.Codec {
	case H264, H265, AV1:
		return nil
	}
	return fmt.Errorf("unknown codec %q", p.Codec)
}

// Encodes is true when the profile re-encodes video.
func (p Profile) Encodes() bool { return p.Mode == CRF || p.Mode == VMAF }

// keeps reports whether a stream language passes the profile's filter. A
// stream with no language is kept, because dropping it could drop the only
// track.
func (p Profile) keeps(lang string) bool {
	if len(p.Languages) == 0 || lang == "" || lang == "und" {
		return true
	}
	for _, l := range p.Languages {
		if strings.EqualFold(l, lang) {
			return true
		}
	}
	return false
}

// validHeight checks the resolution cap: a known size, on a profile that
// encodes video.
func (p Profile) validHeight() error {
	switch p.MaxHeight {
	case 0:
		return nil
	case 1080, 720, 480:
		if !p.Encodes() {
			return errors.New("a resolution limit needs an encoding method: copy cannot resize")
		}
		return nil
	}
	return errors.New("the resolution limit is Keep, 1080p, 720p or 480p")
}
