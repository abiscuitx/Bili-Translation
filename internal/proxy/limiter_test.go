package proxy

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"bili-trans/internal/config"
)

func waitUntil(t *testing.T, condition func() bool) {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		if condition() {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("condition was not satisfied in time")
}

func TestConcurrentRequestsAndCancellation(t *testing.T) {
	var calls, inFlight, peak atomic.Int32
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.Copy(io.Discard, r.Body)
		if current := inFlight.Add(1); current > peak.Load() {
			for prior := peak.Load(); current > prior && !peak.CompareAndSwap(prior, current); prior = peak.Load() {
			}
		}
		defer inFlight.Add(-1)
		num := calls.Add(1)
		if num < 3 {
			<-r.Context().Done()
			return
		}
		_, _ = io.WriteString(w, "{}")
	}))
	defer upstream.Close()
	cfg := config.Defaults()
	cfg.MaxConcurrency, cfg.UpstreamBaseURL = 2, upstream.URL+"/v1"
	handler := New(cfg)
	local := httptest.NewServer(handler)
	defer local.Close()

	var workers sync.WaitGroup
	defer workers.Wait()
	request := func() context.CancelFunc {
		ctx, cancel := context.WithCancel(context.Background())
		req, err := http.NewRequestWithContext(ctx, http.MethodPost, local.URL+chatPath, strings.NewReader("{}"))
		if err != nil {
			t.Fatal(err)
		}
		client := local.Client()
		workers.Add(1)
		go func() {
			defer workers.Done()
			if resp, err := client.Do(req); err == nil {
				defer resp.Body.Close()
				_, _ = io.Copy(io.Discard, resp.Body)
			}
		}()
		return cancel
	}

	first, second := request(), request()
	defer first()
	defer second()
	waitUntil(t, func() bool { return calls.Load() == 2 })
	queued := request()
	defer queued()
	waitUntil(t, func() bool { return getHealth(t, handler).TotalRequests == 3 })
	queued()
	waitUntil(t, func() bool { return getHealth(t, handler).FailedRequests == 1 })
	if calls.Load() != 2 || peak.Load() != 2 || getHealth(t, handler).ActiveRequests != 2 {
		t.Fatalf("expected two upstream requests while slot wait was canceled")
	}
	first()
	waitUntil(t, func() bool { return getHealth(t, handler).ActiveRequests == 1 })
	final := request()
	defer final()
	waitUntil(t, func() bool { return calls.Load() == 3 })
	second()
	waitUntil(t, func() bool { return getHealth(t, handler).ActiveRequests == 0 })
}

func Test429BackoffAndCounters(t *testing.T) {
	var mu sync.Mutex
	var times []time.Time
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		mu.Lock()
		times = append(times, time.Now())
		attempt := len(times)
		mu.Unlock()
		if attempt < 3 {
			w.WriteHeader(429)
		}
		_, _ = io.WriteString(w, "{}")
	}))
	defer upstream.Close()
	cfg := config.Defaults()
	cfg.UpstreamBaseURL = upstream.URL + "/v1"
	h := New(cfg)
	resp := httptest.NewRecorder()
	h.ServeHTTP(resp, httptest.NewRequest(http.MethodPost, chatPath, strings.NewReader("{}")))
	mu.Lock()
	defer mu.Unlock()
	if resp.Code != 200 || len(times) != 3 {
		t.Fatalf("response = %d, attempts = %d", resp.Code, len(times))
	}
	for i, delay := range retryDelays {
		if observed := times[i+1].Sub(times[i]); observed < delay-20*time.Millisecond {
			t.Errorf("delay %d = %s, expected about %s", i+1, observed, delay)
		}
	}
	if health := getHealth(t, h); health.TotalRequests != 1 || health.RetriedRequests != 2 || health.FailedRequests != 0 {
		t.Fatalf("unexpected metrics: %+v", health)
	}
}

func TestNoRetryAfterStreamingBytes(t *testing.T) {
	var calls atomic.Int32
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "text/event-stream")
		_, _ = io.WriteString(w, "data: partial\n\n")
		w.(http.Flusher).Flush()
		panic(http.ErrAbortHandler)
	}))
	defer upstream.Close()
	cfg := config.Defaults()
	cfg.UpstreamBaseURL = upstream.URL + "/v1"
	h := New(cfg)
	local := httptest.NewServer(h)
	defer local.Close()
	resp, err := local.Client().Post(local.URL+chatPath, "application/json", strings.NewReader(`{"stream":true}`))
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(resp.Body)
	if string(data) != "data: partial\n\n" || err == nil {
		t.Fatalf("data = %q, err = %v", data, err)
	}
	if health := getHealth(t, h); calls.Load() != 1 || health.RetriedRequests != 0 || health.FailedRequests != 1 {
		t.Fatalf("unexpected calls/metrics: %d, %+v", calls.Load(), health)
	}
}
