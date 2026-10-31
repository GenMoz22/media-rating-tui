package ui

import (
	"strconv"
	"time"

	"media-rating-tui/internal/calculator"
	"media-rating-tui/internal/db"
	"media-rating-tui/internal/models"

	tea "github.com/charmbracelet/bubbletea"
)

// Init satisfies the tea.Model interface.
func (m Model) Init() tea.Cmd {
	return nil
}

// Update handles keypresses and state transitions.
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
		case tea.WindowSizeMsg:
			m.Width = msg.Width
			m.Height = msg.Height
			return m, nil

		case tea.KeyMsg:
			switch msg.String() {
				case "ctrl+c":
					return m, tea.Quit

				case "?":
					if m.State == StateHelp {
						m.State = StateSelector
					} else {
						m.State = StateHelp
					}
					return m, nil

				case "esc":
					m.ErrorMsg = ""
					m.SuccessMsg = ""
					m.EditingID = 0
					if m.State != StateSelector {
						m.State = StateSelector
					}
					return m, nil

				case "m":
					if m.State == StateSelector {
						if m.MediaType == MediaComic {
							m.MediaType = MediaAnime
						} else if m.MediaType == MediaAnime {
							m.MediaType = MediaBook
						} else if m.MediaType == MediaBook {
							m.MediaType = MediaMovie
						} else {
							m.MediaType = MediaComic
						}
						m.initInputs()
					}
					return m, nil

				case "s":
					if m.State == StateSelector {
						m.State = StateArchive
						m.ArchiveCursor = 0
					}
					return m, nil
			}

			switch m.State {
				case StateSelector:
					switch msg.String() {
						case "enter":
							m.EditingID = 0
							m.State = StateForm
							m.initInputs()
							return m, nil
					}

						case StateArchive:
							switch msg.String() {
								case "j", "down":
									m.ArchiveCursor++
								case "k", "up":
									if m.ArchiveCursor > 0 {
										m.ArchiveCursor--
									}
								case "e":
									// Edit selected record
									if m.MediaType == MediaComic {
										comics, err := db.GetAllComics(m.DB)
										if err == nil && m.ArchiveCursor < len(comics) {
											c := comics[m.ArchiveCursor]
											m.EditingID = c.ID
											m.State = StateForm
											m.initInputs()
											// Populate inputs
											m.Inputs[0].SetValue(c.Title)
											m.Inputs[1].SetValue(c.Author)
											m.Inputs[2].SetValue(c.Artist)
											m.Inputs[3].SetValue(c.Publisher)
											m.Inputs[4].SetValue(strconv.Itoa(c.Year))
											m.Inputs[5].SetValue(fmtFloat(c.ScorePlot))
											m.Inputs[6].SetValue(fmtFloat(c.ScoreWorldBuilding))
											m.Inputs[7].SetValue(fmtFloat(c.ScoreCharacter))
											m.Inputs[8].SetValue(fmtFloat(c.ScoreDrawing))
											m.Inputs[9].SetValue(fmtFloat(c.ScoreDirection))
											m.Inputs[10].SetValue(fmtFloat(c.ScoreInkingColor))
											m.Inputs[11].SetValue(fmtFloat(c.ScorePaneling))
											m.Inputs[12].SetValue(fmtFloat(c.ScorePacing))
											m.Inputs[13].SetValue(fmtFloat(c.ScoreLettering))
										}
									} else if m.MediaType == MediaAnime {
										animeList, err := db.GetAllAnime(m.DB)
										if err == nil && m.ArchiveCursor < len(animeList) {
											a := animeList[m.ArchiveCursor]
											m.EditingID = a.ID
											m.State = StateForm
											m.initInputs()
											m.Inputs[0].SetValue(a.Title)
											m.Inputs[1].SetValue(a.Studio)
											m.Inputs[2].SetValue(a.Director)
											m.Inputs[3].SetValue(strconv.Itoa(a.Episodes))
											m.Inputs[4].SetValue(strconv.Itoa(a.Year))
											m.Inputs[5].SetValue(fmtFloat(a.ScorePlot))
											m.Inputs[6].SetValue(fmtFloat(a.ScoreWorldBuilding))
											m.Inputs[7].SetValue(fmtFloat(a.ScoreCharacter))
											m.Inputs[8].SetValue(fmtFloat(a.ScoreCharDesign))
											m.Inputs[9].SetValue(fmtFloat(a.ScoreAnimations))
											m.Inputs[10].SetValue(fmtFloat(a.ScoreDirection))
											m.Inputs[11].SetValue(fmtFloat(a.ScoreBackdrops))
											m.Inputs[12].SetValue(fmtFloat(a.ScoreOP))
											m.Inputs[13].SetValue(fmtFloat(a.ScoreOST))
											m.Inputs[14].SetValue(fmtFloat(a.ScoreED))
											m.Inputs[15].SetValue(fmtFloat(a.ScoreSync))
										}
									}
									return m, nil
							}

							case StateForm:
								switch msg.String() {
									case "tab", "shift+tab", "down", "up", "enter":
										if msg.String() == "enter" && m.FocusIndex == len(m.Inputs)-1 {
											if err := m.saveForm(); err != nil {
												m.ErrorMsg = err.Error()
											} else {
												if m.EditingID != 0 {
													m.SuccessMsg = "Record successfully updated in database."
												} else {
													m.SuccessMsg = "Evaluation successfully stored in database."
												}
												m.State = StateSelector
												m.EditingID = 0
											}
											return m, nil
										}

										if msg.String() == "down" || msg.String() == "tab" {
											m.Inputs[m.FocusIndex].Blur()
											m.FocusIndex = (m.FocusIndex + 1) % len(m.Inputs)
											m.Inputs[m.FocusIndex].Focus()
										} else if msg.String() == "up" || msg.String() == "shift+tab" {
											m.Inputs[m.FocusIndex].Blur()
											m.FocusIndex = (m.FocusIndex - 1 + len(m.Inputs)) % len(m.Inputs)
											m.Inputs[m.FocusIndex].Focus()
										}
										return m, nil

									case "f1", "f2", "f3":
										// Jump to block start using Function keys
										m.Inputs[m.FocusIndex].Blur()
										if m.MediaType == MediaComic {
											if msg.String() == "f1" {
												m.FocusIndex = 5
											} else if msg.String() == "f2" {
												m.FocusIndex = 8
											} else if msg.String() == "f3" {
												m.FocusIndex = 11
											}
										} else if m.MediaType == MediaAnime {
											if msg.String() == "f1" {
												m.FocusIndex = 5
											} else if msg.String() == "f2" {
												m.FocusIndex = 8
											} else if msg.String() == "f3" {
												m.FocusIndex = 12
											}
										}
										m.Inputs[m.FocusIndex].Focus()
										return m, nil
								}
			}
	}

	if m.State == StateForm {
		var cmd tea.Cmd
		m.Inputs[m.FocusIndex], cmd = m.Inputs[m.FocusIndex].Update(msg)
		return m, cmd
	}

	return m, nil
}

