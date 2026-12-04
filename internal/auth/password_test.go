package auth

import "testing"

func TestPasswordRoundTrip(t *testing.T) {
	h, err := HashPassword("correct horse")
	if err != nil {
		t.Fatal(err)
	}
	if ok, err := VerifyPassword("correct horse", h); err != nil || !ok {
		t.Fatalf("verify good: ok=%v err=%v", ok, err)
	}
	if ok, _ := VerifyPassword("wrong horse", h); ok {
		t.Fatal("wrong password verified")
	}
	if _, err := VerifyPassword("x", "$bcrypt$nope"); err == nil {
		t.Fatal("malformed hash accepted")
	}
}

func TestTokenShape(t *testing.T) {
	tok, hash, err := newToken()
	if err != nil {
		t.Fatal(err)
	}
	if len(tok) != 32 || len(hash) != 32 {
		t.Fatalf("token %q hash len %d", tok, len(hash))
	}
	if string(hashToken(tok)) != string(hashToken(toUpper(tok))) {
		t.Fatal("token hash should ignore case")
	}
}

func toUpper(s string) string {
	b := []byte(s)
	for i, c := range b {
		if c >= 'a' && c <= 'z' {
			b[i] = c - 32
		}
	}
	return string(b)
}
