package scanner

import "testing"

func TestIsExtra(t *testing.T) {
	cases := map[string]bool{
		"Heat (1995)-trailer":            true,
		"Heat (1995)-Behindthescenes":    true,
		"Heat-deleted":                   true,
		"Heat (1995)-bloopers":           true,
		"Heat (1995)-featurette":         true,
		"movie-sample":                   true,
		"Heat (1995)":                    false,
		"The.Big.Short.2015":             false,
		"The.Big.Short":                  false,
		"Trailer Park Boys (2001)":       false,
		"The Wire - S01E02 - The Detail": false,
	}
	for name, want := range cases {
		if got := isExtra(name); got != want {
			t.Errorf("isExtra(%q) = %v, want %v", name, got, want)
		}
	}
}
