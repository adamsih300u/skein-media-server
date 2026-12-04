package artwork

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"image"
	"io"
	"net/url"
	"os"
	"path/filepath"

	_ "image/jpeg" // decoders for DecodeConfig
	_ "image/png"

	_ "golang.org/x/image/webp"

	"github.com/adamsih300u/skein/internal/providers/httpx"
)

// maxDownload bounds one image download.
const maxDownload = 40 << 20

// errNotImage means a download was not a decodable image (an HTML error
// page, a truncated file) and was not saved.
var errNotImage = errors.New("download is not an image")

// fetched is a downloaded image held in memory until it is written.
type fetched struct {
	data          []byte
	width, height int
}

// download fetches rawURL and checks that it decodes as an image.
func download(ctx context.Context, h *httpx.Client, rawURL string) (fetched, error) {
	u, err := url.Parse(rawURL)
	if err != nil {
		return fetched{}, err
	}
	var buf bytes.Buffer
	err = h.Do(ctx, u, nil, func(body io.Reader) error {
		n, err := io.Copy(&buf, io.LimitReader(body, maxDownload+1))
		if err == nil && n > maxDownload {
			err = fmt.Errorf("image larger than %d bytes", maxDownload)
		}
		return err
	})
	if err != nil {
		return fetched{}, err
	}
	cfg, _, err := image.DecodeConfig(bytes.NewReader(buf.Bytes()))
	if err != nil {
		return fetched{}, fmt.Errorf("%w: %v", errNotImage, err)
	}
	return fetched{data: buf.Bytes(), width: cfg.Width, height: cfg.Height}, nil
}

// writeAtomic writes data to dest via a temp file in the same folder and a
// rename, so readers never see a partial image.
func writeAtomic(dest string, data []byte) error {
	if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(dest), ".skein-*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name()) // no-op after a successful rename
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

// CheckWritable proves Skein can create files in dir, for the media-side
// image store. It writes and removes a probe file.
func CheckWritable(dir string) error {
	f, err := os.CreateTemp(dir, ".skein-write-test-*")
	if err != nil {
		return err
	}
	name := f.Name()
	f.Close()
	return os.Remove(name)
}
