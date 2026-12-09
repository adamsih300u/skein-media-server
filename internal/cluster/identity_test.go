package cluster

import "testing"

func TestDeriveIDIsStable(t *testing.T) {
	a, err := DeriveID("kube-opi5p-ubuntu-wkr03")
	if err != nil {
		t.Fatal(err)
	}
	b, _ := DeriveID("  kube-opi5p-ubuntu-wkr03 ")
	if a != b || len(a) != 16 {
		t.Fatalf("same name gave %q and %q", a, b)
	}
}

func TestDeriveIDDiffersByName(t *testing.T) {
	a, _ := DeriveID("wkr01")
	b, _ := DeriveID("wkr02")
	if a == b {
		t.Fatalf("two names gave one ID %q", a)
	}
}

func TestDeriveIDNeedsAName(t *testing.T) {
	if _, err := DeriveID("  "); err == nil {
		t.Fatal("an empty name gave an ID")
	}
}
