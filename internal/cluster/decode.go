package cluster

import (
	"github.com/adamsih300u/skein/internal/media"
	"github.com/adamsih300u/skein/internal/playback"
	"github.com/adamsih300u/skein/internal/transcode"
)

// decodeSlack is how many more sessions than the least busy worker a node
// with hardware decode may hold and still be preferred (ADR 0052).
const decodeSlack = 2

// decodes reports whether the worker decodes v in hardware, by its last
// report. A worker with no report yet decodes in software.
func (m *member) decodes(v media.Stream) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.report != nil && len(m.report.DecodeArgs(v)) > 0
}

// decodeStream is the source video a session decodes, or the zero value when
// the plan encodes no video.
func decodeStream(src transcode.Source, plan playback.Plan) media.Stream {
	if plan.Video != playback.Encode {
		return media.Stream{}
	}
	v, _ := src.Streams.First(media.Video)
	return v
}

// preferDecode moves workers that decode v in hardware ahead of the rest,
// when they are within decodeSlack sessions of the least busy target. Order
// inside each group is unchanged. This process has no report, so it never
// moves up.
func preferDecode(ts []target, v media.Stream) []target {
	if v.Codec == "" || len(ts) == 0 {
		return ts
	}
	floor := ts[0].active // ts is sorted by load
	head := make([]target, 0, len(ts))
	rest := make([]target, 0, len(ts))
	for _, t := range ts {
		if t.worker != nil && t.active <= floor+decodeSlack && t.worker.decodes(v) {
			head = append(head, t)
		} else {
			rest = append(rest, t)
		}
	}
	return append(head, rest...)
}
