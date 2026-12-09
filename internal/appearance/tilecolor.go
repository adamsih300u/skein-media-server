package appearance

// TileColor is the background a library's tile gets: one of the theme's tile
// colors, picked by a stable hash of the library id. The server paints it into
// the tile image, so no client picks colors of its own.
func TileColor(themeID, key string) string {
	t, ok := ThemeByID(themeID)
	if !ok {
		t, _ = ThemeByID(DefaultTheme)
	}
	var h uint32
	for i := 0; i < len(key); i++ {
		h = h*31 + uint32(key[i])
	}
	return t.Palette.Tiles[int(h)%len(t.Palette.Tiles)]
}
