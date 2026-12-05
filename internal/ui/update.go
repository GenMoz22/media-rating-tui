package ui

import (
	"fmt"
	"strconv"

	tea "github.com/charmbracelet/bubbletea"

	"media-rating-tui/internal/calculator"
	"media-rating-tui/internal/db"
	"media-rating-tui/internal/models"
)

// Update processes incoming terminal messages, updates internal state, and handles validation/submission.
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
		case tea.KeyMsg:
			switch msg.String() {
				case "ctrl+c":
					return m, tea.Quit
				case "esc":
					if m.State == StateArchive && m.ConfirmDelete {
						m.ConfirmDelete = false
						return m, nil
					}
					if m.State != StateSelector {
						m.State = StateSelector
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

	return m, nil
}

func (m Model) updateSelector(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
		case "m":
			if m.MediaType == MediaComic {
				m.MediaType = MediaAnime
			} else {
				m.MediaType = MediaComic
			}
			m.initInputs()
		case "enter":
			m.EditingID = 0
			m.ConfirmDelete = false
			m.State = StateForm
			m.initInputs()
		case "s":
			m.State = StateArchive
			m.ArchiveCursor = 0
			m.ConfirmDelete = false
			m.ErrorMsg = ""
			m.SuccessMsg = ""
			if m.MediaType == MediaComic {
				m.ComicsList, _ = db.GetAllComics(m.DB)
			} else {
				m.AnimeList, _ = db.GetAllAnime(m.DB)
			}
	}
	return m, nil
}

func (m Model) updateForm(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
		case "tab", "down":
			m.FocusIndex = (m.FocusIndex + 1) % len(m.Inputs)
			return m, m.focusCurrentInput()

		case "shift+tab", "up":
			m.FocusIndex = (m.FocusIndex - 1 + len(m.Inputs)) % len(m.Inputs)
			return m, m.focusCurrentInput()

		case "enter":
			if m.FocusIndex == len(m.Inputs)-1 {
				return m.submitForm()
			}
			m.FocusIndex++
			return m, m.focusCurrentInput()
	}

	var cmd tea.Cmd
	m.Inputs[m.FocusIndex], cmd = m.Inputs[m.FocusIndex].Update(msg)
	return m, cmd
}

func (m *Model) focusCurrentInput() tea.Cmd {
	cmds := make([]tea.Cmd, len(m.Inputs))
	for i := range m.Inputs {
		if i == m.FocusIndex {
			cmds[i] = m.Inputs[i].Focus()
		} else {
			m.Inputs[i].Blur()
		}
	}
	return tea.Batch(cmds...)
}

