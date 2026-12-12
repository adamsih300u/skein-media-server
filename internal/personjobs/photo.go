package personjobs

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"image"
	_ "image/jpeg" // TMDB photos are JPEG
	"io"
	"net/url"
	"os"
	"path/filepath"

	"github.com/jackc/pgx/v5"

	"github.com/adamsih300u/skein/internal/providers/httpx"
)

// maxPhoto bounds one download.
const maxPhoto = 8 << 20

// NewFetch returns a downloader over h.
func NewFetch(h *httpx.Client) func(context.Context, string) ([]byte, error) {
	return func(ctx context.Context, raw string) ([]byte, error) {
		u, err := url.Parse(raw)
		if err != nil {
			return nil, err
		}
		var buf bytes.Buffer
		err = h.Do(ctx, u, nil, func(r io.Reader) error {
			n, err := io.Copy(&buf, io.LimitReader(r, maxPhoto+1))
			if err == nil && n > maxPhoto {
				err = fmt.Errorf("photo larger than %d bytes", maxPhoto)
			}
			return err
		})
		return buf.Bytes(), err
	}
}

// savePhoto downloads the photo and records it, unless an admin locked the
// current one.
func (s *Service) savePhoto(ctx context.Context, p person, remote string) error {
	var locked bool
	err := s.pool.QueryRow(ctx, `SELECT locked FROM person_images WHERE person_id = $1 AND kind = 'primary' AND idx = 0`, p.id).Scan(&locked)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return err
	}
	if locked {
		return nil
	}
	data, err := s.Fetch(ctx, remote)
	if err != nil {
		return err
	}
	if _, _, err := image.DecodeConfig(bytes.NewReader(data)); err != nil {
		return fmt.Errorf("download is not an image: %w", err)
	}
	dest := filepath.Join(s.dir, p.id.String()[:2], p.id.String(), "primary.jpg")
	if err := writeAtomic(dest, data); err != nil {
		return err
	}
	_, err = s.pool.Exec(ctx, `INSERT INTO person_images (person_id, kind, idx, source, location, path, remote_url)
		VALUES ($1, 'primary', 0, 'tmdb', 'central', $2, $3)
		ON CONFLICT (person_id, kind, idx) DO UPDATE
		SET source = 'tmdb', location = 'central', path = EXCLUDED.path, remote_url = EXCLUDED.remote_url, updated_at = now()`,
		p.id, dest, remote)
	return err
}

// writeAtomic writes data through a temp file and a rename, so a reader never
// sees half a photo.
func writeAtomic(dest string, data []byte) error {
	if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(dest), ".skein-*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name()) // no-op after the rename
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Chmod(tmp.Name(), 0o644); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), dest)
}
