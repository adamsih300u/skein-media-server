package auth

import (
	"context"
	"testing"
)

func TestPreferencesDefaultOnAndRoundTrip(t *testing.T) {
	s, _ := newTestService(t)
	ctx := context.Background()
	u, err := s.CreateUser(ctx, NewUser{Name: "pat", Password: "password1"})
	if err != nil {
		t.Fatal(err)
	}
	p := Principal{UserID: u.ID}

	pr, err := s.Preferences(ctx, p)
	if err != nil {
		t.Fatal(err)
	}
	if !pr.AcceptRecommendations || !pr.Wrapped {
		t.Fatalf("new users start opted in: %+v", pr)
	}

	if _, err := s.SetPreferences(ctx, p, Preferences{AcceptRecommendations: true, Wrapped: false}); err != nil {
		t.Fatal(err)
	}
	pr, err = s.Preferences(ctx, p)
	if err != nil {
		t.Fatal(err)
	}
	if pr.Wrapped || !pr.AcceptRecommendations {
		t.Fatalf("opting out of Wrapped changed the wrong thing: %+v", pr)
	}
}

func TestLookStartsEmptyAndRoundTrips(t *testing.T) {
	s, _ := newTestService(t)
	ctx := context.Background()
	u, err := s.CreateUser(ctx, NewUser{Name: "lee", Password: "password1"})
	if err != nil {
		t.Fatal(err)
	}
	p := Principal{UserID: u.ID}
	raw, err := s.Look(ctx, p)
	if err != nil || string(raw) != "{}" {
		t.Fatalf("new look = %q, %v; want {}", raw, err)
	}
	if err := s.SetLook(ctx, p, []byte(`{"theme":"winter"}`)); err != nil {
		t.Fatal(err)
	}
	raw, err = s.Look(ctx, p)
	if err != nil || string(raw) != `{"theme": "winter"}` {
		t.Fatalf("saved look = %q, %v", raw, err)
	}
}
