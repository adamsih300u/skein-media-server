// Package config loads typed process configuration from flags and
// SKEIN_* environment variables. Flags win over environment.
package config

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/adamsih300u/skein/internal/httpserver"
	"github.com/adamsih300u/skein/internal/roles"
)

// Config is the full runtime configuration for one Skein process.
type Config struct {
	Listen  string // HTTP listen address; 8096 matches Jellyfin so clients find us
	DataDir string // persistent state: server identity, keys, settings
	// CacheDir holds pictures the server redraws on demand. DerivedDir holds
	// files that cost worker time to make, such as trickplay (ADR 0059). Both
	// default to a folder under DataDir.
	CacheDir   string
	DerivedDir string
	// BackupDir holds backup archives (ADR 0060). Put it on a different disk
	// from Postgres.
	BackupDir   string
	ServerName  string    // friendly name shown to clients
	Roles       roles.Set // services this process runs
	DatabaseURL string    // Postgres connection string
	DBMaxConns  int       // pool size per process; 0 = pgx default
	ScanWorkers int       // concurrent ffprobe runs; 0 = NumCPU
	FFprobe     string    // ffprobe binary
	FFmpeg      string    // ffmpeg binary, run by the transcode role
	// TranscodeDir holds HLS segments; in a container it should be a
	// size-capped tmpfs. TranscodeIdle is how long an unused session lives.
	TranscodeDir  string
	TranscodeIdle time.Duration
	// TranscodeAhead is how far past the player ffmpeg may run. It and
	// VideoEncoder are defaults until an admin saves transcode settings.
	TranscodeAhead time.Duration
	// VideoEncoder is "auto" (use a hardware encoder that passed its test),
	// "software", or an ffmpeg encoder name such as h264_rkmpp.
	VideoEncoder string
	// TrustedProxies lists reverse proxies (IPs or CIDRs) whose X-Forwarded-For
	// is believed when Skein works out a client's address.
	TrustedProxies httpserver.TrustedProxies
	// RadioAllowPrivate lets radio stations point at private, loopback and
	// link-local addresses, for a station on the home network. Off by default:
	// a station URL is typed in by a user.
	RadioAllowPrivate bool
	// SubtitlesAhead reads subtitles that a video's index leaves out before
	// anyone presses play. Each such file is read once from end to end.
	SubtitlesAhead bool
	// SpeechURL is the language filter's speech engine, or "" for none.
	SpeechURL string
	// APIURL, when set, makes this a transcode worker: it dials this
	// server and needs no database (ADR 0044). APIKey is its worker key.
	APIURL string
	APIKey string
	// RemoteScanner makes a worker also scan libraries through the API
	// (ADR 0056). It is on only when --target names the scanner.
	RemoteScanner bool
}

