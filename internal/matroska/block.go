package matroska

const (
	idBlockGroup    = 0xA0
	idBlock         = 0xA1
	idSimpleBlock   = 0xA3
	idBlockDuration = 0x9B
)

// Block reads the one block a cue points at: its payload, and its duration in
// ticks (0 when neither the block nor the cue says).
func (f *File) Block(c Cue) (data []byte, duration uint64, err error) {
	if c.Relative < 0 {
		return nil, 0, ErrNoIndex
	}
	cluster, err := Header(f.r, f.segment+c.Cluster)
	if err != nil || cluster.ID != idCluster {
		return nil, 0, ErrNoIndex
	}
	e, err := Header(f.r, cluster.Start+c.Relative)
	if err != nil || (e.ID != idBlockGroup && e.ID != idSimpleBlock) {
		return nil, 0, ErrNoIndex
	}
	raw, err := Body(f.r, e)
	if err != nil {
		return nil, 0, err
	}
	duration = c.Duration
	if e.ID == idBlockGroup {
		group := raw
		raw = nil
		children(group, func(id uint32, v []byte) {
			switch id {
			case idBlock:
				raw = v
			case idBlockDuration:
				duration = uintOf(v)
			}
		})
	}
	// Track number, 16-bit time offset, flags, payload. Laced blocks (several
	// frames in one) are not used for subtitles.
	track, n := vint(raw, false)
	if n == 0 || len(raw) < n+3 || track != c.Track || raw[n+2]&0x06 != 0 {
		return nil, 0, ErrNoIndex
	}
	return raw[n+3:], duration, nil
}
