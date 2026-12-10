package hear

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/adamsih300u/skein/internal/langfilter"
)

// Speech is the client of the speech engine service (ADR 0027). Its address comes from the
// server's own configuration, never from a user.
type Speech struct {
	url  string
	http *http.Client
}

// NewSpeech returns nil when no address is configured.
func NewSpeech(url string) *Speech {
	if url == "" {
		return nil
	}
	return &Speech{url: strings.TrimRight(url, "/"), http: &http.Client{}}
}

// Ready says whether the service answers.
func (s *Speech) Ready(ctx context.Context) bool {
	if s == nil {
		return false
	}
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, s.url+"/healthz", nil)
	if err != nil {
		return false
	}
	res, err := s.http.Do(req)
	if err != nil {
		return false
	}
	res.Body.Close()
	return res.StatusCode == http.StatusOK
}

// reply is one line of the service's answer.
type reply struct {
	langfilter.Heard
	Done  bool   `json:"done"`
	Error string `json:"error"`
}

// bytesPerMs is the size of a millisecond of 16 kHz mono 16-bit audio.
const bytesPerMs = 32

// Transcribe sends 16 kHz mono signed 16-bit audio from fromMs on. word is
// called with each word as it arrives, timed from the start of the file.
func (s *Speech) Transcribe(ctx context.Context, pcm string, fromMs int64, word func(langfilter.Heard)) error {
	f, err := os.Open(pcm)
	if err != nil {
		return err
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil {
		return err
	}
	left := st.Size() - fromMs*bytesPerMs
	if left <= 0 {
		return nil
	}
	if _, err := f.Seek(fromMs*bytesPerMs, io.SeekStart); err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, s.url+"/transcribe", f)
	if err != nil {
		return err
	}
	req.ContentLength = left
	req.Header.Set("Content-Type", "application/octet-stream")
	res, err := s.http.Do(req)
	if err != nil {
		return fmt.Errorf("speech service: %w", err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return fmt.Errorf("speech service answered %s", res.Status)
	}
	lines := bufio.NewScanner(res.Body)
	for lines.Scan() {
		var r reply
		if err := json.Unmarshal(lines.Bytes(), &r); err != nil {
			return fmt.Errorf("speech service: %w", err)
		}
		switch {
		case r.Error != "":
			return errors.New("speech service: " + r.Error)
		case r.Done:
			return nil
		default:
			r.StartMs += fromMs
			r.EndMs += fromMs
			word(r.Heard)
		}
	}
	if err := lines.Err(); err != nil {
		return fmt.Errorf("speech service: %w", err)
	}
	return errors.New("speech service stopped before the end; check its log and retry")
}
