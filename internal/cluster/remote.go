package cluster

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/coder/websocket"
	"golang.org/x/net/http2"
)

// ErrKeyRefused means the api process turned the worker key down.
var ErrKeyRefused = errors.New("the api process refused the worker key: create a worker key in Admin > API keys and set it on this worker")

// Dialer is the worker side of the connection. It needs only where the api
// process is and a worker key.
type Dialer struct {
	APIURL  string // base URL, for example https://skein.example.net
	Key     string
	ID      string       // the worker's stable ID, from DeriveID
	Name    string       // the name to be listed under; the api process makes it unique
	Handler http.Handler // answers the api process's requests
}

// Run connects and reconnects until ctx ends, backing off from 1 to 30 seconds.
func (d Dialer) Run(ctx context.Context) {
	wait := time.Second
	for ctx.Err() == nil {
		started := time.Now()
		err := d.once(ctx)
		if ctx.Err() != nil {
			return
		}
		if time.Since(started) > time.Minute {
			wait = time.Second
		}
		slog.Warn("worker connection ended", "err", err, "retry_in", wait)
		select {
		case <-ctx.Done():
			return
		case <-time.After(wait):
		}
		wait = min(wait*2, 30*time.Second)
	}
}

// once holds one connection until it drops.
func (d Dialer) once(ctx context.Context) error {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	h := http.Header{}
	h.Set("Authorization", "Bearer "+d.Key)
	h.Set(NameHeader, d.Name)
	h.Set(IDHeader, d.ID)
	c, resp, err := websocket.Dial(ctx, d.APIURL+ConnectPath, &websocket.DialOptions{HTTPHeader: h})
	if err != nil {
		if resp != nil && (resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusForbidden) {
			return ErrKeyRefused
		}
		return err
	}
	defer c.CloseNow()
	c.SetReadLimit(-1)
	go func() { // a cancelled context ends the connection
		<-ctx.Done()
		_ = c.CloseNow()
	}()
	slog.Info("worker connected", "api", d.APIURL)
	(&http2.Server{}).ServeConn(websocket.NetConn(ctx, c, websocket.MessageBinary),
		&http2.ServeConnOpts{Context: ctx, Handler: d.Handler})
	return errors.New("the api process closed the connection")
}
