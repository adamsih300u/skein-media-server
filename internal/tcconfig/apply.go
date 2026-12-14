package tcconfig

import (
	"context"
	"log/slog"
	"slices"
	"sync/atomic"

	"github.com/adamsih300u/skein/internal/hwenc"
	"github.com/adamsih300u/skein/internal/transcode"
)

// Applier puts the saved settings into force on this pod. Manager and
// Reporter are nil on pods without the transcode role.
type Applier struct {
	Store *Store
	// Fetch replaces Store on a worker with no database: it returns the
	// settings the api process sent last (ADR 0043).
	Fetch    func(context.Context) (Settings, error)
	Manager  *transcode.Manager
	Reporter *hwenc.Reporter

	auto    atomic.Pointer[string] // hardware encoder "auto" resolved to
	current atomic.Pointer[Settings]
}

// Current returns the settings applied last, or the defaults before the
// first load. It reads no database, so callers may ask often.
func (a *Applier) Current() Settings {
	if s := a.current.Load(); s != nil {
		return *s
	}
	return Settings{BackgroundJobs: 1}
}

// Start applies the settings, then again once the hardware probe (which runs
// real encodes) has settled what "auto" means.
func (a *Applier) Start(ctx context.Context) {
	a.Refresh(ctx)
	r, err := a.Reporter.Get(ctx)
	if err != nil {
		slog.Warn("encoder probe failed, auto means software", "err", err)
		return
	}
	if name := r.Pick("h264"); transcode.Supported(name) {
		a.auto.Store(&name)
		a.Refresh(ctx)
	}
}

// Refresh applies the saved settings. On error the previous ones stay.
func (a *Applier) Refresh(ctx context.Context) {
	get := a.Fetch
	if get == nil {
		get = a.Store.Get
	}
	s, err := get(ctx)
	if err != nil {
		slog.Warn("transcode settings", "err", err)
		return
	}
	a.current.Store(&s)
	if a.Manager == nil {
		return
	}
	a.Manager.SetLimits(s.Limits())
	name := a.resolve(s.Encoder)
	if name == a.Manager.Encoder() {
		return
	}
	if a.Manager.UseEncoder(name) {
		slog.Info("video encoder", "encoder", name, "setting", s.Encoder)
	}
}

func (a *Applier) resolve(setting string) string {
	switch setting {
	case Software:
		return transcode.Software
	case Auto:
		if p := a.auto.Load(); p != nil {
			return *p
		}
		return transcode.Software
	}
	return setting
}

// Choices are the encoder settings worth offering: auto, software and the
// hardware encoders that passed their test, plus the one already saved.
func (a *Applier) Choices(ctx context.Context, saved string) []string {
	out := []string{Auto, Software}
	if a.Reporter != nil {
		if r, err := a.Reporter.Get(ctx); err == nil {
			for _, c := range r.Codecs {
				for _, e := range c.Encoders {
					if c.Codec == "h264" && e.Hardware() && e.Status == hwenc.Ready && transcode.Supported(e.Name) {
						out = append(out, e.Name)
					}
				}
			}
		}
	}
	if !slices.Contains(out, saved) {
		out = append(out, saved)
	}
	return out
}
