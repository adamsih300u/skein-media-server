// Package services bundles the process-wide services every API surface
// needs. The native API and each compat adapter take the same bundle, so
// they read identity, sessions, the catalog and artwork from one place.
package services

import (
	"net/http"

	"github.com/adamsih300u/skein/internal/appearance"
	"github.com/adamsih300u/skein/internal/artwork"
	"github.com/adamsih300u/skein/internal/auth"
	"github.com/adamsih300u/skein/internal/backup"
	"github.com/adamsih300u/skein/internal/catalog"
	"github.com/adamsih300u/skein/internal/cluster"
	"github.com/adamsih300u/skein/internal/history"
	"github.com/adamsih300u/skein/internal/httpserver"
	"github.com/adamsih300u/skein/internal/hwenc"
	"github.com/adamsih300u/skein/internal/langjobs"
	"github.com/adamsih300u/skein/internal/livetv"
	"github.com/adamsih300u/skein/internal/convertjobs"
	"github.com/adamsih300u/skein/internal/markerjobs"
	"github.com/adamsih300u/skein/internal/netpolicy"
	"github.com/adamsih300u/skein/internal/nowplaying"
	"github.com/adamsih300u/skein/internal/party"
	"github.com/adamsih300u/skein/internal/personjobs"
	"github.com/adamsih300u/skein/internal/personsrc"
	"github.com/adamsih300u/skein/internal/podcast"
	"github.com/adamsih300u/skein/internal/radio"
	"github.com/adamsih300u/skein/internal/scanstore"
	"github.com/adamsih300u/skein/internal/subtitles"
	"github.com/adamsih300u/skein/internal/tcconfig"
	"github.com/adamsih300u/skein/internal/transcode"
	"github.com/adamsih300u/skein/internal/trickplay"
)

// Services is what an API surface depends on. Auth, Catalog and Art are nil
// in tests that only exercise public, database-free endpoints.
type Services struct {
	Info    httpserver.ServerInfo
	Auth    *auth.Service
	Catalog *catalog.Store
	Art     *artwork.Service
	// Appearance is the theme and tile style every client wears.
	Appearance *appearance.Store
	// PersonSources is the admin's choice of photo and bio lookups (ADR 0053).
	PersonSources *personsrc.Store
	// People looks up photos and bios and serves the photos (ADR 0068); nil means none.
	People *personjobs.Service
	// ScanStore serves the scanner operations of ADR 0056; nil without the api role.
	ScanStore scanstore.Store
	// Transcode runs ffmpeg for remux and transcode plans; nil when this
	// pod doesn't have the transcode role.
	Transcode *transcode.Manager
	// Subtitles reads text tracks and keeps them on disk; nil without the
	// transcode role.
	Subtitles *subtitles.Service
	// Sessions starts and serves HLS sessions, here or on a worker (ADR 0042);
	// nil when no process can transcode.
	Sessions transcode.Engine
	// Workers lists the connected transcode workers; nil without the api role.
	Workers cluster.Roster
	// ClusterConnect takes worker connections (ADR 0044); nil without the api role.
	ClusterConnect http.Handler
	// Encoders reports the video encoders this server's ffmpeg has; nil
	// without the transcode role.
	Encoders *hwenc.Reporter
	// TranscodeSettings stores and applies the admin's conversion settings.
	TranscodeSettings *tcconfig.Applier
	// Proxies decides whose X-Forwarded-For is believed, for the login throttle.
	Proxies httpserver.TrustedProxies
	// Network says who is local and limits streams to everyone else.
	Network *netpolicy.Policy
	// Radio relays internet radio streams.
	Radio *radio.Proxy
	// Podcasts follows feeds and serves episodes; nil in tests that don't need it.
	Podcasts *podcast.Service
	// LiveTV is the tuners, playlists and guide; nil in tests that don't need it.
	LiveTV *livetv.Service
	// Live runs channel streams; nil without the transcode role.
	Live *livetv.Streams
	// FFprobe is the binary that asks a channel what it sends.
	FFprobe string
	// Parties holds watch-together rooms; nil in tests that don't need it.
	Parties *party.Hub
	// NowPlaying is who is playing what; a nil one records nothing.
	NowPlaying *nowplaying.Store
	// History is accounts' watch history, for admins.
	History *history.Store
	// Language is the language filter; a nil one filters nobody.
	Language *langjobs.Service
	// Markers finds intros and credits; a nil one has found none.
	Markers *markerjobs.Service
	// Convert holds conversion profiles and the queue (ADR 0074); nil outside the api role.
	Convert *convertjobs.Service
	// Trickplay serves scrub-bar preview sheets; nil means none (ADR 0059).
	Trickplay *trickplay.Service
	// Backups makes and restores archives (ADR 0060); nil outside the api role.
	Backups *backup.Service
	// Restart ends the process so its container restarts. A staged restore
	// runs at the next start.
	Restart func()
}
