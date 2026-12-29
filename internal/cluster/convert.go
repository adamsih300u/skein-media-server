package cluster

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"

	"github.com/adamsih300u/skein/internal/convert"
)

// Converter runs conversions (ADR 0074). It sends each file to a free worker,
// AMD64 first. It has no local fallback: a conversion runs for hours and
// would compete with the server's own work.
type Converter struct{ Pool *Pool }

// Ready implements convert.Engine. A file waits while every worker is busy or
// converting (ADR 0096).
func (c Converter) Ready(context.Context) bool {
	free, _ := c.Pool.analysts(TaskConvert, (*member).enabled)
	return len(free) > 0
}

// Convert implements convert.Engine.
func (c Converter) Convert(ctx context.Context, req convert.Request) (convert.Reply, error) {
	free, _ := c.Pool.analysts(TaskConvert, (*member).enabled)
	for _, m := range free {
		rep, err := m.convert(ctx, req)
		if !errors.Is(err, errBusy) {
			return rep, err
		}
	}
	return convert.Reply{}, convert.ErrMoved
}

// convertLine is one line of the worker's answer: progress, then a reply or
// an error.
type convertLine struct {
	Progress *float64        `json:"progress,omitempty"`
	Status   *convert.Status `json:"status,omitempty"`
	Reply    *convert.Reply  `json:"reply,omitempty"`
	Error    string          `json:"error,omitempty"`
}

func (m *member) convert(parent context.Context, req convert.Request) (convert.Reply, error) {
	var rep convert.Reply
	err := m.occupy(parent, TaskConvert, func(ctx context.Context) error {
		if req.Started != nil {
			req.Started(m.name)
		}
		body, err := json.Marshal(req)
		if err != nil {
			return err
		}
		hr, err := http.NewRequestWithContext(ctx, http.MethodPost, ConvertPath, bytes.NewReader(body))
		if err != nil {
			return err
		}
		resp, err := m.do(hr)
		if err != nil {
			return err
		}
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			return fmt.Errorf("worker answered %d", resp.StatusCode)
		}
		return readConvert(resp, req, &rep)
	})
	switch {
	case errors.Is(err, errYielded):
		return convert.Reply{}, convert.ErrMoved // a video started here
	case errors.Is(err, errBusy):
		return convert.Reply{}, err
	case err != nil:
		var said workerSaid
		if errors.As(err, &said) {
			return convert.Reply{}, fmt.Errorf("worker %s: %s", m.name, string(said))
		}
		return convert.Reply{}, fmt.Errorf("%w: worker %s: %v", convert.ErrMoved, m.name, err)
	}
	rep.Node = m.name
	return rep, nil
}

// workerSaid is an error the worker reported: the file is at fault.
type workerSaid string

func (e workerSaid) Error() string { return string(e) }

func readConvert(resp *http.Response, req convert.Request, rep *convert.Reply) error {
	sc := bufio.NewScanner(resp.Body)
	sc.Buffer(nil, 1<<20)
	for sc.Scan() {
		var l convertLine
		if err := json.Unmarshal(sc.Bytes(), &l); err != nil {
			return err
		}
		switch {
		case l.Error != "":
			return workerSaid(l.Error)
		case l.Reply != nil:
			*rep = *l.Reply
			return nil
		case l.Status != nil && req.Status != nil:
			req.Status(*l.Status)
		case l.Progress != nil && req.Progress != nil:
			req.Progress(*l.Progress)
		}
	}
	if err := sc.Err(); err != nil {
		return err
	}
	return errors.New("the worker closed the connection before it finished")
}

// serveConvert is the worker side of ADR 0074: convert the file on this
// worker's mount and stream progress, then the reply.
func serveConvert(e convert.Engine) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req convert.Request
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<16)).Decode(&req); err != nil || req.Path == "" {
			http.Error(w, "bad conversion request", http.StatusBadRequest)
			return
		}
		if e == nil {
			http.Error(w, "this worker does not convert files", http.StatusServiceUnavailable)
			return
		}
		w.Header().Set("Content-Type", "application/x-ndjson")
		enc, flush := json.NewEncoder(w), func() {
			if f, ok := w.(http.Flusher); ok {
				f.Flush()
			}
		}
		last := -1.0
		req.Progress = func(f float64) {
			if f-last < 0.005 {
				return
			}
			last = f
			_ = enc.Encode(convertLine{Progress: &f})
			flush()
		}
		req.Status = func(s convert.Status) {
			_ = enc.Encode(convertLine{Status: &s})
			flush()
		}
		rep, err := e.Convert(r.Context(), req)
		if err != nil {
			_ = enc.Encode(convertLine{Error: err.Error()})
		} else {
			_ = enc.Encode(convertLine{Reply: &rep})
		}
		flush()
	}
}
