// Sign-in by code (ADR 0019): a device with no keyboard shows a short code,
// someone already signed in approves it, and the device collects a session of
// its own. State is in Postgres so any API pod can serve any step.
package auth

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"math/big"
	"strings"
	"time"
	"unicode"

	"github.com/jackc/pgx/v5"

	"github.com/adamsih300u/skein/internal/db/dbq"
)

const (
	// CodeTTL is how long a code can be approved and collected.
	CodeTTL = 10 * time.Minute
	// CodePoll is how often a waiting device should ask.
	CodePoll = 3 * time.Second

	maxCodesPerIP  = 5
	maxCodes       = 500
	maxDeviceField = 100
)

var (
	// ErrCodeUnknown covers a code or secret that is wrong, expired or used.
	ErrCodeUnknown = errors.New("that code is not waiting to be approved; get a new one on the device")
	// ErrCodePending means nobody has approved the code yet.
	ErrCodePending = errors.New("not approved yet")
	// ErrTooManyCodes limits how many codes can wait at once.
	ErrTooManyCodes = errors.New("too many devices are waiting to sign in; try again in a few minutes")
	// ErrNeedsDevice means the caller did not say which device it is.
	ErrNeedsDevice = errors.New("a device id is required")
)

// CodeTicket is what the asking device gets: a code to show and a secret to
// keep.
type CodeTicket struct {
	Code   string
	Secret string
}

// CodeRequest is a device waiting on a code.
type CodeRequest struct {
	Code        string
	Device      Device
	ClientIP    string
	RequestedAt time.Time
	Approved    bool
}

// StartCode makes a code for a device.
func (s *Service) StartCode(ctx context.Context, dev Device, clientIP string) (CodeTicket, error) {
	dev = Device{ID: tidy(dev.ID), Name: tidy(dev.Name), Client: tidy(dev.Client), Version: tidy(dev.Version)}
	if dev.ID == "" {
		return CodeTicket{}, ErrNeedsDevice
	}
	if err := s.q.PruneSignInCodes(ctx); err != nil {
		return CodeTicket{}, err
	}
	if err := s.q.DropDeviceSignInCodes(ctx, dbq.DropDeviceSignInCodesParams{DeviceID: dev.ID, ClientIp: clientIP}); err != nil {
		return CodeTicket{}, err
	}
	n, err := s.q.CountSignInCodes(ctx, clientIP)
	if err != nil {
		return CodeTicket{}, err
	}
	if n.FromIp >= maxCodesPerIP || n.Total >= maxCodes {
		return CodeTicket{}, ErrTooManyCodes
	}
	secret, hash, err := newToken()
	if err != nil {
		return CodeTicket{}, err
	}
	for range 5 { // a clash with a waiting code just draws again
		code, err := newCode()
		if err != nil {
			return CodeTicket{}, err
		}
		rows, err := s.q.CreateSignInCode(ctx, dbq.CreateSignInCodeParams{
			Code: code, SecretHash: hash, DeviceID: dev.ID, DeviceName: dev.Name, Client: dev.Client,
			ClientVersion: dev.Version, ClientIp: clientIP, TtlSecs: CodeTTL.Seconds(),
		})
		if err != nil {
			return CodeTicket{}, err
		}
		if rows == 1 {
			return CodeTicket{Code: code, Secret: secret}, nil
		}
	}
	return CodeTicket{}, ErrTooManyCodes
}

// LookupCode says which device is waiting on code, so the person can check it
// is theirs before approving. Wrong guesses are throttled per user.
func (s *Service) LookupCode(ctx context.Context, p Principal, code string) (CodeRequest, error) {
	if p.KeyScope != "" {
		return CodeRequest{}, ErrUnauthorized // only a signed-in person approves
	}
	key := "code:" + p.UserID.String()
	if err := s.checkCodeGuesses(ctx, key); err != nil {
		return CodeRequest{}, err
	}
	row, err := s.q.PendingSignInCode(ctx, digits(code))
	if errors.Is(err, pgx.ErrNoRows) {
		s.recordFailure(ctx, key)
		return CodeRequest{}, ErrCodeUnknown
	}
	if err != nil {
		return CodeRequest{}, err
	}
	return codeRequest(row), nil
}

// ApproveCode lets the waiting device sign in as p.
func (s *Service) ApproveCode(ctx context.Context, p Principal, code string) error {
	req, err := s.LookupCode(ctx, p, code)
	if err != nil {
		return err
	}
	rows, err := s.q.ApproveSignInCode(ctx, dbq.ApproveSignInCodeParams{UserID: p.UserID, Code: req.Code})
	if err == nil && rows == 0 {
		return ErrCodeUnknown // expired or taken since the lookup
	}
	return err
}

// CodeState is the waiting device's view of its own request.
func (s *Service) CodeState(ctx context.Context, secret string) (CodeRequest, error) {
	row, err := s.q.SignInCodeBySecret(ctx, hashToken(secret))
	if errors.Is(err, pgx.ErrNoRows) {
		return CodeRequest{}, ErrCodeUnknown
	}
	if err != nil {
		return CodeRequest{}, err
	}
	return codeRequest(row), nil
}

// ClaimCode opens the device's session once its code is approved. It works
// exactly once.
func (s *Service) ClaimCode(ctx context.Context, secret string) (Principal, error) {
	row, err := s.q.ClaimSignInCode(ctx, hashToken(secret))
	if errors.Is(err, pgx.ErrNoRows) {
		if _, err := s.CodeState(ctx, secret); err != nil {
			return Principal{}, err
		}
		return Principal{}, ErrCodePending
	}
	if err != nil {
		return Principal{}, err
	}
	user, err := s.q.GetUser(ctx, *row.UserID) // the claim only returns approved rows
	if err != nil {
		return Principal{}, err
	}
	if user.Disabled {
		return Principal{}, ErrDisabled
	}
	return s.openSession(ctx, user, codeRequest(row).Device)
}

func codeRequest(r dbq.SignInCode) CodeRequest {
	return CodeRequest{
		Code:     r.Code,
		Device:   Device{ID: r.DeviceID, Name: r.DeviceName, Client: r.Client, Version: r.ClientVersion},
		ClientIP: r.ClientIp, RequestedAt: r.CreatedAt, Approved: r.UserID != nil,
	}
}

// newCode is six random digits.
func newCode() (string, error) {
	n, err := rand.Int(rand.Reader, big.NewInt(1_000_000))
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%06d", n), nil
}

// digits drops the spaces or dashes people type into a code.
func digits(s string) string {
	return strings.Map(func(r rune) rune {
		if r >= '0' && r <= '9' {
			return r
		}
		return -1
	}, s)
}

// tidy bounds what an anonymous device may write into the database.
func tidy(s string) string {
	s = strings.TrimSpace(strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return -1
		}
		return r
	}, strings.ToValidUTF8(s, "")))
	if r := []rune(s); len(r) > maxDeviceField {
		return string(r[:maxDeviceField])
	}
	return s
}
