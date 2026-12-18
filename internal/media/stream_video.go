package media

// HDR is true for a PQ (HDR10, HDR10+, Dolby Vision base) or HLG stream.
func (s Stream) HDR() bool {
	return s.ColorTrans == "smpte2084" || s.ColorTrans == "arib-std-b67"
}

// Interlaced is true when ffprobe reports a field order other than
// progressive.
func (s Stream) Interlaced() bool {
	switch s.FieldOrder {
	case "tt", "bb", "tb", "bt":
		return true
	}
	return false
}
