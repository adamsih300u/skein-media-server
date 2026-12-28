// Command skein is the single Skein binary. --target picks which roles this
// process runs, so the same image works as an all-in-one container or as
// separately scaled services.
package main

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"
	_ "time/tzdata" // schedules need zone names in an image with no tz database

	"github.com/google/uuid"

	"github.com/adamsih300u/skein/internal/appearance"
	"github.com/adamsih300u/skein/internal/artwork"
	"github.com/adamsih300u/skein/internal/auth"
	"github.com/adamsih300u/skein/internal/catalog"
	"github.com/adamsih300u/skein/internal/cluster"
	"github.com/adamsih300u/skein/internal/config"
	"github.com/adamsih300u/skein/internal/convertjobs"
	"github.com/adamsih300u/skein/internal/db"
	"github.com/adamsih300u/skein/internal/db/dbq"
	"github.com/adamsih300u/skein/internal/derived"
	"github.com/adamsih300u/skein/internal/hear"
	"github.com/adamsih300u/skein/internal/history"
	"github.com/adamsih300u/skein/internal/httpserver"
	"github.com/adamsih300u/skein/internal/hwenc"
	"github.com/adamsih300u/skein/internal/identity"
	"github.com/adamsih300u/skein/internal/langjobs"
	"github.com/adamsih300u/skein/internal/livetv"
	"github.com/adamsih300u/skein/internal/markerjobs"
	"github.com/adamsih300u/skein/internal/markers"
	"github.com/adamsih300u/skein/internal/netpolicy"
	"github.com/adamsih300u/skein/internal/nowplaying"
	"github.com/adamsih300u/skein/internal/party"
	"github.com/adamsih300u/skein/internal/personsrc"
	"github.com/adamsih300u/skein/internal/podcast"
	"github.com/adamsih300u/skein/internal/probe"
	"github.com/adamsih300u/skein/internal/providers/httpx"
	"github.com/adamsih300u/skein/internal/providers/keys"
	"github.com/adamsih300u/skein/internal/radio"
	"github.com/adamsih300u/skein/internal/roles"
	"github.com/adamsih300u/skein/internal/scanner"
	"github.com/adamsih300u/skein/internal/scanschedule"
	"github.com/adamsih300u/skein/internal/scanstore"
	"github.com/adamsih300u/skein/internal/services"
	"github.com/adamsih300u/skein/internal/subtitles"
	"github.com/adamsih300u/skein/internal/tagwrite"
	"github.com/adamsih300u/skein/internal/tcconfig"
	"github.com/adamsih300u/skein/internal/transcode"
	"github.com/adamsih300u/skein/internal/trickplay"
	"github.com/adamsih300u/skein/internal/version"
)

// ffmpegPins is where the image build records the FFmpeg source commits.
const ffmpegPins = "/etc/skein-ffmpeg-pins"

// markerLoops is how many titles the server offers to machines at once. A
// loop with no free machine waits.
const markerLoops = 4

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "skein:", err)
		os.Exit(1)
	}
}

