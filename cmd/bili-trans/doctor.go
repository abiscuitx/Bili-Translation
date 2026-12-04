package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"bili-trans/internal/config"
	"bili-trans/internal/launchd"
	"bili-trans/internal/proxy"
)

var errLocalUnavailable = errors.New("could not reach the local proxy")

type endpoints struct {
	HealthURL    string            `json:"health_url"`
	BaseURL      string            `json:"base_url"`
	ChatURL      string            `json:"chat_url"`
	DefaultModel string            `json:"default_model"`
	VSCode       map[string]string `json:"vscode"`
}

func connection(cfg config.Config) endpoints {
	base := cfg.LocalURL() + "/v1"
	return endpoints{
		HealthURL: cfg.LocalURL() + "/health", BaseURL: base, ChatURL: base + "/chat/completions",
		DefaultModel: cfg.DefaultModel,
		VSCode: map[string]string{
			"markdownTranslation.provider":       "openai",
			"markdownTranslation.openai.baseUrl": base,
			"markdownTranslation.openai.model":   cfg.DefaultModel,
			"markdownTranslation.targetLanguage": "Simplified Chinese",
		},
	}
}

func printSnippets(c endpoints, asJSON bool) error {
	encoder := json.NewEncoder(os.Stdout)
	encoder.SetIndent("", "  ")
	if asJSON {
		return encoder.Encode(c)
	}
	fmt.Printf("Immersive Translate (OpenAI)\n  API URL: %s\n  API Key: index\n  Model: %s\n\n", c.ChatURL, c.DefaultModel)
	fmt.Println("VS Code Markdown Translation Preview (settings.json)")
	return encoder.Encode(c.VSCode)
}

func doctor(cfg config.Config, manager launchd.Manager) error {
	c := connection(cfg)
	fmt.Printf("bili-trans doctor %s\n\n", proxy.Version)
	health := &proxy.Health{}
	start := time.Now()
	err := probeHealth(c.HealthURL, health)
	localOK := err == nil && health.Status == "ok" && health.Version != "" && health.Listen != "" && health.DefaultModel != ""
	if localOK {
		fmt.Printf("[OK]   Local health %s (%s)\n", c.HealthURL, elapsed(start))
	} else {
		fmt.Printf("[FAIL] Local health %s (%s): %s\n", c.HealthURL, elapsed(start), probeMessage(err, "unexpected health response"))
	}

	state, launchErr := manager.Status()
	managedOK := launchErr == nil && state.Installed && state.Running
	if launchErr != nil {
		fmt.Printf("[FAIL] launchd: %s\n", launchErr)
	} else {
		fmt.Printf("[%s] launchd: plist installed=%s, job loaded=%s, process running=%s\n",
			tag(managedOK), yesNo(state.Installed), yesNo(state.Loaded), yesNo(state.Running))
	}

	upstreamOK := false
	if localOK {
		start = time.Now()
		var result struct {
			Choices []struct {
				Message struct {
					Content string `json:"content"`
				} `json:"message"`
			} `json:"choices"`
		}
		err := probe(http.MethodPost, c.ChatURL,
			`{"messages":[{"role":"user","content":"Translate to Chinese: Hello"}],"stream":false}`,
			time.Duration(cfg.TimeoutSec)*time.Second, &result)
		switch {
		case err != nil:
			fmt.Printf("[FAIL] Upstream through proxy (%s): %s\n", elapsed(start), err)
		case len(result.Choices) == 0 || strings.TrimSpace(result.Choices[0].Message.Content) == "":
			fmt.Printf("[FAIL] Upstream through proxy (%s): missing translation\n", elapsed(start))
		case containsThinking(result.Choices[0].Message.Content):
			fmt.Printf("[FAIL] Upstream through proxy (%s): thinking tag detected\n", elapsed(start))
		default:
			upstreamOK = true
			fmt.Printf("[OK]   Upstream through proxy (%s): translation received, no thinking tag\n", elapsed(start))
		}
	} else {
		fmt.Println("[SKIP] Upstream through proxy: local health check failed")
	}

	fmt.Println()
	if err := printSnippets(c, false); err != nil {
		return err
	}
	if !localOK || !managedOK || !upstreamOK {
		return errDoctor
	}
	return nil
}

func probeHealth(endpoint string, health *proxy.Health) error {
	deadline := time.Now().Add(1500 * time.Millisecond)
	for {
		remaining := time.Until(deadline)
		if remaining <= 0 {
			return errLocalUnavailable
		}
		err := probe(http.MethodGet, endpoint, "", remaining, health)
		if !errors.Is(err, errLocalUnavailable) || time.Until(deadline) < 75*time.Millisecond {
			return err
		}
		time.Sleep(75 * time.Millisecond)
	}
}

func probe(method, endpoint, body string, timeout time.Duration, target any) error {
	// Local probes deliberately bypass environment proxies and never follow redirects.
	client := &http.Client{
		Timeout: timeout, Transport: &http.Transport{DisableKeepAlives: true},
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
	req, err := http.NewRequest(method, endpoint, strings.NewReader(body))
	if err != nil {
		return errors.New("invalid local URL")
	}
	if method == http.MethodPost {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := client.Do(req)
	if err != nil {
		var timeoutError interface{ Timeout() bool }
		if errors.As(err, &timeoutError) && timeoutError.Timeout() {
			return errors.New("request timed out")
		}
		return errLocalUnavailable
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(target); err != nil {
		return errors.New("invalid response JSON")
	}
	return nil
}

func containsThinking(content string) bool {
	content = strings.ToLower(content)
	return strings.Contains(content, "<think>") || strings.Contains(content, "</think>")
}

func elapsed(start time.Time) time.Duration { return time.Since(start).Round(time.Millisecond) }

func probeMessage(err error, fallback string) string {
	if err != nil {
		return err.Error()
	}
	return fallback
}

func tag(ok bool) string {
	if ok {
		return "OK"
	}
	return "FAIL"
}

func yesNo(ok bool) string {
	if ok {
		return "yes"
	}
	return "no"
}

func safeServerLogger() *log.Logger {
	return log.New(io.Discard, "", 0)
}
