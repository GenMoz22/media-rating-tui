package ui

import (
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"media-rating-tui/internal/calculator"
	"media-rating-tui/internal/db"
	"media-rating-tui/internal/models"
)

// SimilarTitle represents a benchmark item from the SQLite archive with a score close to the current evaluation.
type SimilarTitle struct {
	Title string
	Year  int
	Score float64
	Diff  float64
}

// Update processes incoming terminal messages, updates internal state, and handles validation/submission.
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
		case tea.WindowSizeMsg:
			m.Width = msg.Width
			m.Height = msg.Height
			m.resizeInputs()
			return m, nil

		case tea.KeyMsg:
			switch msg.String() {
				case "ctrl+c":
					return m, tea.Quit
				case "esc":
					if m.State == StateArchive && m.ConfirmDelete {
						m.ConfirmDelete = false
						m.ErrorMsg = ""
						return m, nil
					}
					if m.State != StateSelector {
						m.State = StateSelector
						m.ActivePane = PaneMain
						m.ErrorMsg = ""
						m.SuccessMsg = ""
						m.EditingID = 0
						m.ConfirmDelete = false
						return m, nil
					}
				case "?":
					if m.State != StateHelp {
						m.ConfirmDelete = false
						m.State = StateHelp
						m.ErrorMsg = ""
						return m, nil
					}
			}

			switch m.State {
				case StateSelector:
					return m.updateSelector(msg)
				case StateForm:
					return m.updateForm(msg)
				case StateArchive:
					return m.updateArchive(msg)
				case StateHelp:
					if msg.String() == "esc" || msg.String() == "?" {
						m.State = StateSelector
					}
			}
	}

	if m.State == StateForm && m.ActivePane == PaneMain && len(m.Inputs) > 0 && m.FocusIndex < len(m.Inputs) {
		var cmd tea.Cmd
		m.Inputs[m.FocusIndex], cmd = m.Inputs[m.FocusIndex].Update(msg)
		return m, cmd
	}

	return m, nil
}

func (m Model) updateSelector(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
		case "m":
			m.ErrorMsg = ""
			m.SuccessMsg = ""
			if m.MediaType == MediaComic {
				m.MediaType = MediaAnime
			} else {
				m.MediaType = MediaComic
			}
			m.refreshLists()
			m.initInputs()
			m.SuccessMsg = fmt.Sprintf("Switched active media engine to %s.", m.currentMediaLabel())
		case "enter":
			m.EditingID = 0
			m.ConfirmDelete = false
			m.ErrorMsg = ""
			m.SuccessMsg = ""
			m.State = StateForm
			m.refreshLists()
			m.initInputs()
			return m, m.focusCurrentInput()
		case "s":
			m.State = StateArchive
			m.ActivePane = PaneMain
			m.ArchiveCursor = 0
			m.ConfirmDelete = false
			m.ErrorMsg = ""
			m.SuccessMsg = ""
			m.refreshLists()
		case "tab", "left", "right", "h", "l":
			m.cyclePane(3)
	}
	return m, nil
}

func (m *Model) cyclePane(count int) {
	if count <= 1 {
		m.ActivePane = PaneMain
		return
	}
	switch m.ActivePane {
		case PaneMain:
			m.ActivePane = PaneSideTop
		case PaneSideTop:
			m.ActivePane = PaneSideBottom
		default:
			m.ActivePane = PaneMain
	}
}