func run() error {
	if len(os.Args) > 1 && os.Args[1] == "restore" {
		return runRestore(os.Args[2:])
	}
	cfg, err := config.Load(os.Args[1:])
	if err != nil {
		return err
	}
	id, err := identity.LoadOrCreate(cfg.DataDir)
	if err != nil {
		return err
	}
	slog.Info("starting skein", "version", version.Version, "id", id, "roles", cfg.Roles.Strings())

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if cfg.APIURL != "" {
		return runWorker(ctx, cfg)
	}
	if err := applyStagedRestore(ctx, cfg); err != nil {
		slog.Error("restore failed; starting on the current state", "err", err)
	}
	pool, err := db.Open(ctx, cfg.DatabaseURL, int32(cfg.DBMaxConns))
	if err != nil {
		return err
	}
	defer pool.Close()
	if err := db.Migrate(ctx, pool); err != nil {
		return err
	}

	ks := keys.Load(nil)
	pods := podcast.New(pool, cfg.DataDir, func() bool { return cfg.RadioAllowPrivate })
	if cfg.Roles.Has(roles.Catalog) {
		go pods.Run(ctx)
		ref := &artwork.Refresher{
			Providers: newProviders(ks), Store: dbq.New(pool), DataDir: cfg.DataDir,
			HTTP: httpx.New(httpx.Options{Name: "images", Rate: 20, Burst: 10, Secrets: ks.Secrets()}),
		}
		go artwork.NewWorker(pool, ref).Run(ctx)
	}
	ownSpeech := hear.Local{
		FFmpeg: cfg.FFmpeg, Scratch: filepath.Join(cfg.DataDir, "language"),
		Speech: hear.NewSpeech(cfg.SpeechURL), Node: cfg.ServerName,
	}
	language := langjobs.New(pool, ownSpeech)
	people := newPeople(pool, cfg.DataDir, ks)
	if cfg.Roles.Has(roles.Catalog) {
		go people.Run(ctx)
	}
	marks := markerjobs.New(pool, nil)
	converts := convertjobs.New(pool)
	plays := trickplay.New(pool, derived.New(cfg.DerivedDir), nil)
	plays.CacheDir = cfg.CacheDir
	if cfg.Roles.Has(roles.API) {
		go requeueLostSheets(ctx, plays)
	}
	var sc *scanner.Scanner
	if cfg.Roles.Has(roles.Scanner) {
		sc = scanner.New(scanstore.NewLocal(pool, cfg.DataDir), scanner.Options{FFprobe: cfg.FFprobe, FFmpeg: cfg.FFmpeg, DataDir: cfg.DataDir, Workers: cfg.ScanWorkers})
		go sc.Run(ctx)
		go tagwrite.NewWorker(pool, cfg.FFmpeg, sc).Run(ctx)
		go scanschedule.New(pool).Run(ctx)
	}
	var tc *transcode.Manager
	var enc *hwenc.Reporter
	if cfg.Roles.Has(roles.Transcode) {
		tc = transcode.NewManager(ctx, cfg.TranscodeDir, transcode.FFmpeg(cfg.FFmpeg), cfg.TranscodeIdle)
		tc.Probe, tc.Origin = cfg.FFprobe, transcode.FFprobe(cfg.FFprobe)
		enc = &hwenc.Reporter{Run: hwenc.FFmpeg(cfg.FFmpeg), PinsFile: ffmpegPins, Vainfo: hwenc.VainfoBinary("vainfo"), TTL: 10 * time.Minute}
		tc.Decode = enc.DecodeArgs
	}
	tcs := &tcconfig.Applier{
		Store:   tcconfig.NewStore(pool, tcconfig.Defaults(cfg.TranscodeAhead, cfg.VideoEncoder)),
		Manager: tc, Reporter: enc,
	}
	if tc != nil {
		tc.Refresh = tcs.Refresh
		go tcs.Start(ctx)
	} else {
		go tcs.Refresh(ctx) // the limits still apply to the work this process runs
	}

	authSvc := auth.NewService(pool, cfg.DataDir)
	var sessions transcode.Engine
	var clusterConnect http.Handler
	var roster cluster.Roster
	if cfg.Roles.Has(roles.API) {
		workers := cluster.NewPool(
			func(ctx context.Context, key string) (uuid.UUID, error) {
				p, err := authSvc.ValidateKey(ctx, key, auth.WorkerKey)
				return p.SessionID, err // a key's session ID is the key's ID
			},
			func(ctx context.Context) (cluster.Config, error) {
				set, err := tcs.Store.Get(ctx)
				return cluster.Config{AheadSeconds: set.AheadSeconds, Encoder: set.Encoder,
					BackgroundJobs: set.Background(), LiveTranscodes: set.LiveTranscodes}, err
			},
		)
		workers.Overrides = cluster.NewStore(pool)
		var local cluster.Local
		if tc != nil {
			local = tc
		}
		router := cluster.NewRouter(workers, local)
		router.LiveLimit = func() int { return tcs.Current().LiveTranscodes }
		sessions, clusterConnect, roster = router, workers, workers
		// Workers with speech hear titles first; this server's engine is the fallback (ADR 0049).
		var fallback hear.Engine // stays nil without SKEIN_SPEECH_URL: titles wait for a worker
		if cfg.SpeechURL != "" {
			fallback = ownSpeech
		}
		language.Engine = cluster.Hearer{Pool: workers, Local: fallback}
		// Workers find intros and credits; this server's FFmpeg is the fallback,
		// one file at a time (ADR 0057).
		own := markers.Local{FFmpeg: cfg.FFmpeg, Node: cfg.ServerName, Probe: probe.Local{Bin: cfg.FFprobe}}
		if enc != nil {
			own.Decode = enc.DecodeArgsProbed
		}
		marks.Engine = cluster.Analyser{
			Pool: workers, Local: markers.Serial(own, func() int { return tcs.Current().Background() }),
		}
		go markerjobs.NewWorker(marks).Run(ctx, markerLoops)
		// Trickplay shares the same machines and the same slot (ADR 0059).
		plays.Engine = marks.Engine
		go trickplay.NewWorker(plays).Run(ctx, markerLoops)
		// Conversions run on workers only, one file per free worker (ADR 0074).
		convertWorker := convertjobs.NewWorker(converts, cluster.Converter{Pool: workers})
		go convertWorker.Run(ctx, markerLoops)
		go convertWorker.WatchAuto(ctx) // new episodes of auto-queue shows
		// Workers read files for the scanner when this process runs both roles (ADR 0055).
		if sc != nil {
			sc.UseProber(cluster.Prober{Pool: workers, Local: probe.Local{Bin: cfg.FFprobe}})
		}
	} else if tc != nil {
		sessions = tc
	}
	// Language jobs follow the engine. Speech workers dial the API role, so that
	// role runs the job loop. A scanner-only process runs it only with its own
	// speech engine (ADR 0054).
	switch {
	case cfg.Roles.Has(roles.API):
		go langjobs.NewWorker(language, cfg.FFmpeg).Run(ctx)
	case cfg.Roles.Has(roles.Scanner) && cfg.SpeechURL != "":
		language.Engine = ownSpeech
		go langjobs.NewWorker(language, cfg.FFmpeg).Run(ctx)
	}

	tv := livetv.New(pool)
	if cfg.Roles.Has(roles.Catalog) {
		go tv.Run(ctx)
	}
	var live *livetv.Streams
	if tc != nil {
		live = livetv.NewStreams(ctx, filepath.Join(cfg.TranscodeDir, "live"), transcode.FFmpeg(cfg.FFmpeg), tc.Encoder)
	}

	art := artwork.NewService(pool, cfg.CacheDir)
	if cfg.Roles.Has(roles.API) {
		go art.KeepWarm(ctx) // draw every ladder size ahead of the first visit
	}
	network := netpolicy.New(pool, cfg.TrustedProxies)
	svc := services.Services{
		Info:           httpserver.ServerInfo{ID: id, Name: cfg.ServerName, Roles: cfg.Roles, Providers: ks.Statuses()},
		Auth:           authSvc,
		Catalog:        catalog.NewStore(pool),
		Art:            art,
		Appearance:     appearance.NewStore(pool),
		PersonSources:  personsrc.NewStore(pool),
		Transcode:      tc,
		Subtitles:      subtitles.New(tc, cfg.CacheDir),
		Sessions:       sessions,
		ClusterConnect: clusterConnect, Workers: roster,
		Encoders:   enc,
		Proxies:    cfg.TrustedProxies,
		Network:    network,
		NowPlaying: nowplaying.New(pool, network),
		History:    history.New(pool),

		TranscodeSettings: tcs,
		Radio:             radio.NewProxy(func() bool { return cfg.RadioAllowPrivate }),
		Podcasts:          pods,
		LiveTV:            tv,
		Live:              live,
		FFprobe:           cfg.FFprobe,
		Parties:           party.NewHub(pool),
		Language:          language,
		Markers:           marks,
		Convert:           converts,
		People:            people,
		Trickplay:         plays,
	}
	if cfg.Roles.Has(roles.API) {
		svc.Backups, svc.Restart = newBackups(cfg, pool), stop
		go svc.Backups.Run(ctx)
		go svc.Parties.Run(ctx)
		svc.ScanStore = scanstore.NewLocal(pool, cfg.DataDir) // a remote scanner works through this (ADR 0056)
		if svc.Subtitles != nil && cfg.SubtitlesAhead {
			go newSubtitlesAhead(pool, svc.Subtitles, svc.NowPlaying).Run(ctx)
		}
		if err := svc.Auth.PrepareSetup(ctx); err != nil {
			return err
		}
	}
	// Every role exposes /healthz; only the api role serves clients.
	return httpserver.Run(ctx, cfg.Listen, newHandler(svc))
}
