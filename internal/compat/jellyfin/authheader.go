package jellyfin

import (
	"net/http"
	"strings"

	"github.com/adamsih300u/skein/internal/auth"
)

// clientAuth is what a Jellyfin client says about itself and its token.
type clientAuth struct {
	Device auth.Device
	Token  string
}

// readClientAuth collects the token and device from every place Jellyfin
// clients put them: the MediaBrowser scheme in Authorization or
// X-Emby-Authorization, the X-Emby-Token / X-MediaBrowser-Token headers,
// or the api_key / ApiKey query parameter.
func readClientAuth(r *http.Request) clientAuth {
	var ca clientAuth
	for _, h := range []string{"Authorization", "X-Emby-Authorization"} {
		if fields, ok := parseMediaBrowser(r.Header.Get(h)); ok {
			ca.Device = auth.Device{
				ID: fields["deviceid"], Name: fields["device"],
				Client: fields["client"], Version: fields["version"],
			}
			ca.Token = fields["token"]
			break
		}
	}
	for _, h := range []string{"X-Emby-Token", "X-MediaBrowser-Token"} {
		if ca.Token == "" {
			ca.Token = r.Header.Get(h)
		}
	}
	if ca.Token == "" {
		q := r.URL.Query()
		ca.Token = firstNonEmpty(q.Get("api_key"), q.Get("ApiKey"), q.Get("apiKey"))
	}
	return ca
}

// parseMediaBrowser parses `MediaBrowser Client="x", Device="y", Token="z"`.
// Keys are lowercased; values are unquoted.
func parseMediaBrowser(h string) (map[string]string, bool) {
	scheme, rest, ok := strings.Cut(strings.TrimSpace(h), " ")
	if !ok || !(strings.EqualFold(scheme, "MediaBrowser") || strings.EqualFold(scheme, "Emby")) {
		return nil, false
	}
	out := map[string]string{}
	for _, part := range splitParams(rest) {
		k, v, ok := strings.Cut(part, "=")
		if !ok {
			continue
		}
		out[strings.ToLower(strings.TrimSpace(k))] = strings.Trim(strings.TrimSpace(v), `"`)
	}
	return out, true
}

// splitParams splits on commas outside double quotes, since device names
// may legitimately contain commas.
func splitParams(s string) []string {
	var parts []string
	var b strings.Builder
	quoted := false
	for _, c := range s {
		switch {
		case c == '"':
			quoted = !quoted
			b.WriteRune(c)
		case c == ',' && !quoted:
			parts = append(parts, b.String())
			b.Reset()
		default:
			b.WriteRune(c)
		}
	}
	return append(parts, b.String())
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if v != "" {
			return v
		}
	}
	return ""
}
