package main

import (
	"context"
	"net/http"
	"strings"
	"sync/atomic"
	"time"

	"github.com/adamsih300u/skein/internal/cluster"
	"github.com/adamsih300u/skein/internal/config"
	"github.com/adamsih300u/skein/internal/httpserver"
	"github.com/adamsih300u/skein/internal/hwenc"
	"github.com/adamsih300u/skein/internal/tcconfig"
	"github.com/adamsih300u/skein/internal/transcode"
)

// runWorker runs a transcode worker with no database (ADR 0043). It reports
// to the api process over HTTP and takes the admin's transcode settings from
// the answer.
func runWorker(ctx context.Context, cfg config.Config) error {
	tc := transcode.NewManager(ctx, cfg.TranscodeDir, transcode.FFmpeg(cfg.FFmpeg), cfg.TranscodeIdle)
	tc.Probe, tc.Origin = cfg.FFprobe, transcode.FFprobe(cfg.FFprobe)
	enc := &hwenc.Reporter{Run: hwenc.FFmpeg(cfg.FFmpeg), PinsFile: ffmpegPins, TTL: 10 * time.Minute}

	// Until the api answers, run with the process defaults.
	var latest atomic.Pointer[tcconfig.Settings]
	def := tcconfig.Settings{AheadSeconds: int(cfg.TranscodeAhead / time.Second), Encoder: cfg.VideoEncoder}
	latest.Store(&def)
	tcs := &tcconfig.Applier{
		Fetch:    func(context.Context) (tcconfig.Settings, error) { return *latest.Load(), nil },
		Manager:  tc,
		Reporter: enc,
	}
	tc.Refresh = tcs.Refresh
	go tcs.Start(ctx)

	remote := cluster.NewRemote(cfg.APIURL, cfg.ClusterSecret, func(c cluster.Config) {
		next := tcconfig.Settings{AheadSeconds: c.AheadSeconds, Encoder: c.Encoder}
		if next.Validate() != nil || next == *latest.Load() {
			return
		}
		latest.Store(&next)
		tcs.Refresh(ctx)
	})
	self := cluster.Worker{ID: cfg.ServerName, URL: strings.TrimRight(cfg.AdvertiseURL, "/")}
	go cluster.Announce(ctx, remote.Send, self, tc.Active, tc.Encoder)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		httpserver.WriteJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})
	h := cluster.Handler(tc, cfg.ClusterSecret)
	mux.Handle(cluster.SessionsPath, h)
	mux.Handle(cluster.SessionsPath+"/", h)
	return httpserver.Run(ctx, cfg.Listen, mux)
}
