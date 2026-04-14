package cloud

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// RTDB is a thin Firebase Realtime Database client. It implements the REST
// surface (GET/PUT/PATCH/POST/DELETE returning JSON) plus the Server-Sent
// Events listen protocol used by non-JS clients for real-time updates.
type RTDB struct {
	cfg  Config
	auth *Auth
	http *http.Client
}

// NewRTDB wires a new RTDB client.
func NewRTDB(cfg Config, auth *Auth, hc *http.Client) *RTDB {
	if hc == nil {
		hc = &http.Client{Timeout: 30 * time.Second}
	}
	return &RTDB{cfg: cfg, auth: auth, http: hc}
}

// buildURL composes a path URL. Path is relative (no leading slash).
func (r *RTDB) buildURL(ctx context.Context, path string, params url.Values) (string, error) {
	tok, err := r.auth.IDToken(ctx)
	if err != nil {
		return "", err
	}
	u, err := url.Parse(r.cfg.DatabaseURL)
	if err != nil {
		return "", err
	}
	u.Path = "/" + strings.TrimLeft(path, "/") + ".json"
	q := u.Query()
	if params != nil {
		for k, vs := range params {
			for _, v := range vs {
				q.Add(k, v)
			}
		}
	}
	q.Set("auth", tok)
	u.RawQuery = q.Encode()
	return u.String(), nil
}

// Get reads the JSON value at path into out.
func (r *RTDB) Get(ctx context.Context, path string, out any) error {
	return r.do(ctx, "GET", path, nil, out)
}

// Put overwrites the JSON value at path.
func (r *RTDB) Put(ctx context.Context, path string, body any) error {
	return r.do(ctx, "PUT", path, body, nil)
}

// Patch merges keys at path (does not replace siblings).
func (r *RTDB) Patch(ctx context.Context, path string, body any) error {
	return r.do(ctx, "PATCH", path, body, nil)
}

// Push appends a child under path with an auto-generated key; returns the key.
func (r *RTDB) Push(ctx context.Context, path string, body any) (string, error) {
	var resp struct {
		Name string `json:"name"`
	}
	if err := r.do(ctx, "POST", path, body, &resp); err != nil {
		return "", err
	}
	return resp.Name, nil
}

// Remove deletes the value at path.
func (r *RTDB) Remove(ctx context.Context, path string) error {
	return r.do(ctx, "DELETE", path, nil, nil)
}

func (r *RTDB) do(ctx context.Context, method, path string, body any, out any) error {
	u, err := r.buildURL(ctx, path, nil)
	if err != nil {
		return err
	}
	var rdr io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return err
		}
		rdr = strings.NewReader(string(b))
	}
	req, err := http.NewRequestWithContext(ctx, method, u, rdr)
	if err != nil {
		return err
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := r.http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	data, _ := io.ReadAll(resp.Body)
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("rtdb %s %s: %d: %s", method, path, resp.StatusCode, string(data))
	}
	if out == nil || len(data) == 0 || string(data) == "null\n" || string(data) == "null" {
		return nil
	}
	return json.Unmarshal(data, out)
}

// SSEEvent is one parsed Server-Sent Event from an RTDB listen stream.
// Data carries {"path":"/...","data":...} for put/patch events.
type SSEEvent struct {
	Event string          // "put" | "patch" | "keep-alive" | "auth_revoked" | "cancel"
	Path  string          // logical path inside the listened subtree
	Data  json.RawMessage // value at Path (for put: new value, for patch: merged keys)
}

// Listen opens a long-lived SSE stream on path and emits events until ctx ends
// or the stream errors terminally. The returned channel is closed on exit.
// Transient errors reconnect with exponential backoff.
func (r *RTDB) Listen(ctx context.Context, path string) <-chan SSEResult {
	out := make(chan SSEResult, 16)
	go func() {
		defer close(out)
		backoff := time.Second
		for {
			if ctx.Err() != nil {
				return
			}
			err := r.runListen(ctx, path, out)
			if ctx.Err() != nil {
				return
			}
			// Emit error and back off.
			select {
			case out <- SSEResult{Err: err}:
			case <-ctx.Done():
				return
			}
			select {
			case <-time.After(backoff):
			case <-ctx.Done():
				return
			}
			if backoff < 30*time.Second {
				backoff *= 2
			}
		}
	}()
	return out
}

// SSEResult is an event or a (recoverable) error from Listen.
type SSEResult struct {
	Event SSEEvent
	Err   error
}

func (r *RTDB) runListen(ctx context.Context, path string, out chan<- SSEResult) error {
	u, err := r.buildURL(ctx, path, nil)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, "GET", u, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Accept", "text/event-stream")
	req.Header.Set("Cache-Control", "no-cache")
	// Don't inherit the short timeout for streaming reads.
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		b, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("rtdb listen %s: %d: %s", path, resp.StatusCode, string(b))
	}

	return parseSSE(ctx, resp.Body, out)
}

// parseSSE reads an event-stream body and emits events to out. Exits on ctx
// cancellation or stream EOF/error.
func parseSSE(ctx context.Context, body io.Reader, out chan<- SSEResult) error {
	scanner := bufio.NewScanner(body)
	scanner.Buffer(make([]byte, 0, 64*1024), 4*1024*1024)

	var event string
	var data strings.Builder

	flush := func() {
		if event == "" {
			return
		}
		payload := strings.TrimSpace(data.String())
		data.Reset()
		defer func() { event = "" }()

		ev := SSEEvent{Event: event}
		if event == "keep-alive" || event == "auth_revoked" || event == "cancel" {
			select {
			case out <- SSEResult{Event: ev}:
			case <-ctx.Done():
			}
			return
		}
		// put/patch payload: {"path": "...", "data": ...}
		var wrap struct {
			Path string          `json:"path"`
			Data json.RawMessage `json:"data"`
		}
		if err := json.Unmarshal([]byte(payload), &wrap); err == nil {
			ev.Path = wrap.Path
			ev.Data = wrap.Data
		}
		select {
		case out <- SSEResult{Event: ev}:
		case <-ctx.Done():
		}
	}

	for scanner.Scan() {
		line := scanner.Text()
		if line == "" {
			flush()
			continue
		}
		if strings.HasPrefix(line, ":") {
			continue // SSE comment
		}
		if strings.HasPrefix(line, "event:") {
			event = strings.TrimSpace(strings.TrimPrefix(line, "event:"))
		} else if strings.HasPrefix(line, "data:") {
			if data.Len() > 0 {
				data.WriteByte('\n')
			}
			data.WriteString(strings.TrimPrefix(line, "data:"))
		}
	}
	// End of stream: flush whatever remains.
	flush()
	return scanner.Err()
}
