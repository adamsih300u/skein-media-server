package convertjobs

import (
	"encoding/json"

	"github.com/adamsih300u/skein/internal/convert"
)

// audioJSON is the profile's audio settings as stored.
func audioJSON(p convert.Profile) []byte {
	b, err := json.Marshal(p.Audio)
	if err != nil {
		return []byte("{}")
	}
	return b
}

// audioFrom reads the stored settings. A row that does not parse copies audio.
func audioFrom(b []byte) convert.Audio {
	var a convert.Audio
	if err := json.Unmarshal(b, &a); err != nil {
		return convert.Audio{}
	}
	return a
}

// scheduleJSON is the profile's schedule as stored.
func scheduleJSON(p convert.Profile) []byte {
	if len(p.Schedule) == 0 {
		return []byte("[]")
	}
	b, err := json.Marshal(p.Schedule)
	if err != nil {
		return []byte("[]")
	}
	return b
}

// scheduleFrom reads a stored schedule. One that does not parse is empty.
func scheduleFrom(b []byte) []convert.Window {
	var w []convert.Window
	if err := json.Unmarshal(b, &w); err != nil {
		return nil
	}
	return w
}
