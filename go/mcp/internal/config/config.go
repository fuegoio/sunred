// Package config loads sunred-mcp configuration: the same config file the
// sunred CLI uses (~/.config/sunred/config.json), with SUNRED_BASE_URL /
// SUNRED_TOKEN environment variables and explicit overrides on top.
package config

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"

	"github.com/fuegoio/sunred/go/sdk/sunred"
)

// DefaultBaseURL is the default API base URL used when nothing else is
// configured. It matches the CLI default and points at the hosted API;
// self-hosters override it via the config file, env, or --url.
const DefaultBaseURL = "https://api.sunred.app"

// Config holds the sunred-mcp configuration.
type Config struct {
	BaseURL string `json:"base_url"`
	Token   string `json:"token"`
}

// Overrides are explicit configuration values (e.g. from command-line
// flags). Empty fields leave lower-precedence sources in place.
type Overrides struct {
	BaseURL string
	Token   string
}

// configPath returns the path to the shared CLI config file.
func configPath() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", fmt.Errorf("user config dir: %w", err)
	}
	return filepath.Join(dir, "sunred", "config.json"), nil
}

// Load reads the config file (if present) and applies, in increasing order
// of precedence: file values, SUNRED_BASE_URL / SUNRED_TOKEN, then overrides.
func Load(ov Overrides) (*Config, error) {
	cfg := &Config{}

	path, err := configPath()
	if err != nil {
		return nil, err
	}
	if data, err := os.ReadFile(path); err != nil {
		if !os.IsNotExist(err) {
			return nil, fmt.Errorf("read config: %w", err)
		}
	} else if err := json.Unmarshal(data, cfg); err != nil {
		return nil, fmt.Errorf("parse config %s: %w", path, err)
	}

	if v := os.Getenv("SUNRED_BASE_URL"); v != "" {
		cfg.BaseURL = v
	}
	if v := os.Getenv("SUNRED_TOKEN"); v != "" {
		cfg.Token = v
	}
	if ov.BaseURL != "" {
		cfg.BaseURL = ov.BaseURL
	}
	if ov.Token != "" {
		cfg.Token = ov.Token
	}
	if cfg.BaseURL == "" {
		cfg.BaseURL = DefaultBaseURL
	}
	return cfg, nil
}

// Client creates an SDK client for the configured instance, attaching the
// bearer token when one is set.
func (c *Config) Client() (*sunred.ClientWithResponses, error) {
	var opts []sunred.ClientOption
	if c.Token != "" {
		opts = append(opts, sunred.WithRequestEditorFn(func(_ context.Context, req *http.Request) error {
			req.Header.Set("Authorization", "Bearer "+c.Token)
			return nil
		}))
	}
	return sunred.NewClientWithResponses(c.BaseURL, opts...)
}
