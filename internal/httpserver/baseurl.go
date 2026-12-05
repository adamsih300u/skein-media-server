package httpserver

import (
	"net/http"
	"strings"
)

// BaseURL is the scheme and host a client used to reach this server, for
// absolute URLs in answers. A reverse proxy's X-Forwarded-Proto is believed
// only to pick http or https.
func BaseURL(r *http.Request) string {
	scheme := "http"
	if r.TLS != nil || strings.EqualFold(r.Header.Get("X-Forwarded-Proto"), "https") {
		scheme = "https"
	}
	return scheme + "://" + r.Host
}
