package media

import "testing"

func TestParseMusicTags(t *testing.T) {
	m := ParseMusicTags(map[string]string{
		"TITLE": "Song", "ARTIST": "A", "ALBUMARTIST": "Band", "ALBUM": "LP",
		"TRACKNUMBER": "3/12", "DISCNUMBER": "2", "DISCTOTAL": "3", "DATE": "1999-05-02",
		"GENRE": "Rock;Pop", "REPLAYGAIN_TRACK_GAIN": "-6.50 dB", "REPLAYGAIN_TRACK_PEAK": "0.98",
		"MUSICBRAINZ_ALBUMID": "alb", "MUSICBRAINZ_ARTISTID": "art", "MUSICBRAINZ_ALBUMARTISTID": "aart",
	})
	if m.Title != "Song" || m.AlbumArtist != "Band" || m.Album != "LP" {
		t.Fatalf("basic fields: %+v", m)
	}
	if *m.Track != 3 || *m.TrackTotal != 12 || *m.Disc != 2 || *m.DiscTotal != 3 || *m.Year != 1999 {
		t.Errorf("numbers: track %v/%v disc %v/%v year %v", *m.Track, *m.TrackTotal, *m.Disc, *m.DiscTotal, *m.Year)
	}
	if len(m.Genres) != 2 || m.Genres[1] != "Pop" {
		t.Errorf("genres = %v", m.Genres)
	}
	if m.TrackGain.DB == nil || *m.TrackGain.DB != -6.5 || *m.TrackGain.Peak != 0.98 {
		t.Errorf("gain = %+v", m.TrackGain)
	}
	if m.MBIDArtist != "aart" {
		t.Errorf("album-artist id should win, got %q", m.MBIDArtist)
	}
}

func TestOpusR128GainConvertsToReplayGain(t *testing.T) {
	// -2560/256 = -10 dB relative to -23 LUFS, which is -5 dB at the -18 LUFS reference.
	m := ParseMusicTags(map[string]string{"R128_TRACK_GAIN": "-2560"})
	if m.TrackGain.DB == nil || *m.TrackGain.DB != -5 {
		t.Errorf("gain = %v, want -5", m.TrackGain.DB)
	}
}

func TestDisplayArtist(t *testing.T) {
	cases := []struct {
		m    MusicTags
		want string
	}{
		{MusicTags{AlbumArtist: "Band", Artist: "Singer"}, "Band"},
		{MusicTags{Artist: "Singer"}, "Singer"},
		{MusicTags{Compilation: true, Artist: "Singer"}, "Various Artists"},
		{MusicTags{Compilation: true, AlbumArtist: "Band"}, "Band"},
		{MusicTags{Compilation: true}, "Various Artists"},
		{MusicTags{}, "Unknown Artist"},
	}
	for _, c := range cases {
		if got := c.m.DisplayArtist(); got != c.want {
			t.Errorf("%+v -> %q, want %q", c.m, got, c.want)
		}
	}
}
