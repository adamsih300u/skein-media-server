package auth

import (
	"context"
	"errors"
	"testing"
)

func TestCodeSignIn(t *testing.T) {
	s, _ := newTestService(t)
	ctx := context.Background()
	u, err := s.CreateUser(ctx, NewUser{Name: "viewer", Password: "password1", AllLibraries: true})
	if err != nil {
		t.Fatal(err)
	}
	me := Principal{UserID: u.ID}
	tv := Device{ID: "roku-1", Name: "Den\x00 TV", Client: "Skein for Roku"}

	ticket, err := s.StartCode(ctx, tv, "10.0.0.5")
	if err != nil || len(ticket.Code) != 6 {
		t.Fatalf("start: %q %v", ticket.Code, err)
	}
	if _, err := s.ClaimCode(ctx, ticket.Secret); !errors.Is(err, ErrCodePending) {
		t.Fatalf("claim before approval: %v", err)
	}
	if err := s.ApproveCode(ctx, Principal{UserID: u.ID, KeyScope: ServerKey}, ticket.Code); !errors.Is(err, ErrUnauthorized) {
		t.Fatalf("a key approved a code: %v", err)
	}
	req, err := s.LookupCode(ctx, me, ticket.Code[:3]+" "+ticket.Code[3:])
	if err != nil || req.Device.Name != "Den TV" || req.ClientIP != "10.0.0.5" {
		t.Fatalf("lookup: %+v %v", req, err)
	}
	if err := s.ApproveCode(ctx, me, ticket.Code); err != nil {
		t.Fatal(err)
	}
	if err := s.ApproveCode(ctx, me, ticket.Code); !errors.Is(err, ErrCodeUnknown) {
		t.Fatalf("second approval: %v", err)
	}
	p, err := s.ClaimCode(ctx, ticket.Secret)
	if err != nil || p.UserID != u.ID || p.Device.ID != "roku-1" {
		t.Fatalf("claim: %+v %v", p, err)
	}
	if _, err := s.Validate(ctx, p.Token); err != nil {
		t.Fatalf("session: %v", err)
	}
	if _, err := s.ClaimCode(ctx, ticket.Secret); !errors.Is(err, ErrCodeUnknown) {
		t.Fatalf("claim worked twice: %v", err)
	}
}

func TestCodeLimits(t *testing.T) {
	s, _ := newTestService(t)
	ctx := context.Background()
	if _, err := s.CreateUser(ctx, NewUser{Name: "admin", Password: "password1", IsAdmin: true, AllLibraries: true}); err != nil {
		t.Fatal(err)
	}
	u, err := s.CreateUser(ctx, NewUser{Name: "viewer", Password: "password1", AllLibraries: true})
	if err != nil {
		t.Fatal(err)
	}
	me := Principal{UserID: u.ID}
	if _, err := s.StartCode(ctx, Device{}, "10.0.0.5"); !errors.Is(err, ErrNeedsDevice) {
		t.Fatalf("no device: %v", err)
	}

	// Asking again replaces the device's code; many devices at one address stop.
	first, _ := s.StartCode(ctx, Device{ID: "a"}, "10.0.0.5")
	if _, err := s.StartCode(ctx, Device{ID: "a"}, "10.0.0.5"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.CodeState(ctx, first.Secret); !errors.Is(err, ErrCodeUnknown) {
		t.Fatalf("old code survived: %v", err)
	}
	for _, id := range []string{"b", "c", "d", "e"} {
		if _, err := s.StartCode(ctx, Device{ID: id}, "10.0.0.5"); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := s.StartCode(ctx, Device{ID: "f"}, "10.0.0.5"); !errors.Is(err, ErrTooManyCodes) {
		t.Fatalf("sixth device: %v", err)
	}

	// An approval not yet collected dies with the user's other sessions.
	t1, _ := s.StartCode(ctx, Device{ID: "tv"}, "10.0.0.6")
	if err := s.ApproveCode(ctx, me, t1.Code); err != nil {
		t.Fatal(err)
	}
	off := true
	if _, err := s.UpdateUser(ctx, u.ID, UserPatch{Disabled: &off}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.ClaimCode(ctx, t1.Secret); !errors.Is(err, ErrCodeUnknown) {
		t.Fatalf("claim after disable: %v", err)
	}

	// Guessing is cut off.
	for range DefaultThrottle.PerNameIP {
		_, _ = s.LookupCode(ctx, me, "x")
	}
	if _, err := s.LookupCode(ctx, me, "x"); err == nil {
		t.Fatal("no throttle")
	} else if _, ok := AsThrottled(err); !ok {
		t.Fatalf("not throttled: %v", err)
	}
}
