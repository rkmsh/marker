package config

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
)

// Config holds the persistent settings for marker.
type Config struct {
	OutputFile string `json:"output_file"`
	Lang       string `json:"lang"`
	Prompt     string `json:"prompt"`
	Tee        bool   `json:"tee"`
	StripANSI  bool   `json:"strip_ansi"`
}

// DefaultConfig returns a Config populated with sensible defaults.
func DefaultConfig() *Config {
	return &Config{
		OutputFile: "",
		Lang:       "sh",
		Prompt:     "$ ",
		Tee:        true,
		StripANSI:  true,
	}
}

// DefaultConfigPath returns the default path to marker's config.json.
// It respects XDG_CONFIG_HOME and falls back to ~/.config/marker/config.json.
func DefaultConfigPath() (string, error) {
	if xdg := os.Getenv("XDG_CONFIG_HOME"); xdg != "" {
		return filepath.Join(xdg, "marker", "config.json"), nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".config", "marker", "config.json"), nil
}

// ExpandPath expands a leading "~" or "~/" to the current user's home directory
// and cleans the resulting path.
func ExpandPath(p string) (string, error) {
	if p == "" {
		return "", nil
	}
	if p == "~" || strings.HasPrefix(p, "~/") || strings.HasPrefix(p, `~\`) {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		if p == "~" {
			return home, nil
		}
		p = filepath.Join(home, p[2:])
	}
	return filepath.Clean(p), nil
}

// Load reads the configuration from configPath. If the file does not exist,
// it returns DefaultConfig() without an error.
func Load(configPath string) (*Config, error) {
	cfg := DefaultConfig()

	data, err := os.ReadFile(configPath)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return cfg, nil
		}
		return nil, err
	}

	if len(strings.TrimSpace(string(data))) == 0 {
		return cfg, nil
	}

	if err := json.Unmarshal(data, cfg); err != nil {
		return nil, err
	}

	if cfg.Lang == "" {
		cfg.Lang = "sh"
	}

	return cfg, nil
}

// Save writes cfg to configPath as formatted JSON, creating parent directories if needed.
func Save(configPath string, cfg *Config) error {
	dir := filepath.Dir(configPath)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}

	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')

	return os.WriteFile(configPath, data, 0o644)
}
