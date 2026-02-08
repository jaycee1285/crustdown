package data

import (
	"encoding/json"
	"os"
	"path/filepath"

	"github.com/adrg/xdg"
)

// Config holds application settings.
type Config struct {
	DarkMode           bool     `json:"dark_mode"`
	MarkdownExtensions []string `json:"markdown_extensions"`
	NavigationLeft     bool     `json:"navigation_left"`
}

// DefaultConfig returns the default configuration.
func DefaultConfig() Config {
	return Config{
		DarkMode:           true,
		MarkdownExtensions: []string{".md", ".markdown"},
		NavigationLeft:     true,
	}
}

func configDir() string {
	return filepath.Join(xdg.ConfigHome, "crustdown")
}

func configPath() string {
	return filepath.Join(configDir(), "config.json")
}

// ConfigExists returns true if a config file exists on disk.
func ConfigExists() bool {
	_, err := os.Stat(configPath())
	return err == nil
}

// LoadConfig reads the configuration from disk, returning defaults if missing.
func LoadConfig() Config {
	data, err := os.ReadFile(configPath())
	if err != nil {
		return DefaultConfig()
	}
	cfg := DefaultConfig()
	if err := json.Unmarshal(data, &cfg); err != nil {
		return DefaultConfig()
	}
	return cfg
}

// SaveConfig writes the configuration to disk.
func SaveConfig(cfg Config) error {
	dir := configDir()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(configPath(), data, 0o644)
}