// submitForm validates and parses inputs using configured limits before updating database entries.
func (m Model) submitForm() (tea.Model, tea.Cmd) {
	m.ErrorMsg = ""
	m.SuccessMsg = ""
	mediaCfg := m.getMediaConfig()
	minVal, maxVal, scoreHint := GetScoreRange(mediaCfg.Score)

	// Validate title field
	if m.Inputs[0].Value() == "" {
		m.ErrorMsg = "Validation Error: Title cannot be empty."
		return m, nil
	}

	if m.MediaType == MediaComic {
		var c models.Comic
		c.Title = m.Inputs[0].Value()
		c.Author = m.Inputs[1].Value()
		c.Artist = m.Inputs[2].Value()
		c.Publisher = m.Inputs[3].Value()

		year, _ := strconv.Atoi(m.Inputs[4].Value())
		c.Year = year

		// Parse and validate category score fields dynamically against config bounds
		scores := make([]float64, 9)
		for i := 0; i < 9; i++ {
			val, err := strconv.ParseFloat(m.Inputs[i+5].Value(), 64)
			if err != nil || val < minVal || val > maxVal {
				m.ErrorMsg = fmt.Sprintf("Validation Error: Score field #%d must be a number between %.1f and %.1f %s", i+1, minVal, maxVal, scoreHint)
				return m, nil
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
		if m.EditingID > 0 {
			c.ID = m.EditingID
			err = db.UpdateComic(m.DB, &c)
		} else {
			err = db.InsertComic(m.DB, &c)
		}

		if err != nil {
			m.ErrorMsg = fmt.Sprintf("Database Error: %v", err)
			return m, nil
		}

		m.SuccessMsg = "Comic entry successfully recorded!"
		m.State = StateSelector
		m.EditingID = 0
		return m, nil

	} else if m.MediaType == MediaAnime {
		var a models.Anime
		a.Title = m.Inputs[0].Value()
		a.Studio = m.Inputs[1].Value()
		a.Director = m.Inputs[2].Value()

		episodes, _ := strconv.Atoi(m.Inputs[3].Value())
		a.Episodes = episodes
		year, _ := strconv.Atoi(m.Inputs[4].Value())
		a.Year = year

		scores := make([]float64, 11)
		for i := 0; i < 11; i++ {
			val, err := strconv.ParseFloat(m.Inputs[i+5].Value(), 64)
			if err != nil || val < minVal || val > maxVal {
				m.ErrorMsg = fmt.Sprintf("Validation Error: Score field #%d must be a number between %.1f and %.1f %s", i+1, minVal, maxVal, scoreHint)
				return m, nil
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
		if m.EditingID > 0 {
			a.ID = m.EditingID
			err = db.UpdateAnime(m.DB, &a)
		} else {
			err = db.InsertAnime(m.DB, &a)
		}

		if err != nil {
			m.ErrorMsg = fmt.Sprintf("Database Error: %v", err)
			return m, nil
		}

		m.SuccessMsg = "Anime entry successfully recorded!"
		m.State = StateSelector
		m.EditingID = 0
		return m, nil
	}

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
							m.ErrorMsg = fmt.Sprintf("Database Error: %v", err)
						} else {
							m.SuccessMsg = fmt.Sprintf("Deleted comic \"%s\" (ID %d).", target.Title, target.ID)
							m.ComicsList, _ = db.GetAllComics(m.DB)
							if m.ArchiveCursor >= len(m.ComicsList) && m.ArchiveCursor > 0 {
								m.ArchiveCursor--
							}
						}
					}
				} else if m.MediaType == MediaAnime {
					if len(m.AnimeList) > 0 && m.ArchiveCursor < len(m.AnimeList) {
						target := m.AnimeList[m.ArchiveCursor]
						if err := db.DeleteAnime(m.DB, target.ID); err != nil {
							m.ErrorMsg = fmt.Sprintf("Database Error: %v", err)
						} else {
							m.SuccessMsg = fmt.Sprintf("Deleted anime \"%s\" (ID %d).", target.Title, target.ID)
							m.AnimeList, _ = db.GetAllAnime(m.DB)
							if m.ArchiveCursor >= len(m.AnimeList) && m.ArchiveCursor > 0 {
								m.ArchiveCursor--
							}
						}
					}
				}
				m.ConfirmDelete = false
			case "n", "N":
				m.ConfirmDelete = false
		}
		return m, nil
	}

	switch msg.String() {
		case "m":
			m.ConfirmDelete = false
			if m.MediaType == MediaComic {
				m.MediaType = MediaAnime
				m.AnimeList, _ = db.GetAllAnime(m.DB)
			} else {
				m.MediaType = MediaComic
				m.ComicsList, _ = db.GetAllComics(m.DB)
			}
			m.ArchiveCursor = 0
		case "j", "down":
			m.ConfirmDelete = false
			maxLen := 0
			if m.MediaType == MediaComic {
				maxLen = len(m.ComicsList)
			} else {
				maxLen = len(m.AnimeList)
			}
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
			if m.MediaType == MediaComic && len(m.ComicsList) > 0 && m.ArchiveCursor < len(m.ComicsList) {
				m.ConfirmDelete = true
			} else if m.MediaType == MediaAnime && len(m.AnimeList) > 0 && m.ArchiveCursor < len(m.AnimeList) {
				m.ConfirmDelete = true
			}
		case "e", "enter":
			m.ConfirmDelete = false
			if m.MediaType == MediaComic {
				if len(m.ComicsList) > 0 && m.ArchiveCursor < len(m.ComicsList) {
					comic := m.ComicsList[m.ArchiveCursor]
					m.EditingID = comic.ID
					m.initInputs()
					m.loadComicInputs(comic)
					m.State = StateForm
				}
			} else {
				if len(m.AnimeList) > 0 && m.ArchiveCursor < len(m.AnimeList) {
					anime := m.AnimeList[m.ArchiveCursor]
					m.EditingID = anime.ID
					m.initInputs()
					m.loadAnimeInputs(anime)
					m.State = StateForm
				}
			}
	}
	return m, nil
}
