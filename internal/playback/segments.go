package playback

// Segments is the container of the pieces an HLS stream is cut into.
type Segments string

const (
	// FMP4 is fragmented MP4: the default, and the only one that carries every
	// codec a browser or an Apple player takes.
	FMP4 Segments = "fmp4"
	// MPEGTS is MPEG transport stream: what a Roku plays with sound.
	MPEGTS Segments = "mpegts"
)

// segmentsFor is the segment container for a client that asked for want. An
// empty or unknown value gets FMP4.
func segmentsFor(want Segments) Segments {
	if want == MPEGTS {
		return MPEGTS
	}
	return FMP4
}
