// Package netpolicy decides who is on the local network and how much a
// stream to anyone else may use (ADR 0013).
package netpolicy

import (
	"errors"
	"fmt"
	"net/netip"
	"strings"
)

// ErrInvalid marks settings the caller must fix.
var ErrInvalid = errors.New("invalid network settings")

// The range of a remote limit, when there is one, and of the network list.
const (
	minKbps     = 700
	maxKbps     = 200_000
	maxNetworks = 64
)

// Settings is the admin's definition of home and the limit away from it.
type Settings struct {
	LocalNetworks []string `json:"localNetworks"` // CIDRs
	RemoteMaxKbps int      `json:"remoteMaxKbps"` // per stream, 0 for none
}

// Defaults count private and link-local addresses as local and limit nothing.
func Defaults() Settings {
	return Settings{LocalNetworks: []string{
		"10.0.0.0/8", "172.16.0.0/12", "192.168.0.0/16", "169.254.0.0/16", "fc00::/7", "fe80::/10",
	}}
}

// Normalize checks s and returns it with every network in CIDR form. An
// empty list means the default one.
func (s Settings) Normalize() (Settings, error) {
	if s.RemoteMaxKbps != 0 && (s.RemoteMaxKbps < minKbps || s.RemoteMaxKbps > maxKbps) {
		return Settings{}, fmt.Errorf("%w: the remote limit must be 0 (none) or between %d and %d kbps", ErrInvalid, minKbps, maxKbps)
	}
	if len(s.LocalNetworks) > maxNetworks {
		return Settings{}, fmt.Errorf("%w: at most %d networks", ErrInvalid, maxNetworks)
	}
	out := Settings{RemoteMaxKbps: s.RemoteMaxKbps}
	for _, n := range s.LocalNetworks {
		if n = strings.TrimSpace(n); n == "" {
			continue
		}
		p, err := parseNetwork(n)
		if err != nil {
			return Settings{}, fmt.Errorf("%w: %q is not an address or network like 192.168.1.0/24", ErrInvalid, n)
		}
		out.LocalNetworks = append(out.LocalNetworks, p.String())
	}
	if len(out.LocalNetworks) == 0 {
		out.LocalNetworks = Defaults().LocalNetworks
	}
	return out, nil
}

func parseNetwork(s string) (netip.Prefix, error) {
	if !strings.Contains(s, "/") {
		a, err := netip.ParseAddr(s)
		if err != nil {
			return netip.Prefix{}, err
		}
		return netip.PrefixFrom(a.Unmap(), a.Unmap().BitLen()), nil
	}
	p, err := netip.ParsePrefix(s)
	return p.Masked(), err
}

// IsLocal reports whether address is loopback or in a local network. An
// address that cannot be read is not local.
func (s Settings) IsLocal(address string) bool {
	a, err := netip.ParseAddr(address)
	if err != nil {
		return false
	}
	a = a.Unmap().WithZone("")
	if a.IsLoopback() {
		return true
	}
	for _, n := range s.LocalNetworks {
		if p, err := parseNetwork(n); err == nil && p.Contains(a) {
			return true
		}
	}
	return false
}
