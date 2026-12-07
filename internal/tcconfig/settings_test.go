package tcconfig

import (
	"errors"
	"testing"
	"time"
)

func TestDefaultsAreValidWhateverTheEnvironmentSays(t *testing.T) {
	for _, d := range []Settings{
		Defaults(2*time.Minute, Auto),
		Defaults(time.Second, "no_such_encoder"),
		Defaults(24*time.Hour, "h264_rkmpp"),
	} {
		if err := d.Validate(); err != nil {
			t.Errorf("%+v: %v", d, err)
		}
	}
}

func TestOutOfRangeSettingsAreRefused(t *testing.T) {
	for name, change := range map[string]func(*Settings){
		"ahead":   func(s *Settings) { s.AheadSeconds = 1 },
		"stream":  func(s *Settings) { s.StreamLimitMB = 1 },
		"scratch": func(s *Settings) { s.ScratchLimitMB = 100 },
		"encoder": func(s *Settings) { s.Encoder = "-i /etc/passwd" },
	} {
		s := Defaults(2*time.Minute, Auto)
		change(&s)
		if err := s.Validate(); !errors.Is(err, ErrInvalid) {
			t.Errorf("%s: %v", name, err)
		}
	}
}
