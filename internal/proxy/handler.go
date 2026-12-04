package proxy

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"strings"
	"sync/atomic"
	"time"

	"bili-trans/internal/config"
)

const Version = "0.1.1"

var models = [...]string{"Index-Translate-35B-A3B", "Index-Translate-9B", "Index-Translate-2B", "Index-Nailong-9B"}

type server struct {
	cfg     config.Config
	client  *http.Client
	slots   limiter
	started time.Time
	active  atomic.Int64
	total   atomic.Uint64
	failed  atomic.Uint64
	retried atomic.Uint64
}

type Health struct {
	Status          string `json:"status"`
	Version         string `json:"version"`
	Listen          string `json:"listen"`
	DefaultModel    string `json:"default_model"`
	ActiveRequests  int64  `json:"active_requests"`
	MaxConcurrency  int    `json:"max_concurrency"`
	TotalRequests   uint64 `json:"total_requests"`
	FailedRequests  uint64 `json:"failed_requests"`
	RetriedRequests uint64 `json:"retried_requests"`
	UptimeSec       int64  `json:"uptime_sec"`
}

func New(cfg config.Config) http.Handler {
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.MaxIdleConns = cfg.MaxConcurrency
	transport.MaxIdleConnsPerHost = cfg.MaxConcurrency
	return &server{
		cfg: cfg, slots: make(limiter, cfg.MaxConcurrency), started: time.Now(),
		client: &http.Client{
			Transport:     transport,
			CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
		},
	}
}

func (s *server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path == "/health" || strings.HasPrefix(r.URL.Path, "/v1/") {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, X-Requested-With, X-Enable-Thinking")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
	}

	var method string
	var handle http.HandlerFunc
	switch r.URL.Path {
	case "/health":
		method, handle = http.MethodGet, s.health
	case "/v1/models":
		method, handle = http.MethodGet, modelList
	case "/v1/chat/completions":
		method, handle = http.MethodPost, s.chat
	default:
		writeError(w, http.StatusNotFound, "route not found")
		return
	}
	if r.Method != method {
		w.Header().Set("Allow", method+", OPTIONS")
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	handle(w, r)
}

func (s *server) health(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, Health{
		Status: "ok", Version: Version, Listen: s.cfg.Listen, DefaultModel: s.cfg.DefaultModel,
		ActiveRequests: s.active.Load(), MaxConcurrency: s.cfg.MaxConcurrency, TotalRequests: s.total.Load(),
		FailedRequests: s.failed.Load(), RetriedRequests: s.retried.Load(),
		UptimeSec: int64(time.Since(s.started) / time.Second),
	})
}

func modelList(w http.ResponseWriter, _ *http.Request) {
	type model struct {
		ID      string `json:"id"`
		Object  string `json:"object"`
		Created int64  `json:"created"`
		OwnedBy string `json:"owned_by"`
	}
	list := make([]model, 0, len(models))
	for _, id := range models {
		list = append(list, model{ID: id, Object: "model", Created: 1727712000, OwnedBy: "index-translate"})
	}
	writeJSON(w, http.StatusOK, struct {
		Object string  `json:"object"`
		Data   []model `json:"data"`
	}{Object: "list", Data: list})
}

