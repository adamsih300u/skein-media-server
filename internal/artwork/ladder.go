package artwork

// widthLadder is the set of image widths the server draws. A request for any
// other width is served at the next rung up, so every client, Jellyfin apps
// included, shares the same few cached files and warm-up can draw them all
// ahead of time (ADR 0073).
var widthLadder = []int{96, 180, 360, 480, 640, 960, 1280, 1920}

// snapWidth returns the smallest rung that is at least n. Zero stays zero
// (no width limit), and widths above the top rung are left as they are.
func snapWidth(n int) int {
	if n <= 0 {
		return 0
	}
	for _, rung := range widthLadder {
		if n <= rung {
			return rung
		}
	}
	return n
}
