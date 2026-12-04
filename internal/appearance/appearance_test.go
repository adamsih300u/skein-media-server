package appearance

import "testing"

func TestValidate(t *testing.T) {
	cases := []struct {
		name string
		in   Settings
		ok   bool
	}{
		{"defaults", Defaults(), true},
		{"christmas colors", Settings{Theme: "christmas", LibraryTiles: TileColors}, true},
		{"unknown theme", Settings{Theme: "halloween", LibraryTiles: TilePosters}, false},
		{"unknown tiles", Settings{Theme: DefaultTheme, LibraryTiles: "mosaic"}, false},
		{"empty", Settings{}, false},
	}
	for _, c := range cases {
		if err := c.in.Validate(); (err == nil) != c.ok {
			t.Errorf("%s: Validate() = %v, want ok=%v", c.name, err, c.ok)
		}
	}
}

func TestThemesAreComplete(t *testing.T) {
	seen := map[string]bool{}
	for _, th := range Themes() {
		if seen[th.ID] {
			t.Errorf("duplicate theme id %q", th.ID)
		}
		seen[th.ID] = true
		p := th.Palette
		for name, v := range map[string]string{"bg": p.Bg, "panel": p.Panel, "line": p.Line, "text": p.Text,
			"muted": p.Muted, "accent": p.Accent, "accentText": p.AccentText} {
			if v == "" {
				t.Errorf("theme %q has empty %s", th.ID, name)
			}
		}
		if len(p.Tiles) == 0 {
			t.Errorf("theme %q has no tile colors", th.ID)
		}
	}
	if !seen[DefaultTheme] {
		t.Errorf("default theme %q is missing", DefaultTheme)
	}
}
