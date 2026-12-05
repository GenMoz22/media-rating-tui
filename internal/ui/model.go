package ui

import (
	"database/sql"
	"fmt"
	"strconv"
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"

	"media-rating-tui/internal/config"
	"media-rating-tui/internal/models"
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

// GetScoreRange returns the minimum, maximum, and display hint string for score inputs based on config score type.
func GetScoreRange(scoreType string) (min, max float64, labelHint string) {
	switch strings.ToLower(scoreType) {
		case "decimal":
			return 0.0, 10.0, "(0-10)"
		case "stars":
			return 0.0, 5.0, "(0-5)"
		default:
			return 0.0, 100.0, "(0-100)"
	}
}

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
	ComicsList    []models.Comic
	AnimeList     []models.Anime
	ErrorMsg      string
	SuccessMsg    string
	Saved         bool
	Width         int
	Height        int
	EditingID     int64 // Non-zero if we are updating an existing record
	ArchiveCursor int   // Selected index in archive view
	ConfirmDelete bool  // True when awaiting confirmation to delete the selected archive entry
}

// Init satisfies the tea.Model interface requirement.
func (m Model) Init() tea.Cmd {
	return textinput.Blink
}

// NewModel instantiates the primary Bubble Tea model.
func NewModel(database *sql.DB, cfg config.Config) Model {
	m := Model{
		DB:        database,
		Cfg:       cfg,
		State:     StateSelector,
		MediaType: MediaComic,
	}
	m.initInputs()
	return m
}

// getMediaConfig retrieves the appropriate configuration block for the active media type based on config.yaml structure.
func (m *Model) getMediaConfig() config.MediaConfig {
	switch m.MediaType {
		case MediaComic:
			return m.Cfg.Settings.Comic
		case MediaAnime:
			return m.Cfg.Settings.Anime
		default:
			return config.MediaConfig{Score: "default"}
	}
}

// initInputs initializes the form input fields dynamically based on the active media configuration.
func (m *Model) initInputs() {
	var inputs []textinput.Model
	mediaCfg := m.getMediaConfig()
	_, _, scoreHint := GetScoreRange(mediaCfg.Score)

	if m.MediaType == MediaComic {
		labels := []string{
			"Title", "Author", "Artist", "Publisher", "Year",
			"Plot", "World Building", "Character Dev",
			"Drawing", "Direction", "Inking & Color",
			"Paneling", "Visual Pacing", "Lettering",
		}
		for i, label := range labels {
			t := textinput.New()
			placeholder := label
			if i >= 5 {
				placeholder = label + " " + scoreHint
			}
			t.Placeholder = placeholder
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
			"Plot", "World Building", "Character Dev",
			"Character Design", "Animations", "Direction", "Backdrops",
			"Opening / OP", "OST", "Ending / ED", "Sync & SFX",
		}
		for i, label := range labels {
			t := textinput.New()
			placeholder := label
			if i >= 5 {
				placeholder = label + " " + scoreHint
			}
			t.Placeholder = placeholder
			t.CharLimit = 100
			t.Width = 35
			if i == 0 {
				t.Focus()
			}
			inputs = append(inputs, t)
		}
	} else {
		labels := []string{"Title", "Creator", "Year", "Score"}
		for i, label := range labels {
			t := textinput.New()
			placeholder := label
			if i >= 3 {
				placeholder = label + " " + scoreHint
			}
			t.Placeholder = placeholder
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

// loadComicInputs populates form inputs with existing comic record values for editing.
func (m *Model) loadComicInputs(c models.Comic) {
	m.Inputs[0].SetValue(c.Title)
	m.Inputs[1].SetValue(c.Author)
	m.Inputs[2].SetValue(c.Artist)
	m.Inputs[3].SetValue(c.Publisher)
	m.Inputs[4].SetValue(strconv.Itoa(c.Year))
	m.Inputs[5].SetValue(fmt.Sprintf("%.1f", c.ScorePlot))
	m.Inputs[6].SetValue(fmt.Sprintf("%.1f", c.ScoreWorldBuilding))
	m.Inputs[7].SetValue(fmt.Sprintf("%.1f", c.ScoreCharacter))
	m.Inputs[8].SetValue(fmt.Sprintf("%.1f", c.ScoreDrawing))
	m.Inputs[9].SetValue(fmt.Sprintf("%.1f", c.ScoreDirection))
	m.Inputs[10].SetValue(fmt.Sprintf("%.1f", c.ScoreInkingColor))
	m.Inputs[11].SetValue(fmt.Sprintf("%.1f", c.ScorePaneling))
	m.Inputs[12].SetValue(fmt.Sprintf("%.1f", c.ScorePacing))
	m.Inputs[13].SetValue(fmt.Sprintf("%.1f", c.ScoreLettering))
}

// loadAnimeInputs populates form inputs with existing anime record values for editing.
func (m *Model) loadAnimeInputs(a models.Anime) {
	m.Inputs[0].SetValue(a.Title)
	m.Inputs[1].SetValue(a.Studio)
	m.Inputs[2].SetValue(a.Director)
	m.Inputs[3].SetValue(strconv.Itoa(a.Episodes))
	m.Inputs[4].SetValue(strconv.Itoa(a.Year))
	m.Inputs[5].SetValue(fmt.Sprintf("%.1f", a.ScorePlot))
	m.Inputs[6].SetValue(fmt.Sprintf("%.1f", a.ScoreWorldBuilding))
	m.Inputs[7].SetValue(fmt.Sprintf("%.1f", a.ScoreCharacter))
	m.Inputs[8].SetValue(fmt.Sprintf("%.1f", a.ScoreCharDesign))
	m.Inputs[9].SetValue(fmt.Sprintf("%.1f", a.ScoreAnimations))
	m.Inputs[10].SetValue(fmt.Sprintf("%.1f", a.ScoreDirection))
	m.Inputs[11].SetValue(fmt.Sprintf("%.1f", a.ScoreBackdrops))
	m.Inputs[12].SetValue(fmt.Sprintf("%.1f", a.ScoreOP))
	m.Inputs[13].SetValue(fmt.Sprintf("%.1f", a.ScoreOST))
	m.Inputs[14].SetValue(fmt.Sprintf("%.1f", a.ScoreED))
	m.Inputs[15].SetValue(fmt.Sprintf("%.1f", a.ScoreSync))
}
