package httpserver

import (
	"net/http"
	"strings"
)

// webCSP limits the web client to its own origin. Inline styles are allowed
// because Svelte sets style attributes; scripts are never inline. hls.js
// plays through Media Source Extensions, whose video source is a blob: URL,
// and it may run its demuxer in a blob: worker.
const webCSP = "default-src 'self'; img-src 'self' data: blob:; media-src 'self' blob:; worker-src 'self' blob:; " +
	"style-src 'self' 'unsafe-inline'; object-src 'none'; base-uri 'self'; form-action 'self'; frame-ancestors 'none'"

// SecurityHeaders adds nosniff and a referrer policy to every response, and
// a content security policy and framing ban to the web client under
// webPrefix.
func SecurityHeaders(webPrefix string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Referrer-Policy", "same-origin")
		if r.URL.Path == "/" || strings.HasPrefix(r.URL.Path, webPrefix) {
			h.Set("Content-Security-Policy", webCSP)
			h.Set("X-Frame-Options", "DENY")
		}
		next.ServeHTTP(w, r)
	})
}
