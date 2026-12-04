package artwork

import (
	"bytes"
	"context"
	"image"
	"image/color"
	"image/jpeg"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/google/uuid"

	"github.com/adamsih300u/skein/internal/db/dbq"
	"github.com/adamsih300u/skein/internal/media"
	"github.com/adamsih300u/skein/internal/providers"
	"github.com/adamsih300u/skein/internal/providers/httpx"
	"github.com/adamsih300u/skein/internal/providers/tmdb"
)

// memStore is an in-memory Store with the same lock rule as the SQL.
type memStore struct {
	mu   sync.Mutex
	imgs map[uuid.UUID][]dbq.ItemImage
}

func newMemStore() *memStore { return &memStore{imgs: map[uuid.UUID][]dbq.ItemImage{}} }

func (m *memStore) ListImages(_ context.Context, id uuid.UUID) ([]dbq.ItemImage, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return append([]dbq.ItemImage(nil), m.imgs[id]...), nil
}

func (m *memStore) UpsertImage(_ context.Context, a dbq.UpsertImageParams) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	row := dbq.ItemImage{ItemID: a.ItemID, Kind: a.Kind, Idx: a.Idx, Source: a.Source, Location: a.Location,
		Path: a.Path, RemoteUrl: a.RemoteUrl, Width: a.Width, Height: a.Height}
	for i, r := range m.imgs[a.ItemID] {
		if r.Kind == a.Kind && r.Idx == a.Idx {
			if !r.Locked {
				m.imgs[a.ItemID][i] = row
			}
			return nil
		}
	}
	m.imgs[a.ItemID] = append(m.imgs[a.ItemID], row)
	return nil
}

func (m *memStore) MediaImageAt(_ context.Context, path string) (int64, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, rows := range m.imgs {
		for _, r := range rows {
			if r.Path == path && r.Location == media.LocationMedia {
				return 1, nil
			}
		}
	}
	return 0, nil
}

func (m *memStore) put(row dbq.ItemImage) { m.imgs[row.ItemID] = append(m.imgs[row.ItemID], row) }

func (m *memStore) get(id uuid.UUID, k media.ImageKind) *dbq.ItemImage {
	for _, r := range m.imgs[id] {
		if r.Kind == k {
			return &r
		}
	}
	return nil
}

func jpegBytes(t *testing.T, w, h int) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for x := 0; x < w; x++ {
		img.Set(x, x%h, color.RGBA{200, 50, 50, 255})
	}
	var b bytes.Buffer
	if err := jpeg.Encode(&b, img, nil); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

// fakeTMDB serves movie 949 and series 1438 season 1, plus image bytes
// under /img/. calls counts every request.
func fakeTMDB(t *testing.T) (*providers.Registry, *httpx.Client, *atomic.Int32) {
	t.Helper()
	pic := jpegBytes(t, 600, 900)
	json := map[string]string{
		"/movie/949/images":        `{"posters":[{"file_path":"/heat.jpg","iso_639_1":"en","vote_average":5}],"backdrops":[{"file_path":"/heat-bg.jpg","iso_639_1":null,"vote_average":5}],"logos":[]}`,
		"/tv/1438/season/1/images": `{"posters":[{"file_path":"/wire-s1.jpg","iso_639_1":"en","vote_average":5}]}`,
		// The best-rated backdrop is not an image; refresh must fall through.
		"/movie/950/images": `{"backdrops":[{"file_path":"/broken.jpg","iso_639_1":null,"vote_average":9},{"file_path":"/good.jpg","iso_639_1":null,"vote_average":1}]}`,
	}
	var calls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		if strings.HasSuffix(r.URL.Path, "/broken.jpg") {
			_, _ = w.Write([]byte("<html>oops</html>"))
			return
		}
		if strings.HasPrefix(r.URL.Path, "/img/") {
			_, _ = w.Write(pic)
			return
		}
		body, ok := json[r.URL.Path]
		if !ok {
			http.NotFound(w, r)
			return
		}
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(srv.Close)
	c := tmdb.New(tmdb.Options{Key: "eyJtest", BaseURL: srv.URL, ImageBaseURL: srv.URL + "/img/"})
	return providers.NewRegistry(c), httpx.New(httpx.Options{Name: "images", Retries: -1}), &calls
}
