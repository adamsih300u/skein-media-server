package auth

import (
	"strings"
	"testing"
)

func TestSetupCodeShape(t *testing.T) {
	seen := map[string]bool{}
	for i := 0; i < 50; i++ {
		c := newSetupCode()
		if len(c) != 19 || strings.Count(c, "-") != 3 {
			t.Fatalf("bad shape %q", c)
		}
		for _, r := range strings.ReplaceAll(c, "-", "") {
			if !strings.ContainsRune(codeAlphabet, r) {
				t.Fatalf("%q has %q outside the alphabet", c, r)
			}
		}
		if seen[c] {
			t.Fatalf("repeat %q", c)
		}
		seen[c] = true
	}
}

func TestCodesMatch(t *testing.T) {
	if !codesMatch(" abcd efgh-JKMN-pqrs ", "ABCD-EFGH-JKMN-PQRS") {
		t.Error("normalised code rejected")
	}
	if codesMatch("", "") || codesMatch("ABCD", "ABCE") || codesMatch("ABCD-EFGH", "") {
		t.Error("bad code accepted")
	}
}
