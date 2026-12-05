package scanner

import (
	"testing"

	"github.com/google/uuid"

	"github.com/adamsih300u/skein/internal/db/dbq"
)

func mfile(path string) file { return file{root: "/m", path: path} }

func mres(tags map[string]string) probeResult { return probeResult{tags: tags} }

func TestMultiDiscAlbumStaysOne(t *testing.T) {
	p := newMusicPlanner()
	files := []file{mfile("/m/Band/LP/CD1/01 a.flac"), mfile("/m/Band/LP/CD2/01 b.flac")}
	res := []probeResult{
		mres(map[string]string{"album": "LP", "albumartist": "Band", "title": "a", "disc": "1"}),
		mres(map[string]string{"album": "LP", "albumartist": "Band", "title": "b", "disc": "2"}),
	}
	tr := p.plan(files, res)
	if tr[0].album != tr[1].album || tr[0].artist != tr[1].artist {
		t.Fatal("tracks of one album and artist were split")
	}
	if tr[0].disc != 1 || tr[1].disc != 2 {
		t.Errorf("discs = %d, %d", tr[0].disc, tr[1].disc)
	}
}

func TestUntaggedFilesUsePath(t *testing.T) {
	p := newMusicPlanner()
	tr := p.plan([]file{mfile("/m/Some Band/Great LP/03 - Nice Song.mp3")}, []probeResult{mres(nil)})
	got := tr[0]
	if got.artist.name != "Some Band" || got.album.name != "Great LP" || got.name != "Nice Song" || *got.number != 3 {
		t.Errorf("artist %q album %q name %q number %v", got.artist.name, got.album.name, got.name, got.number)
	}
}

func TestUntaggedCompilationFilesUnderVariousArtists(t *testing.T) {
	p := newMusicPlanner()
	var files []file
	var res []probeResult
	for _, a := range []string{"One", "Two", "Three", "Four"} {
		files = append(files, mfile("/m/Hits/"+a+".mp3"))
		res = append(res, mres(map[string]string{"album": "Hits", "artist": a, "title": a}))
	}
	tr := p.plan(files, res)
	for _, x := range tr {
		if x.artist.name != "Various Artists" || x.album != tr[0].album {
			t.Fatalf("track %q filed under %q / %p", x.name, x.artist.name, x.album)
		}
	}
}

func TestOneArtistAlbumIsNotACompilation(t *testing.T) {
	p := newMusicPlanner()
	files := []file{mfile("/m/x/1.mp3"), mfile("/m/x/2.mp3"), mfile("/m/x/3.mp3")}
	res := []probeResult{
		mres(map[string]string{"album": "X", "artist": "Solo"}),
		mres(map[string]string{"album": "X", "artist": "Solo"}),
		mres(map[string]string{"album": "X", "artist": "Guest"}),
	}
	tr := p.plan(files, res)
	if tr[0].artist.name != "Solo" || tr[2].album != tr[0].album {
		t.Errorf("artist = %q; the guest track must stay on the album", tr[0].artist.name)
	}
}

func TestMusicBrainzAlbumIDJoinsTracksWithDifferentAlbumArtists(t *testing.T) {
	p := newMusicPlanner()
	files := []file{mfile("/m/a/1.flac"), mfile("/m/b/2.flac")}
	res := []probeResult{
		mres(map[string]string{"album": "LP", "albumartist": "Band", "musicbrainz_albumid": "rel"}),
		mres(map[string]string{"album": "LP (remaster)", "albumartist": "Band", "musicbrainz_albumid": "rel"}),
	}
	tr := p.plan(files, res)
	if tr[0].album != tr[1].album {
		t.Error("same MusicBrainz release id should be one album")
	}
}

func TestSidecarArtGoesToTheRightLevel(t *testing.T) {
	artist, album1, album2 := uuid.New(), uuid.New(), uuid.New()
	rows := []dbq.MusicTrackOwnersRow{
		{Key: "/m/Band/One/CD1/1.flac", ParentID: &album1, SeriesID: &artist},
		{Key: "/m/Band/One/CD2/1.flac", ParentID: &album1, SeriesID: &artist},
		{Key: "/m/Band/Two/1.flac", ParentID: &album2, SeriesID: &artist},
	}
	owners := ownersByDir(rows, []string{"/m"})
	arts, nfos := matchMusicSidecars([]string{
		"/m/Band/One/cover.jpg",  // album One, above its disc folders
		"/m/Band/Two/folder.jpg", // album Two
		"/m/Band/folder.jpg",     // artist: the folder holds two albums
		"/m/Band/fanart.jpg",     // artist backdrop
		"/m/Band/artist.nfo",
		"/m/Band/One/album.nfo",
		"/m/loose.jpg", // library root: nobody's
	}, owners)
	got := map[string]string{}
	for _, a := range arts {
		got[a.path] = a.key
	}
	want := map[string]uuid.UUID{
		"/m/Band/One/cover.jpg": album1, "/m/Band/Two/folder.jpg": album2,
		"/m/Band/folder.jpg": artist, "/m/Band/fanart.jpg": artist,
	}
	if len(got) != len(want) {
		t.Fatalf("matched %v", got)
	}
	for path, id := range want {
		if got[path] != id.String() {
			t.Errorf("%s -> %s, want %s", path, got[path], id)
		}
	}
	if len(nfos) != 2 {
		t.Errorf("nfos = %v", nfos)
	}
}
