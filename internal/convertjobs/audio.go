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
