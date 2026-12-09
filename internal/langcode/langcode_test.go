package langcode

import "testing"

func TestCanon(t *testing.T) {
	for in, want := range map[string]string{
		"fre": "fr", "fra": "fr", "fr": "fr", "FR-ca": "fr", "French": "fr",
		"eng": "en", "en_US": "en", "ger": "de", "deu": "de",
		"und": "", "": "", "zzz": "",
	} {
		if got := Canon(in); got != want {
			t.Errorf("Canon(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestChoicesAreCanonical(t *testing.T) {
	for _, l := range Choices() {
		if Canon(l.Code) != l.Code || Canon(l.Name) != l.Code {
			t.Errorf("%s (%s) does not map to itself", l.Code, l.Name)
		}
	}
}