func (m Model) updateForm(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
		case "f1":
			m.ActivePane = PaneMain
			m.FocusIndex = m.blockStartIndex(0)
			return m, m.focusCurrentInput()
		case "f2":
			m.ActivePane = PaneMain
			m.FocusIndex = m.blockStartIndex(1)
			return m, m.focusCurrentInput()
		case "f3":
			m.ActivePane = PaneMain
			m.FocusIndex = m.blockStartIndex(2)
			return m, m.focusCurrentInput()
		case "ctrl+r", "alt+p":
			m.cyclePane(3)
			if m.ActivePane == PaneMain {
				return m, m.focusCurrentInput()
			}
			for i := range m.Inputs {
				m.Inputs[i].Blur()
			}
			return m, nil
		case "tab", "down":
			if m.ActivePane != PaneMain {
				m.cyclePane(3)
				if m.ActivePane == PaneMain {
					return m, m.focusCurrentInput()
				}
				return m, nil
			}
			if len(m.Inputs) > 0 {
				m.FocusIndex = (m.FocusIndex + 1) % len(m.Inputs)
				return m, m.focusCurrentInput()
			}
		case "shift+tab", "up":
			if m.ActivePane != PaneMain {
				if m.ActivePane == PaneSideBottom {
					m.ActivePane = PaneSideTop
				} else {
					m.ActivePane = PaneMain
					return m, m.focusCurrentInput()
				}
				return m, nil
			}
			if len(m.Inputs) > 0 {
				m.FocusIndex = (m.FocusIndex - 1 + len(m.Inputs)) % len(m.Inputs)
				return m, m.focusCurrentInput()
			}
		case "enter":
			// Enter submits the form immediately from any field without advancing to the end.
			return m.submitForm()
	}

	if m.ActivePane == PaneMain && len(m.Inputs) > 0 && m.FocusIndex < len(m.Inputs) {
		var cmd tea.Cmd
		m.Inputs[m.FocusIndex], cmd = m.Inputs[m.FocusIndex].Update(msg)
		return m, cmd
	}
	return m, nil
}

func (m Model) blockStartIndex(blockIdx int) int {
	if m.MediaType == MediaComic {
		starts := []int{5, 8, 11}
		if blockIdx >= 0 && blockIdx < len(starts) && starts[blockIdx] < len(m.Inputs) {
			return starts[blockIdx]
		}
	} else if m.MediaType == MediaAnime {
		starts := []int{5, 8, 12}
		if blockIdx >= 0 && blockIdx < len(starts) && starts[blockIdx] < len(m.Inputs) {
			return starts[blockIdx]
		}
	}
	return 0
}

func (m *Model) focusCurrentInput() tea.Cmd {
	if len(m.Inputs) == 0 {
		return nil
	}
	if m.FocusIndex < 0 {
		m.FocusIndex = 0
	}
	if m.FocusIndex >= len(m.Inputs) {
		m.FocusIndex = len(m.Inputs) - 1
	}
	cmds := make([]tea.Cmd, len(m.Inputs))
	for i := range m.Inputs {
		if m.ActivePane == PaneMain && i == m.FocusIndex {
			cmds[i] = m.Inputs[i].Focus()
		} else {
			m.Inputs[i].Blur()
		}
	}
	return tea.Batch(cmds...)
}

// collectMissingRequired checks all required fields (title and required scores) and returns their labels and indices.
func (m Model) collectMissingRequired() ([]string, []int) {
	var missingLabels []string
	var missingIndices []int

	for i, spec := range m.FieldSpecs {
		if !spec.Required || i >= len(m.Inputs) {
			continue
		}
		val := strings.TrimSpace(m.Inputs[i].Value())
		if val == "" {
			missingLabels = append(missingLabels, spec.Label)
			missingIndices = append(missingIndices, i)
		}
	}
	return missingLabels, missingIndices
}

