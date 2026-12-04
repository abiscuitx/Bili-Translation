package proxy

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
)

const maxRequestBytes = 4 << 20

func normalize(body io.Reader, model string, zeroTemp, thinking bool) ([]byte, bool, error) {
	var fields map[string]json.RawMessage
	decoder := json.NewDecoder(body)
	if err := decoder.Decode(&fields); err != nil {
		return nil, false, err
	}
	if fields == nil {
		return nil, false, errors.New("request must be a JSON object")
	}
	if err := decoder.Decode(new(json.RawMessage)); err != io.EOF {
		if err != nil {
			return nil, false, err
		}
		return nil, false, errors.New("request must contain one JSON object")
	}
	var requestedModel string
	if value := fields["model"]; value != nil {
		if err := json.Unmarshal(value, &requestedModel); err != nil {
			return nil, false, err
		}
	}
	if strings.TrimSpace(requestedModel) == "" {
		fields["model"], _ = json.Marshal(model)
	}
	var stream bool
	if value := fields["stream"]; value != nil {
		if err := json.Unmarshal(value, &stream); err != nil {
			return nil, false, err
		}
	}
	if !thinking {
		fields["chat_template_kwargs"] = json.RawMessage(`{"enable_thinking":false}`)
	}
	if zeroTemp {
		fields["temperature"] = json.RawMessage("0.0")
	}
	data, err := json.Marshal(fields)
	return data, stream, err
}

func upstreamRequest(r *http.Request, endpoint string, data []byte, stream bool) (*http.Request, error) {
	req, err := http.NewRequestWithContext(r.Context(), http.MethodPost, endpoint, bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	auth := strings.TrimSpace(r.Header.Get("Authorization"))
	if auth == "" || strings.EqualFold(auth, "Bearer") {
		auth = "Bearer index"
	}
	req.Header.Set("Authorization", auth)
	req.Header.Set("User-Agent", "Index-Translate-Client/1.0")
	req.Header.Set("Content-Type", "application/json")
	if stream {
		req.Header.Set("Accept", "text/event-stream")
	}
	// Keep retry accounting under our control instead of making the POST replayable by Transport.
	req.GetBody = nil
	return req, nil
}
