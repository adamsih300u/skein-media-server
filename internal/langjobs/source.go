package langjobs

import (
	"context"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/adamsih300u/skein/internal/hear"
	"github.com/adamsih300u/skein/internal/langfilter"
	"github.com/adamsih300u/skein/internal/media"
)

// english are the language tags a track or subtitle file may carry. An
// untagged one is taken to be English.
var english = []string{"eng", "en", "english", ""}

type track struct {
	input string
	index int
	lang  string
}

// subtitleTrack picks the English text subtitles of a video: a full track
// inside the file, else a subtitle file beside it. Forced tracks hold only
// foreign lines, so they do not count.
func subtitleTrack(path string, streams media.Streams) (track, bool) {
	var found []track
	for _, st := range streams.Text() {
		if !st.Forced {
			found = append(found, track{path, st.Index, strings.ToLower(st.Language)})
		}
	}
	for _, sc := range media.FindSidecars(path) {
		if sc.Stream.IsText() && !sc.Stream.Forced {
			found = append(found, track{sc.Path, 0, strings.ToLower(sc.Stream.Language)})
		}
	}
	found = slices.DeleteFunc(found, func(t track) bool { return !slices.Contains(english, t.lang) })
	if len(found) == 0 {
		return track{}, false
	}
	// A track tagged English beats an untagged one.
	if i := slices.IndexFunc(found, func(t track) bool { return t.lang != "" }); i >= 0 {
		return found[i], true
	}
	return found[0], true
}

// subtitleLines reads the cues of that track. No lines means there is none.
func subtitleLines(ctx context.Context, ffmpeg, path string, streams media.Streams) ([]langfilter.Line, error) {
	best, ok := subtitleTrack(path, streams)
	if !ok {
		return nil, nil
	}
	out, err := hear.RunFFmpeg(ctx, ffmpeg, "-i", best.input, "-map", "0:"+strconv.Itoa(best.index), "-f", "webvtt", "-")
	if err != nil {
		return nil, fmt.Errorf("could not read the subtitles: %w", err)
	}
	return langfilter.ParseWebVTT(out), nil
}

// request says which audio of the file to hear.
func request(path string, streams media.Streams) (hear.Request, error) {
	audio, ok := speechTrack(streams)
	if !ok {
		return hear.Request{}, fmt.Errorf("the file has no audio")
	}
	return hear.Request{Path: path, AudioIndex: audio.Index, Surround: audio.Channels >= 5}, nil
}

// speechTrack is the default English audio, else the first English one.
func speechTrack(streams media.Streams) (media.Stream, bool) {
	primary, ok := streams.PrimaryAudio()
	if !ok || slices.Contains(english, strings.ToLower(primary.Language)) {
		return primary, ok
	}
	for _, st := range streams.Of(media.Audio) {
		if slices.Contains(english, strings.ToLower(st.Language)) {
			return st, true
		}
	}
	return primary, true
}
