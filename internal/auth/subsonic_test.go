package auth

import (
	"context"
	"crypto/md5" //nolint:gosec // Subsonic's token scheme
	"encoding/hex"
	"errors"
	"testing"
)

func token(secret, salt string) string {
	sum := md5.Sum([]byte(secret + salt)) //nolint:gosec // as above
	return hex.EncodeToString(sum[:])
}

func TestTokenMatches(t *testing.T) {
	good := token("s3cret", "abc")
	for _, c := range []struct {
		name, secret, salt, tok string
		want                    bool
	}{
		{"right", "s3cret", "abc", good, true},
		{"upper case hex", "s3cret", "abc", upper(good), true},
		{"wrong secret", "other", "abc", good, false},
		{"wrong salt", "s3cret", "abd", good, false},
		{"empty token", "s3cret", "abc", "", false},
	} {
		if got := TokenMatches(c.secret, c.salt, c.tok); got != c.want {
			t.Errorf("%s: got %v", c.name, got)
		}
	}
}

func upper(s string) string {
	b := []byte(s)
	for i, c := range b {
		if c >= 'a' && c <= 'f' {
			b[i] = c - 32
		}
	}
	return string(b)
}

func TestDecodeLegacyPassword(t *testing.T) {
	if got := DecodeLegacyPassword("enc:" + hex.EncodeToString([]byte("pass word"))); got != "pass word" {
		t.Errorf("enc: = %q", got)
	}
	if got := DecodeLegacyPassword("plain"); got != "plain" {
		t.Errorf("plain = %q", got)
	}
	if got := DecodeLegacyPassword("enc:zz"); got != "enc:zz" {
		t.Errorf("bad hex = %q", got)
	}
}

func TestSubsonicLogin(t *testing.T) {
	s, _ := newTestService(t)
	ctx := context.Background()
	u, err := s.CreateUser(ctx, NewUser{Name: "sonic", Password: "login-pass-1", AllLibraries: true})
	if err != nil {
		t.Fatal(err)
	}
	secret, err := s.SubsonicSecret(ctx, u.ID)
	if err != nil || secret == "" {
		t.Fatalf("secret %q: %v", secret, err)
	}
	if again, _ := s.SubsonicSecret(ctx, u.ID); again != secret {
		t.Error("the app password changed between reads")
	}
	login := func(c SubsonicCreds) error { _, err := s.SubsonicLogin(ctx, c); return err }

	if err := login(SubsonicCreds{Name: "sonic", Token: token(secret, "xy"), Salt: "xy"}); err != nil {
		t.Errorf("token with the app password: %v", err)
	}
	if err := login(SubsonicCreds{Name: "sonic", Password: "login-pass-1"}); err != nil {
		t.Errorf("p= with the login password: %v", err)
	}
	for _, p := range []string{secret, "enc:" + hex.EncodeToString([]byte(secret))} {
		if err := login(SubsonicCreds{Name: "sonic", Password: p}); err != nil {
			t.Errorf("p= with the app password: %v", err)
		}
	}
	for name, c := range map[string]SubsonicCreds{
		"token from the login password": {Name: "sonic", Token: token("login-pass-1", "xy"), Salt: "xy"},
		"wrong secret":                  {Name: "sonic", Token: token("nope", "xy"), Salt: "xy"},
		"wrong p=":                      {Name: "sonic", Password: "nope"},
		"unknown user":                  {Name: "ghost", Token: token(secret, "xy"), Salt: "xy"},
	} {
		if err := login(c); !errors.Is(err, ErrInvalidCredentials) {
			t.Errorf("%s: %v", name, err)
		}
	}

	if secret2, err := s.ResetSubsonicSecret(ctx, u.ID); err != nil || secret2 == secret {
		t.Fatalf("reset: %v", err)
	}
	if err := login(SubsonicCreds{Name: "sonic", Token: token(secret, "xy"), Salt: "xy"}); !errors.Is(err, ErrInvalidCredentials) {
		t.Errorf("the old app password still works: %v", err)
	}

	off := true
	admin, err := s.CreateUser(ctx, NewUser{Name: "boss", Password: "boss-pass-12", IsAdmin: true, AllLibraries: true})
	if err != nil {
		t.Fatal(err)
	}
	_ = admin
	if _, err := s.UpdateUser(ctx, u.ID, UserPatch{Disabled: &off}); err != nil {
		t.Fatal(err)
	}
	secret3, _ := s.SubsonicSecret(ctx, u.ID)
	if err := login(SubsonicCreds{Name: "sonic", Token: token(secret3, "xy"), Salt: "xy"}); !errors.Is(err, ErrDisabled) {
		t.Errorf("disabled user: %v", err)
	}
}
