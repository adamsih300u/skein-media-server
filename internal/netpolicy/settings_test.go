package netpolicy

import (
	"errors"
	"testing"
)

func TestIsLocal(t *testing.T) {
	s := Defaults()
	for addr, want := range map[string]bool{
		"127.0.0.1": true, "::1": true, "192.168.80.20": true, "10.1.2.3": true,
		"::ffff:192.168.1.5": true, "fe80::1%eth0": true,
		"8.8.8.8": false, "100.64.0.1": false, "2001:db8::1": false, "": false,
	} {
		if got := s.IsLocal(addr); got != want {
			t.Errorf("IsLocal(%q) = %v, want %v", addr, got, want)
		}
	}
}

func TestNormalize(t *testing.T) {
	got, err := Settings{LocalNetworks: []string{" 192.168.1.9/24 ", "", "10.0.0.5"}, RemoteMaxKbps: 8000}.Normalize()
	if err != nil || len(got.LocalNetworks) != 2 || got.LocalNetworks[0] != "192.168.1.0/24" || got.LocalNetworks[1] != "10.0.0.5/32" {
		t.Fatalf("got %+v, %v", got, err)
	}
	if got.IsLocal("192.168.80.1") {
		t.Error("a narrowed list must not keep the default ranges")
	}
	if got, _ := (Settings{}).Normalize(); len(got.LocalNetworks) == 0 {
		t.Error("an empty list should mean the defaults")
	}
	for _, bad := range []Settings{{LocalNetworks: []string{"home"}}, {RemoteMaxKbps: 100}, {RemoteMaxKbps: -1}} {
		if _, err := bad.Normalize(); !errors.Is(err, ErrInvalid) {
			t.Errorf("%+v: err = %v", bad, err)
		}
	}
}
