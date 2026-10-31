package main

import (
	"fmt"
	"log"
	"os"

	tea "github.com/charmbracelet/bubbletea"

	"media-rating-tui/internal/config"
	"media-rating-tui/internal/db"
	"media-rating-tui/internal/ui"
)

func main() {
	// Load application configuration settings and YAML config file
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	// Initialize database connection and run schema setup
	database, err := db.InitDB(cfg.DBPath)
	if err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
	defer database.Close()

	// Instantiate primary Bubble Tea model passing both database and configuration
	initialModel := ui.NewModel(database, *cfg)

	// Start the Bubble Tea program loop with alternate screen buffer enabled
	p := tea.NewProgram(initialModel, tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "Error running media-rating-tui: %v\n", err)
		os.Exit(1)
	}
}
