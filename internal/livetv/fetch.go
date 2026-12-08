package livetv

import (
	"bufio"
	"compress/gzip"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/adamsih300u/skein/internal/netguard"
)

// maxFeedBytes bounds one download, after decompression.
const maxFeedBytes = 512 << 20

// Fetcher reads feeds and logos.
type Fetcher struct{ HTTP *http.Client }

// NewFetcher returns a Fetcher that never connects to this machine or to
// link-local services.
func NewFetcher() *Fetcher {
	d := netguard.LANDialer()
	return &Fetcher{HTTP: &http.Client{Transport: &http.Transport{
		DialContext: d.DialContext, ResponseHeaderTimeout: 30 * time.Second,
	}}}
}

// Open reads a web address, or a file the admin put on the server. Gzipped
// guides are unpacked.
func (f *Fetcher) Open(ctx context.Context, source string) (io.ReadCloser, error) {
	var raw io.ReadCloser
	if strings.HasPrefix(source, "/") {
		file, err := os.Open(source)
		if err != nil {
			return nil, err
		}
		raw = file
	} else {
		res, err := f.get(ctx, source)
		if err != nil {
			return nil, err
		}
		raw = res.Body
	}
	buf := bufio.NewReader(raw)
	var body io.Reader = buf
	if magic, err := buf.Peek(2); err == nil && magic[0] == 0x1f && magic[1] == 0x8b {
		zr, err := gzip.NewReader(buf)
		if err != nil {
			raw.Close()
			return nil, err
		}
		body = zr
	}
	return struct {
		io.Reader
		io.Closer
	}{io.LimitReader(body, maxFeedBytes), raw}, nil
}

func (f *Fetcher) get(ctx context.Context, address string) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
	if err != nil {
		return nil, errors.New("not a valid web address")
	}
	req.Header.Set("User-Agent", "Skein")
	res, err := f.HTTP.Do(req)
	if err != nil {
		// The error quotes the address, which may hold a password.
		var ue *url.Error
		if errors.As(err, &ue) {
			err = ue.Err
		}
		return nil, fmt.Errorf("could not fetch: %w", err)
	}
	if res.StatusCode != http.StatusOK {
		res.Body.Close()
		return nil, fmt.Errorf("the server answered %s", res.Status)
	}
	return res, nil
}
