package ui

import (
	"database/sql"
	"media-rating-tui/internal/models"
	"media-rating-tui/internal/config"

	"github.com/charmbracelet/bubbles/textinput"
)

// ViewState defines active navigation screens in the application.
type ViewState int

const (
	StateSelector ViewState = iota
	StateForm
	StateArchive
	StateHelp
)

// MediaType represents the active media category.
type MediaType int

const (
	MediaComic MediaType = iota
	MediaAnime
	MediaBook
	MediaMovie
)

// Model holds the complete TUI runtime state.
type Model struct {
	DB            *sql.DB
	Cfg           config.Config
	State         ViewState
	MediaType     MediaType
	FocusIndex    int
	Inputs        []textinput.Model
	ComicModel    models.Comic
	AnimeModel    models.Anime
	ErrorMsg      string
	SuccessMsg    string
	Saved         bool
	Width         int
	Height        int
	EditingID     int64 // Non-zero if we are updating an existing record
	ArchiveCursor int   // Selected index in archive view
}

// NewModel instantiates the primary Bubble Tea model.
func NewModel(database *sql.DB) Model {
	m := Model{
		DB:        database,
		State:     StateSelector,
		MediaType: MediaComic,
	}
	m.initInputs()
	return m
}

func (m *Model) initInputs() {
	var inputs []textinput.Model

	if m.MediaType == MediaComic {
		labels := []string{
			"Title", "Author", "Artist", "Publisher", "Year",
			"Plot (0-100)", "World Building (0-100)", "Character Dev (0-100)",
			"Drawing (0-100)", "Direction (0-100)", "Inking & Color (0-100)",
			"Paneling (0-100)", "Visual Pacing (0-100)", "Lettering (0-100)",
		}
		for i, label := range labels {
			t := textinput.New()
			t.Placeholder = label
			t.CharLimit = 100
			t.Width = 35
			if i == 0 {
				t.Focus()
			}
			inputs = append(inputs, t)
		}
	} else if m.MediaType == MediaAnime {
		labels := []string{
			"Title", "Studio", "Director", "Episodes", "Year",
			"Plot (0-100)", "World Building (0-100)", "Character Dev (0-100)",
			"Character Design (0-100)", "Animations (0-100)", "Direction (0-100)", "Backdrops (0-100)",
			"Opening / OP (0-100)", "OST (0-100)", "Ending / ED (0-100)", "Sync & SFX (0-100)",
		}
		for i, label := range labels {
			t := textinput.New()
			t.Placeholder = label
			t.CharLimit = 100
			t.Width = 35
			if i == 0 {
				t.Focus()
			}
			inputs = append(inputs, t)
		}
	} else {
		// Fallback placeholder for future expansions
		labels := []string{"Title", "Creator", "Year", "Score (0-100)"}
		for i, label := range labels {
			t := textinput.New()
			t.Placeholder = label
			t.CharLimit = 100
			t.Width = 35
			if i == 0 {
				t.Focus()
			}
			inputs = append(inputs, t)
		}
	}
	m.Inputs = inputs
	m.FocusIndex = 0
}
