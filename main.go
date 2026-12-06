package main

import (
	"fmt"
	"log"
	"os"

	tea "github.com/charmbracelet/bubbletea"

	"media-rating-tui/internal/config"
	"media-rating-tui/internal/db"
	"media-rating-tui/internal/models"
	"media-rating-tui/internal/ui"
)

// AppBootstrap holds the initialized runtime components shared with the TUI layer.
type AppBootstrap struct {
	Config      config.Config
	Store       *db.Store
	EngineState *models.EngineState
}

// Bootstrap loads YAML engines from the Engine directory, initializes SQLite,
// ensures dynamic tables exist for every engine, and builds the shared EngineState.
func Bootstrap() (*AppBootstrap, error) {
	cfg, err := config.Load()
	if err != nil {
		return nil, fmt.Errorf("failed to load configuration: %w", err)
	}

	database, err := db.InitDB(cfg.DBPath)
	if err != nil {
		return nil, fmt.Errorf("failed to initialize database: %w", err)
	}

	store := db.NewStore(database)
	engines, err := store.ReloadEngines()
	if err != nil {
		_ = database.Close()
		return nil, fmt.Errorf("failed to load and sync YAML engines: %w", err)
	}

	definitions := make([]models.EngineDefinition, 0, len(engines))
	for _, eng := range engines {
		tableName, err := db.SanitizeTableName(eng.Name)
		if err != nil {
			_ = database.Close()
			return nil, fmt.Errorf("failed to resolve table name for engine %q: %w", eng.Name, err)
		}

		if _, err := store.EnsureEngineTable(eng); err != nil {
			_ = database.Close()
			return nil, fmt.Errorf("failed to ensure table %q for engine %q: %w", tableName, eng.Name, err)
		}

		def, err := models.NewEngineDefinition(eng, tableName)
		if err != nil {
			_ = database.Close()
			return nil, fmt.Errorf("failed to build model for engine %q: %w", eng.Name, err)
		}
		definitions = append(definitions, def)
	}

	engineState, err := models.NewEngineState(definitions)
	if err != nil {
		_ = database.Close()
		return nil, fmt.Errorf("failed to initialize engine state: %w", err)
	}

	return &AppBootstrap{
		Config:      *cfg,
		Store:       store,
		EngineState: engineState,
	}, nil
}

func main() {
	boot, err := Bootstrap()
	if err != nil {
		log.Fatalf("Startup error: %v", err)
	}
	defer boot.Store.DB.Close()

	// Instantiate primary Bubble Tea model passing database, configuration, and engine state
	initialModel := ui.NewModel(boot.Store.DB, boot.Config, boot.EngineState)

	// Start the Bubble Tea program loop with alternate screen buffer enabled
	p := tea.NewProgram(initialModel, tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "Error running media-rating-tui: %v\n", err)
		os.Exit(1)
	}
}
