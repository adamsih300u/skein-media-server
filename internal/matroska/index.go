package matroska

const (
	idTrack       = 0xAE
	idTrackNum    = 0xD7
	idTrackType   = 0x83
	idCodec       = 0x86
	idEncodings   = 0x6D80
	idCuePoint    = 0xBB
	idCueTime     = 0xB3
	idCuePos      = 0xB7
	idCueTrack    = 0xF7
	idCueCluster  = 0xF1
	idCueRelative = 0xF0
	idCueDuration = 0xB2
)

// Track types.
const (
	VideoTrack    = 1
	SubtitleTrack = 17
)

// Track is one TrackEntry.
type Track struct {
	Number, Type uint64
	Codec        string
	Encoded      bool // blocks are compressed or otherwise transformed
}

// Cue points at one block of one track.
type Cue struct {
	Track    uint64
	Time     uint64 // in ticks
	Duration uint64 // in ticks, 0 when the index leaves it out
	Cluster  int64  // from the segment's data start
	Relative int64  // from the cluster's data start, -1 when unknown
}

func tracks(b []byte) (out []Track) {
	children(b, func(id uint32, entry []byte) {
		if id != idTrack {
			return
		}
		var t Track
		children(entry, func(id uint32, v []byte) {
			switch id {
			case idTrackNum:
				t.Number = uintOf(v)
			case idTrackType:
				t.Type = uintOf(v)
			case idCodec:
				t.Codec = string(v)
			case idEncodings:
				t.Encoded = true
			}
		})
		out = append(out, t)
	})
	return out
}

func cues(b []byte) (out []Cue) {
	children(b, func(id uint32, point []byte) {
		if id != idCuePoint {
			return
		}
		var at uint64
		var here []Cue
		children(point, func(id uint32, v []byte) {
			switch id {
			case idCueTime:
				at = uintOf(v)
			case idCuePos:
				here = append(here, cuePosition(v))
			}
		})
		for _, c := range here {
			c.Time = at
			out = append(out, c)
		}
	})
	return out
}

func cuePosition(b []byte) Cue {
	c := Cue{Relative: -1}
	children(b, func(id uint32, v []byte) {
		switch id {
		case idCueTrack:
			c.Track = uintOf(v)
		case idCueCluster:
			c.Cluster = int64(uintOf(v))
		case idCueRelative:
			c.Relative = int64(uintOf(v))
		case idCueDuration:
			c.Duration = uintOf(v)
		}
	})
	return c
}
