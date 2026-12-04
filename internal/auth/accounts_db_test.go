package auth

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/adamsih300u/skein/internal/db/dbtest"
)

func newTestService(t *testing.T) (*Service, string) {
	dir := t.TempDir()
	return NewService(dbtest.Fresh(t, 4), dir), dir
}

func TestSetupNeedsCode(t *testing.T) {
	s, dir := newTestService(t)
	ctx := context.Background()
	if err := s.PrepareSetup(ctx); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(filepath.Join(dir, setupCodeFile))
	if err != nil {
		t.Fatal(err)
	}
	code := strings.TrimSpace(string(raw))
	// A second pod agrees on the same code.
	if err := s.PrepareSetup(ctx); err != nil {
		t.Fatal(err)
	}
	if again, _ := os.ReadFile(filepath.Join(dir, setupCodeFile)); strings.TrimSpace(string(again)) != code {
		t.Fatal("second PrepareSetup changed the code")
	}
	if _, err := s.CreateFirstAdmin(ctx, "WRONG-CODE", "admin", "password1"); !errors.Is(err, ErrSetupCode) {
		t.Fatalf("wrong code: %v", err)
	}
	if _, err := s.CreateFirstAdmin(ctx, strings.ToLower(code), "admin", "password1"); err != nil {
		t.Fatalf("right code (lowercase): %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, setupCodeFile)); !os.IsNotExist(err) {
		t.Error("setup-code file not removed")
	}
	if _, err := s.CreateFirstAdmin(ctx, code, "x", "password1"); !errors.Is(err, ErrSetupDone) {
		t.Errorf("second setup: %v", err)
	}
}

func TestLastAdminAndRevocation(t *testing.T) {
	s, _ := newTestService(t)
	ctx := context.Background()
	admin, err := s.CreateUser(ctx, NewUser{Name: "admin", Password: "password1", IsAdmin: true, AllLibraries: true})
	if err != nil {
		t.Fatal(err)
	}
	f := true
	if _, err := s.UpdateUser(ctx, admin.ID, UserPatch{Disabled: &f}); !errors.Is(err, ErrLastAdmin) {
		t.Errorf("disable last admin: %v", err)
	}
	no := false
	if _, err := s.UpdateUser(ctx, admin.ID, UserPatch{IsAdmin: &no}); !errors.Is(err, ErrLastAdmin) {
		t.Errorf("demote last admin: %v", err)
	}
	if err := s.DeleteUser(ctx, admin.ID); !errors.Is(err, ErrLastAdmin) {
		t.Errorf("delete last admin: %v", err)
	}
	if _, err := s.CreateUser(ctx, NewUser{Name: "ADMIN", Password: "password1"}); !errors.Is(err, ErrNameTaken) {
		t.Errorf("duplicate name: %v", err)
	}

	kid, err := s.CreateUser(ctx, NewUser{Name: "kid", Password: "password1", Libraries: []uuid.UUID{uuid.New()}})
	if err != nil {
		t.Fatal(err)
	}
	if kid.AllLibraries || len(kid.Libraries) != 0 {
		t.Errorf("kid access = all:%v libs:%v; unknown library ids must be dropped", kid.AllLibraries, kid.Libraries)
	}
	p, err := s.Login(ctx, Credentials{Name: "kid", Password: "password1", ClientIP: "10.0.0.1"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.Validate(ctx, p.Token); err != nil {
		t.Fatal(err)
	}
	if _, err := s.UpdateUser(ctx, kid.ID, UserPatch{Disabled: &f}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Validate(ctx, p.Token); !errors.Is(err, ErrUnauthorized) {
		t.Errorf("disabled user's session still valid: %v", err)
	}
	if _, err := s.Login(ctx, Credentials{Name: "kid", Password: "password1"}); !errors.Is(err, ErrDisabled) {
		t.Errorf("disabled login: %v", err)
	}

	// Changing your own password keeps this session and ends the others.
	a1, _ := s.Login(ctx, Credentials{Name: "admin", Password: "password1", Device: Device{ID: "one"}})
	a2, _ := s.Login(ctx, Credentials{Name: "admin", Password: "password1", Device: Device{ID: "two"}})
	if err := s.ChangePassword(ctx, a1, "wrong-pass", "password2"); !errors.Is(err, ErrWrongPassword) {
		t.Errorf("wrong current password: %v", err)
	}
	if err := s.ChangePassword(ctx, a1, "password1", "password2"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Validate(ctx, a1.Token); err != nil {
		t.Errorf("own session ended: %v", err)
	}
	if _, err := s.Validate(ctx, a2.Token); !errors.Is(err, ErrUnauthorized) {
		t.Errorf("other session survived: %v", err)
	}
}

func TestLoginThrottle(t *testing.T) {
	s, _ := newTestService(t)
	ctx := context.Background()
	s.throttle = Throttle{Window: time.Minute, PerNameIP: 3, PerIP: 5}
	if _, err := s.CreateUser(ctx, NewUser{Name: "u", Password: "password1", AllLibraries: true}); err != nil {
		t.Fatal(err)
	}
	bad := Credentials{Name: "u", Password: "nope", ClientIP: "198.51.100.1"}
	for i := 0; i < 3; i++ {
		if _, err := s.Login(ctx, bad); !errors.Is(err, ErrInvalidCredentials) {
			t.Fatalf("attempt %d: %v", i, err)
		}
	}
	good := bad
	good.Password = "password1"
	if _, err := s.Login(ctx, good); err == nil {
		t.Fatal("4th attempt (right password) let through while locked")
	} else if wait, ok := AsThrottled(err); !ok || wait <= 0 || wait > time.Minute {
		t.Fatalf("want throttle, got %v (wait %v)", err, wait)
	}
	// Another address is unaffected.
	other := good
	other.ClientIP = "198.51.100.2"
	if _, err := s.Login(ctx, other); err != nil {
		t.Fatalf("other address: %v", err)
	}
	// Spraying names from one address hits the per-address limit.
	for _, n := range []string{"a", "b"} {
		_, _ = s.Login(ctx, Credentials{Name: n, Password: "x", ClientIP: "198.51.100.1"})
	}
	if _, err := s.Login(ctx, Credentials{Name: "c", Password: "x", ClientIP: "198.51.100.1"}); err == nil {
		t.Fatal("spray not throttled")
	} else if _, ok := AsThrottled(err); !ok {
		t.Fatalf("spray: %v", err)
	}
}
