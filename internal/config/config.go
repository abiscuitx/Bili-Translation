package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

type Config struct {
	Listen          string `json:"listen"`
	UpstreamBaseURL string `json:"upstream_base_url"`
	DefaultModel    string `json:"default_model"`
	MaxConcurrency  int    `json:"max_concurrency"`
	ForceZeroTemp   bool   `json:"force_zero_temp"`
	TimeoutSec      int    `json:"timeout_sec"`
}

func Defaults() Config {
	return Config{
		Listen: "127.0.0.1:18080", UpstreamBaseURL: "https://index-translate.bilibili.com/v1",
		DefaultModel: "Index-Translate-35B-A3B", MaxConcurrency: 3, ForceZeroTemp: true, TimeoutSec: 120,
	}
}

func Path(home string) string {
	return filepath.Join(home, ".config", "bili-trans", "config.json")
}

func Load(path string) (Config, error) {
	cfg := Defaults()
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return cfg, nil
	}
	if err != nil {
		return cfg, fmt.Errorf("read config: %w", err)
	}
	if value := strings.TrimSpace(string(data)); !strings.HasPrefix(value, "{") {
		return cfg, errors.New("config must be a JSON object")
	}
	if json.Unmarshal(data, &cfg) != nil {
		return cfg, errors.New("invalid config JSON or field type")
	}
	return cfg, cfg.Validate()
}

func (c Config) Validate() error {
	host, port, err := net.SplitHostPort(c.Listen)
	if err != nil || host == "" || strings.ContainsAny(host, " /?#@%\t\n\r") {
		return errors.New("listen must include an explicit host and port")
	}
	p, err := strconv.Atoi(port)
	if err != nil || p < 1 || p > 65535 {
		return errors.New("listen port must be between 1 and 65535")
	}
	u, err := url.Parse(c.UpstreamBaseURL)
	if err != nil || (u.Scheme != "https" && u.Scheme != "http") || u.Hostname() == "" ||
		u.User != nil || u.RawQuery != "" || u.ForceQuery || u.Fragment != "" {
		return errors.New("upstream_base_url must be an HTTP(S) base URL without credentials, a query or a fragment")
	}
	if strings.TrimSpace(c.DefaultModel) == "" {
		return errors.New("default_model must be nonempty")
	}
	if c.MaxConcurrency < 1 || c.MaxConcurrency > 5 {
		return errors.New("max_concurrency must be between 1 and 5")
	}
	if c.TimeoutSec < 1 || uint64(c.TimeoutSec) > uint64(1<<63-1)/1_000_000_000 {
		return errors.New("timeout_sec must be a positive number of seconds within the supported duration")
	}
	return nil
}

func (c Config) LocalURL() string {
	host, port, _ := net.SplitHostPort(c.Listen)
	switch host {
	case "0.0.0.0":
		host = "127.0.0.1"
	case "::":
		host = "::1"
	}
	return (&url.URL{Scheme: "http", Host: net.JoinHostPort(host, port)}).String()
}

func Init(path string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return err
	}
	data, err := json.MarshalIndent(Defaults(), "", "  ")
	if err != nil {
		return err
	}
	file, err := os.CreateTemp(filepath.Dir(path), ".config-*")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	_, err = file.Write(append(data, '\n'))
	closeErr := file.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	if err := os.Link(file.Name(), path); !errors.Is(err, os.ErrExist) {
		return err
	}
	return nil
}
