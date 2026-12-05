// Package radio proxies internet radio streams. A station URL is typed in by
// a user, so the proxy must never become a way to reach the server's own
// network: connections to private, loopback and link-local addresses are
// refused at connect time, after DNS, so a hostname that resolves inward and
// a redirect that points inward are caught as well as a literal address.
package radio

import (
	"errors"
	"fmt"
	"net"
	"net/netip"
	"net/url"
	"strings"
	"syscall"
	"time"
)

// ErrBlocked is returned when a station points at an address that is off limits.
var ErrBlocked = errors.New("radio: address is not allowed")

// maxURLLen bounds a station URL.
const maxURLLen = 2000

// extraBlocked are ranges the standard predicates miss: "this network",
// carrier-grade NAT, IETF protocol assignments, benchmarking, reserved and
// broadcast space.
var extraBlocked = []netip.Prefix{
	netip.MustParsePrefix("0.0.0.0/8"),
	netip.MustParsePrefix("100.64.0.0/10"),
	netip.MustParsePrefix("192.0.0.0/24"),
	netip.MustParsePrefix("198.18.0.0/15"),
	netip.MustParsePrefix("240.0.0.0/4"),
	netip.MustParsePrefix("64:ff9b::/96"),
	netip.MustParsePrefix("fec0::/10"),
}

// Blocked reports whether ip is an address a station must not reach.
func Blocked(ip netip.Addr) bool {
	ip = ip.Unmap()
	if !ip.IsValid() || ip.IsLoopback() || ip.IsPrivate() || ip.IsUnspecified() || ip.IsMulticast() ||
		ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() || ip.IsInterfaceLocalMulticast() {
		return true
	}
	for _, p := range extraBlocked {
		if p.Contains(ip) {
			return true
		}
	}
	return false
}

// ValidateURL accepts only plain http and https station URLs with a host.
// Where the host points is checked later, when the connection is made.
func ValidateURL(raw string) error {
	if len(raw) == 0 || len(raw) > maxURLLen {
		return fmt.Errorf("stream URL must be 1 to %d characters", maxURLLen)
	}
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" || u.Hostname() == "" {
		return errors.New("stream URL is not a valid address")
	}
	if s := strings.ToLower(u.Scheme); s != "http" && s != "https" {
		return errors.New("stream URL must start with http:// or https://")
	}
	if u.User != nil {
		return errors.New("stream URL must not contain a username or password")
	}
	return nil
}

// dialer returns a dialer that refuses blocked addresses, unless allowPrivate
// says an admin has permitted them (for a station on the home network).
func dialer(allowPrivate func() bool) *net.Dialer {
	return &net.Dialer{
		Timeout: 10 * time.Second,
		Control: func(_, address string, _ syscall.RawConn) error {
			host, _, err := net.SplitHostPort(address)
			if err != nil {
				return err
			}
			ip, err := netip.ParseAddr(host)
			if err != nil || (Blocked(ip) && !allowPrivate()) {
				return ErrBlocked
			}
			return nil
		},
	}
}
