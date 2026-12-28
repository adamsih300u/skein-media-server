package main

import (
	"context"
	"fmt"
	"path/filepath"
	"sync/atomic"
	"time"

	"github.com/adamsih300u/skein/internal/cluster"
	"github.com/adamsih300u/skein/internal/config"
	"github.com/adamsih300u/skein/internal/hear"
	"github.com/adamsih300u/skein/internal/hwenc"
	"github.com/adamsih300u/skein/internal/convert"
	"github.com/adamsih300u/skein/internal/markers"
	"github.com/adamsih300u/skein/internal/probe"
	"github.com/adamsih300u/skein/internal/scanner"
	"github.com/adamsih300u/skein/internal/scanstore"
	"github.com/adamsih300u/skein/internal/tcconfig"
	"github.com/adamsih300u/skein/internal/transcode"
)

// runWorker runs a transcode worker (ADR 0044). It needs the server's URL and
// a worker key. It listens on no port and opens no database: it dials the
// server, answers the server's requests over that connection and takes the
// admin's transcode settings from it.
func runWorker(ctx context.Context, cfg config.Config) error {
	tc := transcode.NewManager(ctx, cfg.TranscodeDir, transcode.FFmpeg(cfg.FFmpeg), cfg.TranscodeIdle)
	tc.Probe, tc.Origin = cfg.FFprobe, transcode.FFprobe(cfg.FFprobe)
	enc := &hwenc.Reporter{Run: hwenc.FFmpeg(cfg.FFmpeg), PinsFile: ffmpegPins, Vainfo: hwenc.VainfoBinary("vainfo"), TTL: 10 * time.Minute}
	tc.Decode = enc.DecodeArgs

	// Until the server sends its settings, run with the process defaults.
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

	onConfig := func(c cluster.Config) {
		next := tcconfig.Settings{AheadSeconds: c.AheadSeconds, Encoder: c.Encoder}
		if next.Validate() != nil || next == *latest.Load() {
			return
		}
		latest.Store(&next)
		tcs.Refresh(ctx)
	}
	id, err := cluster.DeriveID(cfg.ServerName)
	if err != nil {
		return fmt.Errorf("set SKEIN_SERVER_NAME to a name for this worker: %w", err)
	}
	// A worker with a speech engine beside it hears titles for the language filter (ADR 0049).
	var speech hear.Engine
	if cfg.SpeechURL != "" {
		speech = hear.Local{
			FFmpeg: cfg.FFmpeg, Scratch: filepath.Join(cfg.DataDir, "language"),
			Speech: hear.NewSpeech(cfg.SpeechURL), Node: cfg.ServerName,
		}
	}
	// With the scanner role named in --target, this worker also scans through
	// the API. It holds no database connection (ADR 0056).
	if cfg.RemoteScanner {
		sc := scanner.New(scanstore.NewRemote(cfg.APIURL, cfg.APIKey), scanner.Options{
			FFprobe: cfg.FFprobe, FFmpeg: cfg.FFmpeg, DataDir: cfg.DataDir, Workers: cfg.ScanWorkers,
		})
		go sc.Run(ctx)
	}
	cluster.Dialer{
		APIURL: cfg.APIURL, Key: cfg.APIKey, Name: cfg.ServerName, ID: id,
		Handler: cluster.Handler(tc, tc, cluster.Engines{
			Speech: speech, Probe: probe.Local{Bin: cfg.FFprobe},
			Markers: markers.Local{FFmpeg: cfg.FFmpeg, Node: cfg.ServerName, Probe: probe.Local{Bin: cfg.FFprobe}, Decode: enc.DecodeArgsProbed},
			Convert: convert.Local{FFmpeg: cfg.FFmpeg, Probe: probe.Local{Bin: cfg.FFprobe}, Node: cfg.ServerName, Hardware: readyHardware(enc), Decode: enc.DecodeArgsProbed},
		}, enc.Get, onConfig),
	}.Run(ctx)
	return nil
}
