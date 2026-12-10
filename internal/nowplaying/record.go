// Package nowplaying keeps who is playing what right now (ADR 0014): players
// report what they are on, the server records how it delivers it, and admins
// read the two together.
package nowplaying

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/adamsih300u/skein/internal/auth"
	"github.com/adamsih300u/skein/internal/db/dbq"
	"github.com/adamsih300u/skein/internal/netpolicy"
	"github.com/adamsih300u/skein/internal/playback"
)

// Kind is which catalogue a playing id comes from.
type Kind string

const (
	Item    Kind = "item" // movie, episode, track, book part or extra
	Episode Kind = "episode"
	Station Kind = "station"
)

const (
	// reportFor is how long a player's own report lasts: a few missed beats.
	reportFor = 45 * time.Second
	// inferredSlack is allowed past a track's end before it is forgotten.
	inferredSlack = 30 * time.Second
	maxName       = 100
)

// Store records and lists playback. A nil Store records nothing.
type Store struct {
	q       *dbq.Queries
	network *netpolicy.Policy
}

// New uses the owning role's pool; network tells home from away.
func New(pool *pgxpool.Pool, network *netpolicy.Policy) *Store {
	return &Store{q: dbq.New(pool), network: network}
}

// State is what a player says about itself.
type State struct {
	Media      uuid.UUID
	Kind       Kind
	PositionMs int64
	DurationMs int64 // 0 when the player doesn't say
	Paused     bool
	Client     string // overrides the session's client name
	// Inferred marks a guess from a stream request: it lasts as long as the
	// media and gives way to anything the player said itself.
	Inferred bool
}

// device keys one player of one user. Subsonic apps share an id and differ
// by name.
func device(p auth.Principal) string { return p.Device.ID + "|" + p.Device.Name }

// Delivering records how p's device is being sent media, and where the
// session runs. Failures are logged: they must never stop playback.
func (s *Store) Delivering(ctx context.Context, p auth.Principal, media uuid.UUID, plan playback.Plan, where playback.Placement) {
	if s == nil {
		return
	}
	reasons := make([]string, len(plan.Reasons))
	for i, r := range plan.Reasons {
		reasons[i] = r.Text()
	}
	encoder := where.Encoder
	if plan.Video != playback.Encode {
		encoder = ""
	}
	err := s.q.SaveDelivery(ctx, dbq.SaveDeliveryParams{
		UserID: p.UserID, Device: device(p), MediaID: media, Mode: string(plan.Mode),
		Video: string(named(plan.Video, playback.None)), Audio: string(named(plan.Audio, untouched(plan.Mode))),
		Reasons: reasons, Encoder: encoder, Node: where.Node,
	})
	if err == nil {
		err = s.q.PruneDeliveries(ctx, p.UserID)
	}
	if err != nil {
		slog.Warn("now playing: delivery", "err", err)
	}
}

// Playing records that p's device, calling from r, is on st.
func (s *Store) Playing(ctx context.Context, p auth.Principal, r *http.Request, st State) {
	if s == nil {
		return
	}
	ttl := reportFor
	if st.Inferred && st.DurationMs > st.PositionMs {
		ttl = time.Duration(st.DurationMs-st.PositionMs)*time.Millisecond + inferredSlack
	}
	client := st.Client
	if client == "" {
		client = p.Device.Client
	}
	err := s.q.SaveNowPlaying(ctx, dbq.SaveNowPlayingParams{
		UserID: p.UserID, Device: device(p), MediaID: st.Media, MediaKind: string(st.Kind),
		DeviceName: clip(p.Device.Name), Client: clip(client), Away: s.away(ctx, r),
		PositionMs: max(st.PositionMs, 0), DurationMs: max(st.DurationMs, 0),
		Paused: st.Paused, Inferred: st.Inferred, TtlSeconds: ttl.Seconds(),
	})
	if err != nil {
		slog.Warn("now playing: report", "err", err)
	}
}

// WhileOpen keeps st listed for as long as a live stream's connection is open,
// for players that send nothing more once it has started. Call the returned
// function when the stream ends.
func (s *Store) WhileOpen(p auth.Principal, r *http.Request, st State) (done func()) {
	if s == nil {
		return func() {}
	}
	ctx, cancel := context.WithCancel(r.Context())
	s.Playing(ctx, p, r, st)
	go func() {
		tick := time.NewTicker(reportFor / 3)
		defer tick.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-tick.C:
				s.Playing(ctx, p, r, st)
			}
		}
	}()
	return func() {
		cancel()
		s.Stopped(context.WithoutCancel(r.Context()), p, st.Media)
	}
}

// Stopped forgets media on p's device.
func (s *Store) Stopped(ctx context.Context, p auth.Principal, media uuid.UUID) {
	if s == nil {
		return
	}
	if err := s.q.StopNowPlaying(ctx, dbq.StopNowPlayingParams{UserID: p.UserID, Device: device(p), MediaID: media}); err != nil {
		slog.Warn("now playing: stop", "err", err)
	}
}

func (s *Store) away(ctx context.Context, r *http.Request) bool {
	if s.network == nil || r == nil {
		return false
	}
	set, err := s.network.Get(ctx)
	return err == nil && !s.network.See(r, set).Local
}

// named fills in an action a plan left unsaid, as the audio-only planners do.
func named(a, unsaid playback.Action) playback.Action {
	if a == "" {
		return unsaid
	}
	return a
}

func untouched(m playback.Mode) playback.Action {
	if m == playback.Direct {
		return playback.Copy
	}
	return playback.None
}

func clip(v string) string {
	if r := []rune(v); len(r) > maxName {
		return string(r[:maxName])
	}
	return v
}
