package cluster

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

// Remote is the worker side of a heartbeat: it reports over HTTP to the api
// process, so a worker holds no database connection (ADR 0043).
type Remote struct {
	APIURL string // base URL of an api process, no trailing slash
	Secret string
	Client *http.Client
	// OnConfig receives the settings the api process answers with.
	OnConfig func(Config)
}

// NewRemote returns a Remote with a short request timeout.
func NewRemote(apiURL, secret string, onConfig func(Config)) *Remote {
	return &Remote{APIURL: apiURL, Secret: secret, Client: &http.Client{Timeout: 10 * time.Second}, OnConfig: onConfig}
}

// Send reports w and applies the settings in the answer.
func (r *Remote) Send(ctx context.Context, w Worker) error {
	body, err := json.Marshal(w)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, r.APIURL+WorkersPath, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+r.Secret)
	req.Header.Set("Content-Type", "application/json")
	resp, err := r.Client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		msg, _ := io.ReadAll(io.LimitReader(resp.Body, 256))
		return fmt.Errorf("api answered %d: %s", resp.StatusCode, bytes.TrimSpace(msg))
	}
	var cfg Config
	if err := json.NewDecoder(resp.Body).Decode(&cfg); err != nil {
		return fmt.Errorf("api sent no settings: %w", err)
	}
	if r.OnConfig != nil {
		r.OnConfig(cfg)
	}
	return nil
}
