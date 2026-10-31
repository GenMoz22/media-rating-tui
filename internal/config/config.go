package config

import (
	"os"
	"path/filepath"
)

// Config holds global configuration paths for the application.
type Config struct {
	DBPath string
}

// Load initializes and returns application configuration settings.
func Load() (*Config, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		homeDir = "."
	}
	appDir := filepath.Join(homeDir, ".media-rating-tui")
	if err := os.MkdirAll(appDir, 0755); err != nil {
		return &Config{DBPath: "media_ratings.db"}, nil
	}

	return &Config{
		DBPath: filepath.Join(appDir, "media_ratings.db"),
	}, nil
}
