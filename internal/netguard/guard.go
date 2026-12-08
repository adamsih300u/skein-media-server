// Package netguard keeps outbound fetches of user-supplied URLs (radio
// stations, podcast feeds and their audio) from reaching the server's own
// network: connections to private, loopback and link-local addresses are
// refused at connect time, after DNS, so a hostname that resolves inward and
// a redirect that points inward are caught as well as a literal address.
package netguard

import (
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"strings"
	"syscall"
	"time"
)

// ErrBlocked is returned when a URL points at an address that is off limits.
var ErrBlocked = errors.New("address is not allowed")

// maxURLLen bounds a user-supplied URL.
const maxURLLen = 2000

// MaxRedirects bounds the redirects a guarded client follows.
const MaxRedirects = 5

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

// Blocked reports whether ip is an address a user-supplied URL must not reach.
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

// ValidateURL accepts only plain http and https URLs with a host. Where the
// host points is checked later, when the connection is made.
func ValidateURL(raw string) error {
	if len(raw) == 0 || len(raw) > maxURLLen {
		return fmt.Errorf("URL must be 1 to %d characters", maxURLLen)
	}
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" || u.Hostname() == "" {
		return errors.New("URL is not a valid address")
	}
	if s := strings.ToLower(u.Scheme); s != "http" && s != "https" {
		return errors.New("URL must start with http:// or https://")
	}
	if u.User != nil {
		return errors.New("URL must not contain a username or password")
	}
	return nil
}

// Dialer returns a dialer that refuses blocked addresses, unless allowPrivate
// says an admin has permitted them (for a source on the home network).
func Dialer(allowPrivate func() bool) *net.Dialer {
	return dialer(func(ip netip.Addr) bool { return Blocked(ip) && !allowPrivate() })
}

// SameHost reports whether ip is this machine or a link-local service.
func SameHost(ip netip.Addr) bool {
	ip = ip.Unmap()
	return ip.IsLoopback() || ip.IsLinkLocalUnicast() || ip.IsUnspecified()
}

// LANDialer reaches the home network, where tuners and guide servers live,
// but never SameHost addresses.
func LANDialer() *net.Dialer { return dialer(SameHost) }

func dialer(refuse func(netip.Addr) bool) *net.Dialer {
	return &net.Dialer{
		Timeout: 10 * time.Second,
		Control: func(_, address string, _ syscall.RawConn) error {
			host, _, err := net.SplitHostPort(address)
			if err != nil {
				return err
			}
			ip, err := netip.ParseAddr(host)
			if err != nil || refuse(ip) {
				return ErrBlocked
			}
			return nil
		},
	}
}

// NewClient returns an HTTP client that only reaches permitted addresses.
// Redirects are limited and each target is validated. It has no overall
// timeout, so a long download is bounded by the caller's context.
func NewClient(allowPrivate func() bool) *http.Client {
	tr := &http.Transport{
		DialContext:           Dialer(allowPrivate).DialContext,
		Proxy:                 nil, // a proxy in the environment would sidestep the address check
		TLSHandshakeTimeout:   10 * time.Second,
		ResponseHeaderTimeout: 15 * time.Second,
	}
	return &http.Client{Transport: tr, CheckRedirect: func(req *http.Request, via []*http.Request) error {
		if len(via) >= MaxRedirects {
			return errors.New("too many redirects")
		}
		return ValidateURL(req.URL.String())
	}}
}
