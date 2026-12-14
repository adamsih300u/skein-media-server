package main

import (
	"context"

	"github.com/adamsih300u/skein/internal/hwenc"
)

// readyHardware lists the hardware encoders whose test encode worked on this
// machine, for the conversion engine. It reads the cached report and says
// nothing when the probe fails, so a job falls back to software.
func readyHardware(r *hwenc.Reporter) func(context.Context) []string {
	return func(ctx context.Context) []string {
		rep, err := r.Get(ctx)
		if err != nil {
			return nil
		}
		return rep.Ready()
	}
}
