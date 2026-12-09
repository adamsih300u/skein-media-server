package userlook

import "testing"

func TestCaptionStyleDefaultsWhenUnset(t *testing.T) {
	if got := Parse([]byte(`{}`)).CaptionStyle(); got != DefaultCaptions {
		t.Errorf("got %+v, want defaults", got)
	}
}

func TestCaptionStyleKeepsZeroPosition(t *testing.T) {
	l := Parse([]byte(`{"captions":{"position":0,"size":"large","background":"box","color":"yellow"}}`))
	if got := l.CaptionStyle(); got.Position != 0 || got.Size != "large" {
		t.Errorf("got %+v", got)
	}
}

func TestCaptionsValidateRejectsOutOfRange(t *testing.T) {
	bad := []Captions{
		{Position: 41, Size: "small", Background: "none", Color: "white"},
		{Position: 5, Size: "huge", Background: "none", Color: "white"},
		{Position: 5, Size: "small", Background: "glow", Color: "white"},
		{Position: 5, Size: "small", Background: "none", Color: "pink"},
	}
	for _, c := range bad {
		if c.Validate() == nil {
			t.Errorf("%+v accepted", c)
		}
	}
	if err := DefaultCaptions.Validate(); err != nil {
		t.Errorf("defaults rejected: %v", err)
	}
}
