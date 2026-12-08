package livetv

import (
	"net/netip"
	"net/url"
	"strconv"
	"strings"

	"github.com/adamsih300u/skein/internal/netguard"
)

// streamSchemes are the network protocols a channel address may use.
var streamSchemes = map[string]bool{"http": true, "https": true, "rtsp": true, "rtp": true, "udp": true}

// streamAllowed vets a channel or logo address from a playlist, which is
// third-party content: network schemes only, and never this machine or a
// link-local service. The home network is where tuners live, so it is fine.
func streamAllowed(raw string) bool {
	u, err := url.Parse(raw)
	if err != nil || !streamSchemes[strings.ToLower(u.Scheme)] {
		return false
	}
	if u.Scheme == "udp" || u.Scheme == "rtp" {
		return true // multicast listen addresses, such as udp://@239.0.0.1:1234
	}
	host := strings.ToLower(strings.TrimSuffix(u.Hostname(), "."))
	if host == "" || host == "localhost" || strings.HasSuffix(host, ".localhost") {
		return false
	}
	ip, err := netip.ParseAddr(host)
	return err != nil || !netguard.SameHost(ip)
}

// uniqueKey keeps keys distinct when a playlist repeats a name or id.
func uniqueKey(seen map[string]int, key string) string {
	seen[key]++
	if n := seen[key]; n > 1 {
		return key + "#" + strconv.Itoa(n)
	}
	return key
}
