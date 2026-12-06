package config

import (
	"os"
	"path/filepath"
)

// ScoreType defines how scores are entered and converted to a 0-100 scale.
type ScoreType string

const (
	ScoreTypeDefault ScoreType = "Default" // (0-100)
ScoreTypeDecimal ScoreType = "Decimal" // (100 = 10)
ScoreTypeStars   ScoreType = "Stars"   // (100 = 5)
)

const appFolderName = "Media Rating"

// Config holds runtime configuration paths for the application.
type Config struct {
	DBPath     string
	ConfigFile string
}

// resolveAppDir returns the target application directory under XDG data home
// (~/.local/share/Media Rating) and migrates legacy ~/.media-rating-tui if present.
func resolveAppDir() string {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		homeDir = "."
	}

	baseDataDir := os.Getenv("XDG_DATA_HOME")
	if baseDataDir == "" {
		baseDataDir = filepath.Join(homeDir, ".local", "share")
	}

	targetDir := filepath.Join(baseDataDir, appFolderName)
	legacyDir := filepath.Join(homeDir, ".media-rating-tui")

	if _, err := os.Stat(targetDir); os.IsNotExist(err) {
		if info, legacyErr := os.Stat(legacyDir); legacyErr == nil && info.IsDir() {
			if parentErr := os.MkdirAll(filepath.Dir(targetDir), 0755); parentErr == nil {
				if renameErr := os.Rename(legacyDir, targetDir); renameErr == nil {
					return targetDir
				}
			}
		}
	}

	return targetDir
}

// Load ensures the application data directory exists and returns runtime paths.
func Load() (*Config, error) {
	appDir := resolveAppDir()
	if err := os.MkdirAll(appDir, 0755); err != nil {
		return &Config{
			DBPath:     "media_ratings.db",
			ConfigFile: "",
		}, nil
	}

	return &Config{
		DBPath:     filepath.Join(appDir, "media_ratings.db"),
		ConfigFile: filepath.Join(appDir, "config.yaml"),
	}, nil
}
