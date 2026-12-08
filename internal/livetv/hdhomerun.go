package livetv

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
)

// An HDHomeRun describes itself and its channels as JSON over HTTP.
type hdhrDiscover struct {
	TunerCount int    `json:"TunerCount"`
	LineupURL  string `json:"LineupURL"`
}

type hdhrEntry struct {
	GuideNumber string `json:"GuideNumber"`
	GuideName   string `json:"GuideName"`
	URL         string `json:"URL"`
	VideoCodec  string `json:"VideoCodec"`
	DRM         int    `json:"DRM"`
}

var hdhrCodecs = map[string]string{"H264": "h264", "MPEG2": "mpeg2video", "HEVC": "hevc"}

// hdhrBase accepts "192.168.1.20" or a full address.
func hdhrBase(address string) string {
	address = strings.TrimRight(strings.TrimSpace(address), "/")
	if !strings.Contains(address, "://") {
		address = "http://" + address
	}
	return address
}

// HDHomeRunLineup asks a tuner box for its channels and tuner count.
func (f *Fetcher) HDHomeRunLineup(ctx context.Context, address string) ([]Channel, int, error) {
	base := hdhrBase(address)
	var d hdhrDiscover
	if err := f.json(ctx, base+"/discover.json", &d); err != nil {
		return nil, 0, fmt.Errorf("no HDHomeRun answered there: %w", err)
	}
	lineup := d.LineupURL
	if lineup == "" {
		lineup = base + "/lineup.json"
	}
	var entries []hdhrEntry
	if err := f.json(ctx, lineup, &entries); err != nil {
		return nil, 0, err
	}
	var out []Channel
	for _, e := range entries {
		// Copy-protected channels cannot be converted.
		if e.DRM == 1 || e.GuideNumber == "" || !streamAllowed(e.URL) {
			continue
		}
		out = append(out, Channel{Key: e.GuideNumber, Number: e.GuideNumber, Name: firstOf(e.GuideName, e.GuideNumber),
			URL: e.URL, VideoCodec: hdhrCodecs[e.VideoCodec]})
	}
	if len(out) == 0 {
		return nil, 0, errors.New("the tuner has no channels yet; run its channel scan first")
	}
	return out, d.TunerCount, nil
}

func (f *Fetcher) json(ctx context.Context, address string, into any) error {
	body, err := f.Open(ctx, address)
	if err != nil {
		return err
	}
	defer body.Close()
	return json.NewDecoder(body).Decode(into)
}