func (s *server) chat(w http.ResponseWriter, r *http.Request) {
	s.total.Add(1)
	started := time.Now()
	success := false
	defer func() {
		if !success {
			s.failed.Add(1)
		}
	}()

	// Consume the body before queuing so net/http can detect a disconnect while waiting.
	r.Body = http.MaxBytesReader(w, r.Body, maxRequestBytes)
	data, stream, err := normalize(r.Body, s.cfg.DefaultModel, s.cfg.ForceZeroTemp,
		strings.EqualFold(strings.TrimSpace(r.Header.Get("X-Enable-Thinking")), "true"))
	if err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			writeError(w, http.StatusRequestEntityTooLarge, "request exceeds 4 MiB")
		} else {
			writeError(w, http.StatusBadRequest, "invalid chat request JSON")
		}
		return
	}

	clientContext := r.Context()
	if s.slots.acquire(clientContext) != nil {
		return
	}
	defer s.slots.release()
	s.active.Add(1)
	defer s.active.Add(-1)

	ctx, cancel := context.WithTimeout(clientContext, time.Duration(s.cfg.TimeoutSec)*time.Second)
	defer cancel()
	r = r.WithContext(ctx)
	endpoint := strings.TrimRight(s.cfg.UpstreamBaseURL, "/") + "/chat/completions"
	for attempt := 0; ; attempt++ {
		if attempt > 0 {
			if waitRetry(ctx, retryDelays[attempt-1]) != nil {
				break
			}
			s.retried.Add(1)
		}
		req, err := upstreamRequest(r, endpoint, data, stream)
		if err != nil {
			break
		}
		resp, err := s.client.Do(req)
		canRetry := attempt < len(retryDelays)
		if err != nil {
			if canRetry && retryConnection(err) {
				continue
			}
			break
		}
		if canRetry && retryStatus(resp.StatusCode) {
			resp.Body.Close()
			continue
		}
		status := resp.StatusCode
		committed, err := forward(w, resp, stream && status >= 200 && status < 300)
		resp.Body.Close()
		if err != nil {
			if committed {
				if clientContext.Err() == nil {
					log.Printf("upstream response interrupted after %s", time.Since(started).Round(time.Millisecond))
				}
				panic(http.ErrAbortHandler)
			}
			if canRetry && retryConnection(err) {
				continue
			}
			break
		}
		success = status >= 200 && status < 300
		if !success {
			log.Printf("upstream HTTP %d after %s", status, time.Since(started).Round(time.Millisecond))
		}
		return
	}
	if errors.Is(ctx.Err(), context.DeadlineExceeded) && clientContext.Err() == nil {
		log.Printf("upstream request timed out after %s", time.Since(started).Round(time.Millisecond))
		writeError(w, http.StatusGatewayTimeout, "upstream request timed out")
	} else if ctx.Err() == nil {
		log.Printf("upstream request failed after %s", time.Since(started).Round(time.Millisecond))
		writeError(w, http.StatusBadGateway, "upstream request failed")
	}
}

func forward(w http.ResponseWriter, resp *http.Response, stream bool) (committed bool, err error) {
	controller := http.NewResponseController(w)
	defer controller.SetWriteDeadline(time.Time{})
	if !stream {
		const maxResponseBytes = 8 << 20
		data, err := io.ReadAll(io.LimitReader(resp.Body, maxResponseBytes+1))
		if err != nil {
			return false, err
		}
		if len(data) > maxResponseBytes {
			return false, errors.New("upstream response too large")
		}
		_ = controller.SetWriteDeadline(time.Now().Add(10 * time.Second))
		responseHeaders(w, resp, false)
		_, err = w.Write(data)
		return true, err
	}

	var chunk [4096]byte
	for {
		n, readErr := resp.Body.Read(chunk[:])
		if n != 0 {
			_ = controller.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if !committed {
				responseHeaders(w, resp, true)
				committed = true
			}
			if _, err := w.Write(chunk[:n]); err != nil {
				return true, err
			}
			if err := controller.Flush(); err != nil {
				return true, err
			}
		}
		if readErr == io.EOF {
			if !committed {
				responseHeaders(w, resp, true)
			}
			return true, nil
		}
		if readErr != nil {
			return committed, readErr
		}
	}
}

func responseHeaders(w http.ResponseWriter, resp *http.Response, stream bool) {
	if ct := resp.Header.Get("Content-Type"); ct != "" {
		w.Header().Set("Content-Type", ct)
	} else if stream {
		w.Header().Set("Content-Type", "text/event-stream")
	} else {
		w.Header().Set("Content-Type", "application/json")
	}
	if stream {
		w.Header().Set("Cache-Control", "no-cache")
	}
	if value := resp.Header.Get("Retry-After"); value != "" {
		w.Header().Set("Retry-After", value)
	}
	w.WriteHeader(resp.StatusCode)
}

func writeError(w http.ResponseWriter, status int, message string) {
	kind := "invalid_request_error"
	if status >= 500 {
		kind = "api_error"
	}
	writeJSON(w, status, map[string]map[string]string{"error": {"message": message, "type": kind}})
}

func writeJSON(w http.ResponseWriter, status int, object any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(object)
}
