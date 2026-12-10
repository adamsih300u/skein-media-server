package transcode

import "github.com/adamsih300u/skein/internal/playback"

// Placer is an Engine that knows which node holds a session. The cluster
// router is one; a plain Manager is not.
type Placer interface {
	Place(session string) (playback.Placement, bool)
}

// PlaceOf says where e runs a session. An engine that cannot say runs it in
// this process, with the encoder this process uses.
func PlaceOf(e Engine, session, localEncoder string) playback.Placement {
	if p, ok := e.(Placer); ok {
		if at, ok := p.Place(session); ok {
			return at
		}
	}
	return playback.Placement{Node: playback.ThisServer, Encoder: localEncoder}
}
