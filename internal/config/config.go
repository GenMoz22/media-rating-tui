package config

import (
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

// ScoreType defines how scores are entered and converted to a 0-100 scale.
type ScoreType string

const (
	ScoreTypeDefault ScoreType = "Default" // (0-100)
ScoreTypeDecimal ScoreType = "Decimal" // (100 = 10)
ScoreTypeStars   ScoreType = "Stars"   // (100 = 5)
)

const appFolderName = "Media Rating"

// MediaConfig holds scoring settings and weights for a specific media category.
type MediaConfig struct {
	Score         string             `yaml:"score"`
	BlockWeight   map[string]float64 `yaml:"block_weight"`
	SectionWeight map[string]float64 `yaml:"section_weight"`
}

// GlobalConfig holds global application settings.
type GlobalConfig struct{}

// AppConfig represents the entire YAML configuration structure.
type AppConfig struct {
	Global GlobalConfig `yaml:"global"`
	Anime  MediaConfig  `yaml:"anime"`
	Comic  MediaConfig  `yaml:"comic"`
}

// RootConfig wraps the settings key found in config.yaml.
type RootConfig struct {
	Settings AppConfig `yaml:"settings"`
}

// Config holds runtime configuration paths and parsed YAML settings.
type Config struct {
	DBPath     string
	Settings   AppConfig
	ConfigFile string
}

// DefaultAppConfig returns default fallback configuration values.
func DefaultAppConfig() AppConfig {
	return AppConfig{
		Anime: MediaConfig{
			Score: "Default",
			BlockWeight: map[string]float64{
				"block1": 2.0,
				"block2": 1.0,
				"block3": 1.0,
			},
			SectionWeight: map[string]float64{
				"ScorePlot":          1.0,
				"ScoreWorldBuilding": 1.0,
				"ScoreCharacter":     1.0,
				"ScoreCharDesign":    2.0,
				"ScoreAnimations":    2.0,
				"ScoreDirection":     2.0,
				"ScoreBackdrops":     1.0,
				"ScoreOP":            2.0,
				"ScoreOST":           3.0,
				"ScoreED":            2.0,
				"ScoreSync":          1.0,
			},
		},
		Comic: MediaConfig{
			Score: "Stars",
			BlockWeight: map[string]float64{
				"block1": 1.5,
				"block2": 1.0,
				"block3": 1.0,
			},
			SectionWeight: map[string]float64{
				"ScorePlot":          1.0,
				"ScoreWorldBuilding": 1.0,
				"ScoreCharacter":     1.0,
				"ScoreDrawing":       1.5,
				"ScoreDirection":     2.0,
				"ScoreInkingColor":   1.0,
				"ScorePaneling":      2.0,
				"ScorePacing":        2.0,
				"ScoreLettering":     1.0,
			},
		},
	}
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

// Load initializes and returns application configuration settings, checking the local directory and application data path.
func Load() (*Config, error) {
	appDir := resolveAppDir()
	if err := os.MkdirAll(appDir, 0755); err != nil {
		return &Config{
			DBPath:     "media_ratings.db",
			Settings:   DefaultAppConfig(),
			ConfigFile: "",
		}, nil
	}

	configPath := filepath.Join(appDir, "config.yaml")
	appConfig := DefaultAppConfig()

	targetConfigPath := "config.yaml"
	if _, err := os.Stat(targetConfigPath); os.IsNotExist(err) {
		targetConfigPath = configPath
	}

	if _, err := os.Stat(targetConfigPath); os.IsNotExist(err) {
		root := RootConfig{Settings: appConfig}
		data, marshalErr := yaml.Marshal(&root)
		if marshalErr == nil {
			_ = os.WriteFile(configPath, data, 0644)
		}
	} else {
		data, readErr := os.ReadFile(targetConfigPath)
		if readErr == nil {
			var root RootConfig
			if unmarshalErr := yaml.Unmarshal(data, &root); unmarshalErr == nil && (root.Settings.Comic.Score != "" || root.Settings.Anime.Score != "") {
				appConfig = root.Settings
			} else {
				var direct AppConfig
				if errDirect := yaml.Unmarshal(data, &direct); errDirect == nil {
					appConfig = direct
				}
			}
		}
	}

	return &Config{
		DBPath:     filepath.Join(appDir, "media_ratings.db"),
		Settings:   appConfig,
		ConfigFile: targetConfigPath,
	}, nil
}