// submitForm validates and parses inputs using configured limits before updating database entries.
func (m Model) submitForm() (tea.Model, tea.Cmd) {
	m.ErrorMsg = ""
	m.SuccessMsg = ""
	mediaCfg := m.getMediaConfig()
	minVal, maxVal, scoreHint := GetScoreRange(mediaCfg.Score)

	missingLabels, missingIndices := m.collectMissingRequired()
	if len(missingLabels) > 0 {
		m.ActivePane = PaneMain
		m.FocusIndex = missingIndices[0]
		m.ErrorMsg = fmt.Sprintf("Missing required fields (%d): %s. Complete them before submitting.", len(missingLabels), strings.Join(missingLabels, ", "))
		return m, m.focusCurrentInput()
	}

	if m.MediaType == MediaComic {
		var c models.Comic
		c.Title = strings.TrimSpace(m.Inputs[0].Value())
		c.Author = strings.TrimSpace(m.Inputs[1].Value())
		c.Artist = strings.TrimSpace(m.Inputs[2].Value())
		c.Publisher = strings.TrimSpace(m.Inputs[3].Value())

		yearStr := strings.TrimSpace(m.Inputs[4].Value())
		if yearStr != "" {
			year, err := strconv.Atoi(yearStr)
			if err != nil {
				m.ActivePane = PaneMain
				m.FocusIndex = 4
				m.ErrorMsg = "Invalid Year: enter a valid integer (e.g. 2024) or leave empty."
				return m, m.focusCurrentInput()
			}
			c.Year = year
		}

		scores := make([]float64, 9)
		for i := 0; i < 9; i++ {
			inputIdx := i + 5
			label := m.FieldSpecs[inputIdx].Label
			rawVal := strings.TrimSpace(m.Inputs[inputIdx].Value())
			val, err := strconv.ParseFloat(rawVal, 64)
			if err != nil || math.IsNaN(val) || math.IsInf(val, 0) || val < minVal || val > maxVal {
				m.ActivePane = PaneMain
				m.FocusIndex = inputIdx
				m.ErrorMsg = fmt.Sprintf("Invalid score for %s: must be a number between %.1f and %.1f %s.", label, minVal, maxVal, scoreHint)
				return m, m.focusCurrentInput()
			}
			scores[i] = val
		}

		c.ScorePlot = scores[0]
		c.ScoreWorldBuilding = scores[1]
		c.ScoreCharacter = scores[2]
		c.ScoreDrawing = scores[3]
		c.ScoreDirection = scores[4]
		c.ScoreInkingColor = scores[5]
		c.ScorePaneling = scores[6]
		c.ScorePacing = scores[7]
		c.ScoreLettering = scores[8]

		c.FinalScore = calculator.CalculateComicScore(&c, mediaCfg)

		var err error
		action := "Recorded"
		if m.EditingID > 0 {
			c.ID = m.EditingID
			err = db.UpdateComic(m.DB, &c)
			action = "Updated"
		} else {
			err = db.InsertComic(m.DB, &c)
		}

		if err != nil {
			m.ErrorMsg = fmt.Sprintf("Database Error: failed to save comic \"%s\": %v", c.Title, err)
			return m, nil
		}

		m.refreshLists()
		m.SuccessMsg = fmt.Sprintf("%s comic \"%s\" (Final Score: %.2f).", action, c.Title, c.FinalScore)
		m.State = StateSelector
		m.ActivePane = PaneMain
		m.EditingID = 0
		return m, nil

	} else if m.MediaType == MediaAnime {
		var a models.Anime
		a.Title = strings.TrimSpace(m.Inputs[0].Value())
		a.Studio = strings.TrimSpace(m.Inputs[1].Value())
		a.Director = strings.TrimSpace(m.Inputs[2].Value())

		epStr := strings.TrimSpace(m.Inputs[3].Value())
		if epStr != "" {
			episodes, err := strconv.Atoi(epStr)
			if err != nil || episodes < 0 {
				m.ActivePane = PaneMain
				m.FocusIndex = 3
				m.ErrorMsg = "Invalid Episodes: enter a non-negative integer or leave empty."
				return m, m.focusCurrentInput()
			}
			a.Episodes = episodes
		}

		yearStr := strings.TrimSpace(m.Inputs[4].Value())
		if yearStr != "" {
			year, err := strconv.Atoi(yearStr)
			if err != nil {
				m.ActivePane = PaneMain
				m.FocusIndex = 4
				m.ErrorMsg = "Invalid Year: enter a valid integer (e.g. 2025) or leave empty."
				return m, m.focusCurrentInput()
			}
			a.Year = year
		}

		scores := make([]float64, 11)
		for i := 0; i < 11; i++ {
			inputIdx := i + 5
			label := m.FieldSpecs[inputIdx].Label
			rawVal := strings.TrimSpace(m.Inputs[inputIdx].Value())
			val, err := strconv.ParseFloat(rawVal, 64)
			if err != nil || math.IsNaN(val) || math.IsInf(val, 0) || val < minVal || val > maxVal {
				m.ActivePane = PaneMain
				m.FocusIndex = inputIdx
				m.ErrorMsg = fmt.Sprintf("Invalid score for %s: must be a number between %.1f and %.1f %s.", label, minVal, maxVal, scoreHint)
				return m, m.focusCurrentInput()
			}
			scores[i] = val
		}

		a.ScorePlot = scores[0]
		a.ScoreWorldBuilding = scores[1]
		a.ScoreCharacter = scores[2]
		a.ScoreCharDesign = scores[3]
		a.ScoreAnimations = scores[4]
		a.ScoreDirection = scores[5]
		a.ScoreBackdrops = scores[6]
		a.ScoreOP = scores[7]
		a.ScoreOST = scores[8]
		a.ScoreED = scores[9]
		a.ScoreSync = scores[10]

		a.FinalScore = calculator.CalculateAnimeScore(&a, mediaCfg)

		var err error
		action := "Recorded"
		if m.EditingID > 0 {
			a.ID = m.EditingID
			err = db.UpdateAnime(m.DB, &a)
			action = "Updated"
		} else {
			err = db.InsertAnime(m.DB, &a)
		}

		if err != nil {
			m.ErrorMsg = fmt.Sprintf("Database Error: failed to save anime \"%s\": %v", a.Title, err)
			return m, nil
		}

		m.refreshLists()
		m.SuccessMsg = fmt.Sprintf("%s anime \"%s\" (Final Score: %.2f).", action, a.Title, a.FinalScore)
		m.State = StateSelector
		m.ActivePane = PaneMain
		m.EditingID = 0
		return m, nil
	}

	m.ErrorMsg = "Unsupported media type selected for submission."
	return m, nil
}

