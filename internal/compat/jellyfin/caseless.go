package jellyfin

import (
	"net/http"
	"strings"
)

// nativePrefixes keep their original case; everything else is lowered
// because Jellyfin (ASP.NET) routing is case-insensitive and clients rely on it.
var nativePrefixes = []string{"/api/", "/web/", "/healthz"}

// CaseInsensitive lowercases request paths outside the native prefixes
// before routing. Item ids are hex, so lowering them is safe. A trailing slash
// is dropped too, which ASP.NET also ignores.
func CaseInsensitive(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		p := r.URL.Path
		if !hasNativePrefix(p) {
			lower := strings.ToLower(p)
			if len(lower) > 1 {
				lower = strings.TrimSuffix(lower, "/")
			}
			if lower != p {
				r2 := r.Clone(r.Context())
				r2.URL.Path = lower
				r2.URL.RawPath = ""
				r = r2
			}
		}
		next.ServeHTTP(w, r)
	})
}

func hasNativePrefix(p string) bool {
	for _, pre := range nativePrefixes {
		if strings.HasPrefix(p, pre) {
			return true
		}
	}
	return false
}