// Load parses args (without the program name) over environment defaults.
func Load(args []string) (Config, error) {
	host, _ := os.Hostname()
	fs := flag.NewFlagSet("skein", flag.ContinueOnError)
	listen := fs.String("listen", env("SKEIN_LISTEN", ":8096"), "HTTP listen address")
	dataDir := fs.String("data-dir", env("SKEIN_DATA_DIR", "/config"), "persistent data directory")
	cacheDir := fs.String("cache-dir", env("SKEIN_CACHE_DIR", ""), "resized pictures and tiles; default <data-dir>/cache")
	derivedDir := fs.String("derived-dir", env("SKEIN_DERIVED_DIR", ""), "trickplay and other made files; default <data-dir>/derived")
	backupDir := fs.String("backup-dir", env("SKEIN_BACKUP_DIR", "/backups"), "backup archives; use a different disk from Postgres")
	name := fs.String("server-name", env("SKEIN_SERVER_NAME", host), "server name shown to clients")
	target := fs.String("target", env("SKEIN_TARGET", "all"), "roles to run: all or a list of api,catalog,scanner,transcode")
	dbURL := fs.String("database-url", env("SKEIN_DATABASE_URL", ""), "Postgres URL, e.g. postgres://skein:pw@db:5432/skein")
	dbMax := fs.Int("db-max-conns", envInt("SKEIN_DB_MAX_CONNS", 0), "Postgres pool size per process (0 = default)")
	workers := fs.Int("scan-workers", envInt("SKEIN_SCAN_WORKERS", 0), "concurrent ffprobe processes (0 = CPU count)")
	ffprobe := fs.String("ffprobe", env("SKEIN_FFPROBE", "ffprobe"), "ffprobe binary")
	ffmpeg := fs.String("ffmpeg", env("SKEIN_FFMPEG", "ffmpeg"), "ffmpeg binary")
	tcDir := fs.String("transcode-dir", env("SKEIN_TRANSCODE_DIR", "/transcode"), "scratch directory for HLS segments (use a size-capped tmpfs)")
	tcIdle := fs.Duration("transcode-idle", 60*time.Second, "stop a transcode session unused for this long")
	tcAhead := fs.Duration("transcode-ahead", envDuration("SKEIN_TRANSCODE_AHEAD", 2*time.Minute), "pause ffmpeg once this far ahead of the player")
	venc := fs.String("video-encoder", env("SKEIN_VIDEO_ENCODER", "auto"), "H.264 encoder: auto, software, or an encoder name like h264_rkmpp")
	proxies := fs.String("trusted-proxies", env("SKEIN_TRUSTED_PROXIES", ""), "reverse proxies whose X-Forwarded-For is trusted (IPs/CIDRs, comma-separated)")
	radioPrivate := fs.Bool("radio-allow-private", env("SKEIN_RADIO_ALLOW_PRIVATE", "") == "true", "let radio stations reach private network addresses")
	subsAhead := fs.Bool("subtitles-ahead", env("SKEIN_SUBTITLES_AHEAD", "true") == "true", "read unindexed subtitles before anyone presses play")
	speech := fs.String("speech-url", env("SKEIN_SPEECH_URL", ""), "speech engine for the language filter, e.g. http://speech:8000")
	apiURL := fs.String("api-url", env("SKEIN_API_URL", ""), "run as a worker: connect to the server at this URL")
	apiKey := fs.String("api-key", env("SKEIN_API_KEY", ""), "worker key made in Admin > API keys")
	if err := fs.Parse(args); err != nil {
		return Config{}, err
	}
	set, err := roles.Parse(*target)
	if err != nil {
		return Config{}, fmt.Errorf("--target: %w", err)
	}
	if *cacheDir == "" {
		*cacheDir = filepath.Join(*dataDir, "cache")
	}
	if *derivedDir == "" {
		*derivedDir = filepath.Join(*dataDir, "derived")
	}
	if *name == "" {
		*name = "Skein"
	}
	tp, err := httpserver.ParseTrustedProxies(*proxies)
	if err != nil {
		return Config{}, fmt.Errorf("--trusted-proxies: %w", err)
	}
	if *apiURL != "" && *apiKey == "" {
		return Config{}, fmt.Errorf("--api-url needs --api-key (SKEIN_API_KEY): create a worker key in Admin > API keys")
	}
	if *dbURL == "" && *apiURL == "" {
		return Config{}, fmt.Errorf("--database-url (SKEIN_DATABASE_URL) is required")
	}
	return Config{
		Listen: *listen, DataDir: *dataDir, CacheDir: *cacheDir, DerivedDir: *derivedDir, BackupDir: *backupDir, ServerName: *name, Roles: set,
		DatabaseURL: *dbURL, DBMaxConns: *dbMax, ScanWorkers: *workers, FFprobe: *ffprobe, TrustedProxies: tp,
		FFmpeg: *ffmpeg, TranscodeDir: *tcDir, TranscodeIdle: *tcIdle, TranscodeAhead: *tcAhead, VideoEncoder: *venc,
		RadioAllowPrivate: *radioPrivate, SubtitlesAhead: *subsAhead, SpeechURL: *speech, APIURL: strings.TrimRight(*apiURL, "/"), APIKey: *apiKey,
		RemoteScanner: *apiURL != "" && names(*target, roles.Scanner),
	}, nil
}

// names reports whether a target list spells out the role. "all" does not
// count, so existing workers keep their jobs.
func names(target string, r roles.Role) bool {
	for _, part := range strings.Split(target, ",") {
		if roles.Role(strings.ToLower(strings.TrimSpace(part))) == r {
			return true
		}
	}
	return false
}

func env(key, fallback string) string {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		return v
	}
	return fallback
}

func envDuration(key string, fallback time.Duration) time.Duration {
	if d, err := time.ParseDuration(os.Getenv(key)); err == nil && d > 0 {
		return d
	}
	return fallback
}

func envInt(key string, fallback int) int {
	if n, err := strconv.Atoi(os.Getenv(key)); err == nil {
		return n
	}
	return fallback
}