func (m Model) updateArchive(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	if m.ConfirmDelete {
		switch msg.String() {
			case "y", "Y":
				m.ErrorMsg = ""
				m.SuccessMsg = ""
				if m.MediaType == MediaComic {
					if len(m.ComicsList) > 0 && m.ArchiveCursor < len(m.ComicsList) {
						target := m.ComicsList[m.ArchiveCursor]
						if err := db.DeleteComic(m.DB, target.ID); err != nil {
							m.ErrorMsg = fmt.Sprintf("Database Error: failed to delete comic \"%s\": %v", target.Title, err)
						} else {
							m.SuccessMsg = fmt.Sprintf("Deleted comic \"%s\" (ID %d).", target.Title, target.ID)
							m.refreshLists()
							if m.ArchiveCursor >= len(m.ComicsList) && m.ArchiveCursor > 0 {
								m.ArchiveCursor--
							}
						}
					}
				} else if m.MediaType == MediaAnime {
					if len(m.AnimeList) > 0 && m.ArchiveCursor < len(m.AnimeList) {
						target := m.AnimeList[m.ArchiveCursor]
						if err := db.DeleteAnime(m.DB, target.ID); err != nil {
							m.ErrorMsg = fmt.Sprintf("Database Error: failed to delete anime \"%s\": %v", target.Title, err)
						} else {
							m.SuccessMsg = fmt.Sprintf("Deleted anime \"%s\" (ID %d).", target.Title, target.ID)
							m.refreshLists()
							if m.ArchiveCursor >= len(m.AnimeList) && m.ArchiveCursor > 0 {
								m.ArchiveCursor--
							}
						}
					}
				}
				m.ConfirmDelete = false
			case "n", "N":
				m.ConfirmDelete = false
				m.SuccessMsg = "Delete cancelled."
		}
		return m, nil
	}

	switch msg.String() {
		case "m":
			m.ConfirmDelete = false
			m.ErrorMsg = ""
			m.SuccessMsg = ""
			if m.MediaType == MediaComic {
				m.MediaType = MediaAnime
			} else {
				m.MediaType = MediaComic
			}
			m.refreshLists()
			m.ArchiveCursor = 0
			m.SuccessMsg = fmt.Sprintf("Archive switched to %s records.", m.currentMediaLabel())
		case "tab", "left", "right", "h", "l":
			m.cyclePane(3)
		case "j", "down":
			m.ConfirmDelete = false
			maxLen := m.currentArchiveCount()
			if maxLen > 0 && m.ArchiveCursor < maxLen-1 {
				m.ArchiveCursor++
			}
		case "k", "up":
			m.ConfirmDelete = false
			if m.ArchiveCursor > 0 {
				m.ArchiveCursor--
			}
		case "d", "delete", "backspace":
			m.ErrorMsg = ""
			m.SuccessMsg = ""
			if m.currentArchiveCount() > 0 && m.ArchiveCursor < m.currentArchiveCount() {
				m.ConfirmDelete = true
			} else {
				m.ErrorMsg = "No record selected to delete."
			}
		case "e", "enter":
			m.ConfirmDelete = false
			m.ErrorMsg = ""
			m.SuccessMsg = ""
			if m.MediaType == MediaComic {
				if len(m.ComicsList) > 0 && m.ArchiveCursor < len(m.ComicsList) {
					comic := m.ComicsList[m.ArchiveCursor]
					m.EditingID = comic.ID
					m.initInputs()
					m.loadComicInputs(comic)
					m.State = StateForm
					m.ActivePane = PaneMain
					return m, m.focusCurrentInput()
				}
				m.ErrorMsg = "No comic record available to edit."
			} else if m.MediaType == MediaAnime {
				if len(m.AnimeList) > 0 && m.ArchiveCursor < len(m.AnimeList) {
					anime := m.AnimeList[m.ArchiveCursor]
					m.EditingID = anime.ID
					m.initInputs()
					m.loadAnimeInputs(anime)
					m.State = StateForm
					m.ActivePane = PaneMain
					return m, m.focusCurrentInput()
				}
				m.ErrorMsg = "No anime record available to edit."
			}
	}
	return m, nil
}

