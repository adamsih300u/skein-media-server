package cluster

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/adamsih300u/skein/internal/tcconfig"
)

// maxSessionsCap is the highest per-worker session cap an admin can set.
const maxSessionsCap = 64

// ErrUnknownWorker means no worker has that ID.
var ErrUnknownWorker = errors.New("unknown worker")

// Override is what an admin changes for one worker. A zero field inherits the
// global setting from Admin > Transcode.
type Override struct {
	Encoder      string // "", auto, software or an encoder name
	AheadSeconds int    // 0 inherits
	MaxSessions  int    // 0 inherits the server's live transcode limit
	// BackgroundJobs is how many conversions, intro detections and language
	// listenings run at once here. 0 inherits (ADR 0083).
	BackgroundJobs int
	Disabled       bool // true gets no new videos
}

// Apply returns c with the override laid over it.
func (o Override) Apply(c Config) Config {
	if o.Encoder != "" {
		c.Encoder = o.Encoder
	}
	if o.AheadSeconds > 0 {
		c.AheadSeconds = o.AheadSeconds
	}
	if o.BackgroundJobs > 0 {
		c.BackgroundJobs = o.BackgroundJobs
	}
	if o.MaxSessions > 0 {
		c.LiveTranscodes = o.MaxSessions
	}
	return c
}

// Validate reports the first field out of range.
func (o Override) Validate() error {
	probe := tcconfig.Settings{AheadSeconds: 60, Encoder: tcconfig.Auto}
	if o.Encoder != "" {
		probe.Encoder = o.Encoder
	}
	if o.AheadSeconds != 0 {
		probe.AheadSeconds = o.AheadSeconds
	}
	if err := probe.Validate(); err != nil {
		return err
	}
	if o.MaxSessions < 0 || o.MaxSessions > maxSessionsCap {
		return fmt.Errorf("%w: maxSessions must be between 0 and %d", tcconfig.ErrInvalid, maxSessionsCap)
	}
	if o.BackgroundJobs < 0 || o.BackgroundJobs > tcconfig.MaxBackgroundJobs {
		return fmt.Errorf("%w: backgroundJobs must be between 0 and %d", tcconfig.ErrInvalid, tcconfig.MaxBackgroundJobs)
	}
	return nil
}

// Stored is a worker the server has seen, with its override.
type Stored struct {
	ID     string
	Name   string
	SeenAt time.Time
	KeyID  uuid.UUID // the worker key it last connected with; Nil once revoked
	Override
}

// Overrides keeps per-worker overrides.
type Overrides interface {
	// Touch records a worker that connected with a key, keeping any override it has.
	Touch(ctx context.Context, id, name string, key uuid.UUID) error
	// Get returns a worker's override; a worker with none gets the zero Override.
	Get(ctx context.Context, id string) (Override, error)
	List(ctx context.Context) ([]Stored, error)
	// Save replaces an override; ErrUnknownWorker when the worker was never seen.
	Save(ctx context.Context, id string, o Override) error
	// Delete forgets a worker; ErrUnknownWorker when the worker was never seen.
	Delete(ctx context.Context, id string) error
}
