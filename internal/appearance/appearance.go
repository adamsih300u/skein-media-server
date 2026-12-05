// Package appearance is the server's look: which theme every client wears
// and what a library tile shows. The palettes live here, in one place, and
// clients read them from the API, so the web app, and later TV and mobile
// apps, can't drift apart.
package appearance

import (
	"fmt"
	"slices"
)

// TileStyle is what a library tile shows.
type TileStyle string

const (
	// TilePosters fans out a few of the library's own posters.
	TilePosters TileStyle = "posters"
	// TileColors is a solid color picked from the theme.
	TileColors TileStyle = "colors"
)

// Valid reports whether t is a known style.
func (t TileStyle) Valid() bool { return t == TilePosters || t == TileColors }

// Settings is what an admin chooses.
type Settings struct {
	Theme        string    `json:"theme"`
	LibraryTiles TileStyle `json:"libraryTiles"`
}

// Defaults is the look of a fresh install.
func Defaults() Settings { return Settings{Theme: DefaultTheme, LibraryTiles: TilePosters} }

// Validate rejects an unknown theme or tile style.
func (s Settings) Validate() error {
	if _, ok := ThemeByID(s.Theme); !ok {
		return fmt.Errorf("unknown theme %q", s.Theme)
	}
	if !s.LibraryTiles.Valid() {
		return fmt.Errorf("unknown tile style %q", s.LibraryTiles)
	}
	return nil
}

// Palette is a theme's colors as CSS values.
type Palette struct {
	Bg         string
	Panel      string
	Line       string
	Text       string
	Muted      string
	Accent     string
	AccentText string
	// Tiles are the backgrounds a color tile picks from.
	Tiles []string
}

// Theme is a named palette.
type Theme struct {
	ID      string
	Name    string
	Palette Palette
}

// DefaultTheme is the theme id of a fresh install.
const DefaultTheme = "default"

var themes = []Theme{
	{ID: DefaultTheme, Name: "Skein", Palette: Palette{
		Bg: "#101114", Panel: "#181a1f", Line: "#2a2d34", Text: "#e6e6e6", Muted: "#8b909a",
		Accent: "#6aa8ff", AccentText: "#0b1220",
		Tiles: []string{"#2f4b7c", "#3d5a80", "#2c6e7f", "#5a4e8c", "#34695a"},
	}},
	{ID: "christmas", Name: "Christmas", Palette: Palette{
		Bg: "#0f1a14", Panel: "#16261c", Line: "#2d4a37", Text: "#f4efe6", Muted: "#a9b8a8",
		Accent: "#e0463d", AccentText: "#ffffff",
		Tiles: []string{"#b3202a", "#1f6b3a", "#8c1c24", "#2a7d4a", "#a67c2e"},
	}},
	{ID: "autumn", Name: "Autumn (gold)", Palette: Palette{
		Bg: "#17110b", Panel: "#221a12", Line: "#43331f", Text: "#f3e9d8", Muted: "#b5a58c",
		Accent: "#e0a526", AccentText: "#1a1204",
		Tiles: []string{"#9c5a14", "#b8821c", "#7a3b1d", "#8a6a1f", "#a34a22"},
	}},
	{ID: "spring", Name: "Spring (green)", Palette: Palette{
		Bg: "#0e1510", Panel: "#152019", Line: "#274030", Text: "#e9f2e6", Muted: "#9bb09f",
		Accent: "#5fd081", AccentText: "#06150b",
		Tiles: []string{"#2a7a4b", "#3c8f3e", "#1f6b5c", "#6a8f2a", "#2f8a6a"},
	}},
	{ID: "winter", Name: "Winter (blue)", Palette: Palette{
		Bg: "#0c1118", Panel: "#131b26", Line: "#233145", Text: "#e8eef7", Muted: "#93a3ba",
		Accent: "#7cc4ff", AccentText: "#07121f",
		Tiles: []string{"#2b5a8a", "#3a6ea5", "#24607a", "#4a5f9a", "#2d4f73"},
	}},
}

// Themes lists every theme, default first. The slice is a copy.
func Themes() []Theme { return slices.Clone(themes) }

// ThemeByID finds a theme.
func ThemeByID(id string) (Theme, bool) {
	for _, t := range themes {
		if t.ID == id {
			return t, true
		}
	}
	return Theme{}, false
}