func fmtFloat(f float64) string {
	return strconv.FormatFloat(f, 'f', 1, 64)
}

func (m *Model) saveForm() error {
	if m.MediaType == MediaComic {
		year, _ := strconv.Atoi(m.Inputs[4].Value())
		plot, _ := strconv.ParseFloat(m.Inputs[5].Value(), 64)
		wb, _ := strconv.ParseFloat(m.Inputs[6].Value(), 64)
		char, _ := strconv.ParseFloat(m.Inputs[7].Value(), 64)
		drawing, _ := strconv.ParseFloat(m.Inputs[8].Value(), 64)
		dir, _ := strconv.ParseFloat(m.Inputs[9].Value(), 64)
		inking, _ := strconv.ParseFloat(m.Inputs[10].Value(), 64)
		panel, _ := strconv.ParseFloat(m.Inputs[11].Value(), 64)
		pacing, _ := strconv.ParseFloat(m.Inputs[12].Value(), 64)
		lettering, _ := strconv.ParseFloat(m.Inputs[13].Value(), 64)

		c := models.Comic{
			ID:                 m.EditingID,
			Title:              m.Inputs[0].Value(),
			Author:             m.Inputs[1].Value(),
			Artist:             m.Inputs[2].Value(),
			Publisher:          m.Inputs[3].Value(),
			Year:               year,
			ScorePlot:          calculator.Clamp(plot),
			ScoreWorldBuilding: calculator.Clamp(wb),
			ScoreCharacter:     calculator.Clamp(char),
			ScoreDrawing:       calculator.Clamp(drawing),
			ScoreDirection:     calculator.Clamp(dir),
			ScoreInkingColor:   calculator.Clamp(inking),
			ScorePaneling:      calculator.Clamp(panel),
			ScorePacing:        calculator.Clamp(pacing),
			ScoreLettering:     calculator.Clamp(lettering),
			CreatedAt:          time.Now(),
		}
		c.FinalScore = calculator.CalculateComicScore(&c, m.Cfg.Settings.Comic)
		if m.EditingID != 0 {
			return db.UpdateComic(m.DB, &c)
		}
		return db.InsertComic(m.DB, &c)
	} else if m.MediaType == MediaAnime {
		eps, _ := strconv.Atoi(m.Inputs[3].Value())
		year, _ := strconv.Atoi(m.Inputs[4].Value())
		plot, _ := strconv.ParseFloat(m.Inputs[5].Value(), 64)
		wb, _ := strconv.ParseFloat(m.Inputs[6].Value(), 64)
		char, _ := strconv.ParseFloat(m.Inputs[7].Value(), 64)
		cd, _ := strconv.ParseFloat(m.Inputs[8].Value(), 64)
		anim, _ := strconv.ParseFloat(m.Inputs[9].Value(), 64)
		dir, _ := strconv.ParseFloat(m.Inputs[10].Value(), 64)
		back, _ := strconv.ParseFloat(m.Inputs[11].Value(), 64)
		op, _ := strconv.ParseFloat(m.Inputs[12].Value(), 64)
		ost, _ := strconv.ParseFloat(m.Inputs[13].Value(), 64)
		ed, _ := strconv.ParseFloat(m.Inputs[14].Value(), 64)
		sync, _ := strconv.ParseFloat(m.Inputs[15].Value(), 64)

		a := models.Anime{
			ID:                 m.EditingID,
			Title:              m.Inputs[0].Value(),
			Studio:             m.Inputs[1].Value(),
			Director:           m.Inputs[2].Value(),
			Episodes:           eps,
			Year:               year,
			ScorePlot:          calculator.Clamp(plot),
			ScoreWorldBuilding: calculator.Clamp(wb),
			ScoreCharacter:     calculator.Clamp(char),
			ScoreCharDesign:    calculator.Clamp(cd),
			ScoreAnimations:    calculator.Clamp(anim),
			ScoreDirection:     calculator.Clamp(dir),
			ScoreBackdrops:     calculator.Clamp(back),
			ScoreOP:            calculator.Clamp(op),
			ScoreOST:           calculator.Clamp(ost),
			ScoreED:            calculator.Clamp(ed),
			ScoreSync:          calculator.Clamp(sync),
			CreatedAt:          time.Now(),
		}
		a.FinalScore = calculator.CalculateAnimeScore(&a, m.Cfg.Settings.Anime)
		if m.EditingID != 0 {
			return db.UpdateAnime(m.DB, &a)
		}
		return db.InsertAnime(m.DB, &a)
	}
	return nil
}
