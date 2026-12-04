package proxy

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"bili-trans/internal/config"
)

const chatPath = "/v1/chat/completions"

func TestUpstreamRequest(t *testing.T) {
	tests := []struct {
		name, authorization, thinking, model, wantAuth, wantModel, wantTemperature string
		zeroTemp, wantThinking                                                     bool
	}{
		{"missing auth", "", "", "", "Bearer index", "custom-model", "0.0", true, false},
		{"empty bearer", "Bearer ", "false", "", "Bearer index", "custom-model", "0.0", true, false},
		{"explicit opt-in", "  Bearer custom  ", "true", "selected", "Bearer custom", "selected", "0.7", false, true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method != http.MethodPost || r.URL.Path != chatPath {
					t.Errorf("unexpected upstream request: %s %s", r.Method, r.URL.Path)
				}
				for key, expected := range map[string]string{
					"User-Agent": "Index-Translate-Client/1.0", "Authorization": tc.wantAuth,
					"Content-Type": "application/json", "Origin": "", "Referer": "", "Cookie": "",
					"Sec-Fetch-Site": "", "Sec-Ch-Ua-Platform": "", "X-Forwarded-For": "", "X-Enable-Thinking": "",
				} {
					if actual := r.Header.Get(key); actual != expected {
						t.Errorf("%s = %q, want %q", key, actual, expected)
					}
				}
				var fields map[string]json.RawMessage
				if err := json.NewDecoder(r.Body).Decode(&fields); err != nil {
					t.Errorf("decode upstream request: %v", err)
					return
				}
				kwargs := `{"enable_thinking":false}`
				if tc.wantThinking {
					kwargs = `{"enable_thinking":true,"extra":1}`
				}
				for key, expected := range map[string]string{
					"model": `"` + tc.wantModel + `"`, "temperature": tc.wantTemperature,
					"chat_template_kwargs": kwargs, "messages": `[{"role":"user","content":"Hello"}]`,
					"seed": "9007199254740993", "stream": "false", "top_p": "0.9",
				} {
					if actual := string(fields[key]); actual != expected {
						t.Errorf("%s = %s, want %s", key, actual, expected)
					}
				}
				w.Header().Set("Content-Type", "application/json")
				_, _ = w.Write([]byte(`{"choices":[]}`))
			}))
			defer upstream.Close()
			cfg := config.Defaults()
			cfg.UpstreamBaseURL = upstream.URL + "/v1/"
			cfg.DefaultModel, cfg.ForceZeroTemp = "custom-model", tc.zeroTemp
			body := `{"model":"` + tc.model + `","stream":false,"temperature":0.7,"top_p":0.9,
				"seed":9007199254740993,"messages":[{"role":"user","content":"Hello"}],
				"chat_template_kwargs":{"enable_thinking":true,"extra":1}}`
			req := httptest.NewRequest(http.MethodPost, chatPath, strings.NewReader(body))
			if tc.authorization != "" {
				req.Header.Set("Authorization", tc.authorization)
			}
			req.Header.Set("X-Enable-Thinking", tc.thinking)
			for _, h := range []string{"Origin", "Referer", "Cookie", "Sec-Fetch-Site", "Sec-Ch-Ua-Platform", "X-Forwarded-For"} {
				req.Header.Set(h, "private")
			}
			resp := httptest.NewRecorder()
			New(cfg).ServeHTTP(resp, req)
			if resp.Code != http.StatusOK || resp.Body.String() != `{"choices":[]}` {
				t.Fatalf("unexpected response: %d %s", resp.Code, resp.Body)
			}
		})
	}
}

func TestRejectsInvalidRequest(t *testing.T) {
	handler := New(config.Defaults())
	for _, body := range []string{`null`, `[]`, `{} {}`, `{"model":3}`, `{"stream":"true"}`} {
		resp := httptest.NewRecorder()
		handler.ServeHTTP(resp, httptest.NewRequest(http.MethodPost, chatPath, strings.NewReader(body)))
		if resp.Code != http.StatusBadRequest {
			t.Errorf("body %q: got HTTP %d", body, resp.Code)
		}
	}
}
