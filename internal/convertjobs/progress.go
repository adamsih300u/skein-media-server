package convertjobs

import "sync/atomic"

// progress is the last fraction a machine reported. The heartbeat saves it.
type progress struct{ bits atomic.Uint32 }

func newProgress() *progress { return &progress{} }

func (p *progress) set(f float64) { p.bits.Store(uint32(f * 1_000_000)) }

func (p *progress) get() float32 { return float32(p.bits.Load()) / 1_000_000 }
