package main

import (
	"context"
	"log/slog"

	"github.com/adamsih300u/skein/internal/hwenc"
	"github.com/adamsih300u/skein/internal/transcode"
)

// chooseEncoder picks the H.264 encoder new transcodes use and logs why.
// "software" keeps libx264; a name is used as given; "auto" waits for the
// hardware probe and takes the first encoder that passed its test encode.
func chooseEncoder(ctx context.Context, tc *transcode.Manager, rep *hwenc.Reporter, setting string) {
	name := setting
	switch setting {
	case "software":
		slog.Info("video encoder", "encoder", tc.Encoder(), "why", "set to software")
		return
	case "auto":
		r, err := rep.Get(ctx)
		if err != nil {
			slog.Warn("encoder probe failed, using software", "err", err)
			return
		}
		if name = r.Pick("h264"); name == "" {
			slog.Info("video encoder", "encoder", tc.Encoder(), "why", "no hardware encoder passed its test")
			return
		}
	}
	if !tc.UseEncoder(name) {
		slog.Warn("video encoder not supported, using software", "wanted", name)
		return
	}
	slog.Info("video encoder", "encoder", name, "why", setting)
}