func (m Model) currentArchiveCount() int {
	if m.MediaType == MediaComic {
		return len(m.ComicsList)
	}
	if m.MediaType == MediaAnime {
		return len(m.AnimeList)
	}
	return 0
}

func (m Model) currentMediaLabel() string {
	switch m.MediaType {
		case MediaComic:
			return "COMIC"
		case MediaAnime:
			return "ANIME"
		case MediaBook:
			return "BOOK"
		case MediaMovie:
			return "MOVIE"
		default:
			return "UNKNOWN"
	}
}

// estimateLiveScore computes a live weighted score preview from currently entered numeric scores.
func (m Model) estimateLiveScore() (float64, bool) {
	mediaCfg := m.getMediaConfig()
	if m.MediaType == MediaComic && len(m.Inputs) >= 14 {
		scores := make([]float64, 9)
		validCount := 0
		for i := 0; i < 9; i++ {
			v, err := strconv.ParseFloat(strings.TrimSpace(m.Inputs[i+5].Value()), 64)
			if err == nil && !math.IsNaN(v) && !math.IsInf(v, 0) {
				scores[i] = v
				validCount++
			}
		}
		if validCount == 0 {
			return 0, false
		}
		c := models.Comic{
			ScorePlot:          scores[0],
			ScoreWorldBuilding: scores[1],
			ScoreCharacter:     scores[2],
			ScoreDrawing:       scores[3],
			ScoreDirection:     scores[4],
			ScoreInkingColor:   scores[5],
			ScorePaneling:      scores[6],
			ScorePacing:        scores[7],
			ScoreLettering:     scores[8],
		}
		return calculator.CalculateComicScore(&c, mediaCfg), true
	}

	if m.MediaType == MediaAnime && len(m.Inputs) >= 16 {
		scores := make([]float64, 11)
		validCount := 0
		for i := 0; i < 11; i++ {
			v, err := strconv.ParseFloat(strings.TrimSpace(m.Inputs[i+5].Value()), 64)
			if err == nil && !math.IsNaN(v) && !math.IsInf(v, 0) {
				scores[i] = v
				validCount++
			}
		}
		if validCount == 0 {
			return 0, false
		}
		a := models.Anime{
			ScorePlot:          scores[0],
			ScoreWorldBuilding: scores[1],
			ScoreCharacter:     scores[2],
			ScoreCharDesign:    scores[3],
			ScoreAnimations:    scores[4],
			ScoreDirection:     scores[5],
			ScoreBackdrops:     scores[6],
			ScoreOP:            scores[7],
			ScoreOST:           scores[8],
			ScoreED:            scores[9],
			ScoreSync:          scores[10],
		}
		return calculator.CalculateAnimeScore(&a, mediaCfg), true
	}

	return 0, false
}

// findSimilarAnime returns anime entries from the SQLite archive with scores closest to targetScore.
func (m Model) findSimilarAnime(targetScore float64, limit int) []SimilarTitle {
	if limit <= 0 {
		limit = 5
	}
	list := m.AnimeList
	if len(list) == 0 && m.DB != nil {
		if fetched, err := db.GetAllAnime(m.DB); err == nil {
			list = fetched
		}
	}
	if len(list) == 0 {
		return nil
	}

	items := make([]SimilarTitle, 0, len(list))
	for _, a := range list {
		if m.EditingID > 0 && a.ID == m.EditingID {
			continue
		}
		items = append(items, SimilarTitle{
			Title: a.Title,
			Year:  a.Year,
			Score: a.FinalScore,
			Diff:  math.Abs(a.FinalScore - targetScore),
		})
	}

	sort.Slice(items, func(i, j int) bool {
		if items[i].Diff != items[j].Diff {
			return items[i].Diff < items[j].Diff
		}
		return items[i].Title < items[j].Title
	})

	if len(items) > limit {
		return items[:limit]
	}
	return items
}
