package proxy

import (
	"bufio"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"bili-trans/internal/config"
)

func getHealth(t *testing.T, h http.Handler) Health {
	t.Helper()
	r := httptest.NewRecorder()
	h.ServeHTTP(r, httptest.NewRequest(http.MethodGet, "/health", nil))
	var health Health
	if err := json.Unmarshal(r.Body.Bytes(), &health); r.Code != 200 || err != nil {
		t.Fatalf("health failed: HTTP %d, %v", r.Code, err)
	}
	return health
}

func TestCORSHealthAndModels(t *testing.T) {
	h := New(config.Defaults())
	for _, path := range []string{"/health", "/v1/models", chatPath, "/v1/other"} {
		r := httptest.NewRecorder()
		h.ServeHTTP(r, httptest.NewRequest(http.MethodOptions, path, nil))
		if r.Code != 204 || r.Body.Len() != 0 ||
			r.Header().Get("Access-Control-Allow-Origin") != "*" ||
			r.Header().Get("Access-Control-Allow-Methods") != "GET, POST, OPTIONS" ||
			r.Header().Get("Access-Control-Allow-Headers") != "Content-Type, Authorization, X-Requested-With, X-Enable-Thinking" {
			t.Errorf("invalid preflight for %s: %d %v", path, r.Code, r.Header())
		}
	}

	r := httptest.NewRecorder()
	h.ServeHTTP(r, httptest.NewRequest(http.MethodGet, "/health", nil))
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(r.Body.Bytes(), &fields); err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"status", "version", "listen", "default_model", "active_requests", "max_concurrency", "total_requests", "failed_requests", "retried_requests", "uptime_sec"} {
		if _, ok := fields[key]; !ok {
			t.Errorf("missing health field %s", key)
		}
	}
	health := getHealth(t, h)
	if health.Status != "ok" || health.Version != Version || health.Listen != "127.0.0.1:18080" ||
		health.DefaultModel != "Index-Translate-35B-A3B" || health.MaxConcurrency != 3 || health.ActiveRequests != 0 {
		t.Errorf("unexpected health: %+v", health)
	}

	r = httptest.NewRecorder()
	h.ServeHTTP(r, httptest.NewRequest(http.MethodGet, "/v1/models", nil))
	var list struct {
		Object string
		Data   []struct {
			ID, Object string
			Created    int64
			OwnedBy    string `json:"owned_by"`
		}
	}
	expected := []string{"Index-Translate-35B-A3B", "Index-Translate-9B", "Index-Translate-2B", "Index-Nailong-9B"}
	if err := json.Unmarshal(r.Body.Bytes(), &list); err != nil || r.Code != 200 || list.Object != "list" || len(list.Data) != len(expected) {
		t.Fatalf("invalid models response: %d %s", r.Code, r.Body)
	}
	for i, entry := range list.Data {
		if entry.ID != expected[i] || entry.Object != "model" || entry.Created <= 0 || entry.OwnedBy == "" {
			t.Errorf("invalid model: %+v", entry)
		}
	}
}

func TestSSEFlushesBeforeUpstreamCompletes(t *testing.T) {
	const first = "data: {\"test\":1}\n\n"
	const last = "data: [DONE]\n\n"
	release := make(chan struct{})
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		_, _ = io.WriteString(w, first)
		w.(http.Flusher).Flush()
		select {
		case <-release:
			_, _ = io.WriteString(w, last)
		case <-r.Context().Done():
		}
	}))
	defer upstream.Close()
	cfg := config.Defaults()
	cfg.UpstreamBaseURL = upstream.URL + "/v1"
	local := httptest.NewServer(New(cfg))
	defer local.Close()
	client := local.Client()
	client.Timeout = 3 * time.Second
	resp, err := client.Post(local.URL+chatPath, "application/json", strings.NewReader(`{"stream":true}`))
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	reader := bufio.NewReader(resp.Body)
	firstBytes := make([]byte, len(first))
	if _, err := io.ReadFull(reader, firstBytes); err != nil || string(firstBytes) != first {
		t.Fatalf("first event = %q, err = %v", firstBytes, err)
	}
	close(release)
	tail, err := io.ReadAll(reader)
	if err != nil || string(tail) != last || resp.Header.Get("Content-Type") != "text/event-stream" {
		t.Fatalf("tail = %q, headers = %v, err = %v", tail, resp.Header, err)
	}
}
