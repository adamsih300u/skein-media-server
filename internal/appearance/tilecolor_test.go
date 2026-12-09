package appearance

import "testing"

func TestTileColorIsStableAndFromTheme(t *testing.T) {
	a := TileColor(DefaultTheme, "6c8bd66e-0000-4000-8000-000000000001")
	if a != TileColor(DefaultTheme, "6c8bd66e-0000-4000-8000-000000000001") {
		t.Fatal("same key gave two colors")
	}
	th, _ := ThemeByID(DefaultTheme)
	found := false
	for _, c := range th.Palette.Tiles {
		found = found || c == a
	}
	if !found {
		t.Fatalf("%s is not a tile color of the theme", a)
	}
}

func TestTileColorUnknownThemeFallsBack(t *testing.T) {
	if TileColor("nope", "x") != TileColor(DefaultTheme, "x") {
		t.Fatal("unknown theme should use the default")
	}
}
