// Package radio proxies internet radio streams. A station URL is typed in by
// a user, so the proxy dials through netguard and never becomes a way to reach
// the server's own network.
package radio

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/adamsih300u/skein/internal/netguard"
)

// Limits on streams one pod relays.
const (
	maxStreams  = 32
	idleTimeout = 30 * time.Second
)

// passHeaders are what a client needs from the station's reply: the codec
// and the ICY fields that carry the station name and the metadata interval,
// after which "now playing" text arrives in-band.
var passHeaders = []string{"Content-Type", "Icy-Name", "Icy-Metaint", "Icy-Br", "Icy-Genre", "Icy-Description", "Icy-Url"}

// Proxy relays station streams.
type Proxy struct {
	client *http.Client
	slots  chan struct{}
}

// NewProxy returns a proxy. allowPrivate is asked at each connection.
func NewProxy(allowPrivate func() bool) *Proxy {
	return &Proxy{client: netguard.NewClient(allowPrivate), slots: make(chan struct{}, maxStreams)}
}

// audible reports whether a reply looks like a stream rather than a web page,
// so the proxy cannot be used to read arbitrary documents.
func audible(h http.Header) bool {
	t := strings.ToLower(h.Get("Content-Type"))
	if t == "" { // some ICY servers send no type; their ICY headers say it is a stream
		return h.Get("Icy-Name") != "" || h.Get("Icy-Metaint") != ""
	}
	return strings.HasPrefix(t, "audio/") || strings.HasPrefix(t, "application/ogg") || strings.HasPrefix(t, "application/octet-stream")
}

// Serve relays the station at streamURL to w until the client leaves, the
// station ends or it goes quiet.
func (p *Proxy) Serve(ctx context.Context, w http.ResponseWriter, r *http.Request, streamURL string) {
	if err := netguard.ValidateURL(streamURL); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	select {
	case p.slots <- struct{}{}:
		defer func() { <-p.slots }()
	default:
		w.Header().Set("Retry-After", "5")
		http.Error(w, "too many radio streams are running", http.StatusServiceUnavailable)
		return
	}
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, streamURL, nil)
	if err != nil {
		http.Error(w, "bad stream URL", http.StatusBadRequest)
		return
	}
	req.Header.Set("User-Agent", "Skein")
	if r.Header.Get("Icy-MetaData") == "1" {
		req.Header.Set("Icy-MetaData", "1")
	}
	resp, err := p.client.Do(req)
	if err != nil {
		slog.Warn("radio: connect failed", "err", err)
		http.Error(w, "the station could not be reached", http.StatusBadGateway)
		return
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK || !audible(resp.Header) {
		http.Error(w, "the station did not send audio", http.StatusBadGateway)
		return
	}
	for _, h := range passHeaders {
		if v := resp.Header.Get(h); v != "" {
			w.Header().Set(h, v)
		}
	}
	w.Header().Set("Cache-Control", "no-store")
	if r.Method == http.MethodHead {
		return
	}
	relay(w, resp.Body, cancel)
}

// relay copies until the station or the client ends, giving up when the
// station sends nothing for idleTimeout.
func relay(w http.ResponseWriter, body io.Reader, cancel context.CancelFunc) {
	timer := time.AfterFunc(idleTimeout, cancel)
	defer timer.Stop()
	flush := func() {}
	if f, ok := w.(http.Flusher); ok {
		flush = f.Flush
	}
	buf := make([]byte, 16<<10)
	for {
		n, err := body.Read(buf)
		if n > 0 {
			timer.Reset(idleTimeout)
			if _, werr := w.Write(buf[:n]); werr != nil {
				return
			}
			flush()
		}
		if err != nil {
			return
		}
	}
}
