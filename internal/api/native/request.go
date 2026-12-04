package native

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"strings"

	"github.com/adamsih300u/skein/internal/apitypes"
	"github.com/adamsih300u/skein/internal/httpserver"
	"github.com/adamsih300u/skein/internal/media"
)

type requestKey struct{}

// keepRequest stores the HTTP request in ctx for handlers whose response
// depends on request headers (image conditional GETs).
func keepRequest(next apitypes.StrictHandlerFunc, _ string) apitypes.StrictHandlerFunc {
	return func(ctx context.Context, w http.ResponseWriter, r *http.Request, req any) (any, error) {
		return next(context.WithValue(ctx, requestKey{}, r), w, r, req)
	}
}

func requestFrom(ctx context.Context) *http.Request {
	r, _ := ctx.Value(requestKey{}).(*http.Request)
	return r
}

// maxOptionsBody bounds a library options patch.
const maxOptionsBody = 16 << 10

// strictOptions rejects unknown keys in a library options patch before the
// generated decoder, which ignores them, sees the body.
func strictOptions(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPatch || !strings.HasSuffix(r.URL.Path, "/options") {
			next.ServeHTTP(w, r)
			return
		}
		body, err := io.ReadAll(io.LimitReader(r.Body, maxOptionsBody))
		if err == nil {
			_, err = media.DecodeOptionsPatch(body)
		}
		if err != nil {
			httpserver.WriteJSON(w, http.StatusBadRequest, apitypes.Error{Message: err.Error()})
			return
		}
		r.Body = io.NopCloser(bytes.NewReader(body))
		next.ServeHTTP(w, r)
	})
}
