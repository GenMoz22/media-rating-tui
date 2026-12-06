package ui

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"media-rating-tui/internal/db"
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

func (m *Model) cycleEngine() {
	if m.EngineState == nil || len(m.EngineState.Engines) == 0 {
		return
	}
	m.EngineState.NextEngine()
	m.ArchiveCursor = 0
	m.refreshActiveEngineData()
	m.initInputs()
}

func (m Model) updateSelector(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
		case "m":
			m.ErrorMsg = ""
			m.SuccessMsg = ""
			m.cycleEngine()
			m.SuccessMsg = fmt.Sprintf("Switched active engine to %s.", m.activeEngine().Name)
		case "enter":
			m.EditingID = 0
			m.ConfirmDelete = false
			m.ErrorMsg = ""
			m.SuccessMsg = ""
			m.State = StateForm
			m.refreshActiveEngineData()
			m.initInputs()
			return m, m.focusCurrentInput()
		case "s":
			m.State = StateArchive
			m.ActivePane = PaneMain
			m.ArchiveCursor = 0
			m.ConfirmDelete = false
			m.ErrorMsg = ""
			m.SuccessMsg = ""
			m.refreshActiveEngineData()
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
			m.FocusIndex = m.metadataStartIndex()
			return m, m.focusCurrentInput()
		case "f2":
			m.ActivePane = PaneMain
			m.FocusIndex = m.blockStartIndex(0)
			return m, m.focusCurrentInput()
		case "f3":
			m.ActivePane = PaneMain
			m.FocusIndex = m.blockStartIndex(1)
			return m, m.focusCurrentInput()
		case "f4":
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
			return m.submitForm()
	}

	if m.ActivePane == PaneMain && len(m.Inputs) > 0 && m.FocusIndex < len(m.Inputs) {
		var cmd tea.Cmd
		m.Inputs[m.FocusIndex], cmd = m.Inputs[m.FocusIndex].Update(msg)
		return m, cmd
	}
	return m, nil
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

// submitForm validates user-entered metadata and configured-scale scores,
// evaluates the weighted score on the user's configured scale, and persists
// both section scores and final score normalized onto the 0-100 scale.
func (m Model) submitForm() (tea.Model, tea.Cmd) {
	m.ErrorMsg = ""
	m.SuccessMsg = ""

	if m.Store == nil || m.DB == nil {
		m.ErrorMsg = "Database store is not available."
		return m, nil
	}

	eng := m.activeEngine()
	minVal, maxVal, scoreHint := GetScoreRange(eng.ScoreType)

	// Step 1: Validate all required fields before parsing or calculating.
	missingLabels, missingIndices := m.collectMissingRequired()
	if len(missingLabels) > 0 {
		m.ActivePane = PaneMain
		m.FocusIndex = missingIndices[0]
		m.ErrorMsg = fmt.Sprintf("Missing required fields (%d): %s. Complete them before submitting.", len(missingLabels), strings.Join(missingLabels, ", "))
		return m, m.focusCurrentInput()
	}

	metaValues := make(map[string]any)
	configuredScores := make(map[string]float64)
	normalizedScores100 := make(map[string]float64)

	// Step 2: Parse and validate metadata and configured-scale scores.
	for i, spec := range m.FieldSpecs {
		if i >= len(m.Inputs) {
			continue
		}
		rawVal := strings.TrimSpace(m.Inputs[i].Value())

		if spec.Kind == FieldMetadata {
			switch spec.Key {
				case "year", "episodes", "volumes", "chapters", "season", "count":
					if rawVal != "" {
						num, err := strconv.Atoi(rawVal)
						if err != nil || num < 0 {
							m.ActivePane = PaneMain
							m.FocusIndex = i
							m.ErrorMsg = fmt.Sprintf("Invalid %s: enter a valid non-negative integer or leave empty.", spec.Label)
							return m, m.focusCurrentInput()
						}
						metaValues[spec.Key] = num
					} else {
						metaValues[spec.Key] = nil
					}
				default:
					metaValues[spec.Key] = rawVal
			}
			continue
		}

		if spec.Kind == FieldScore {
			val, err := strconv.ParseFloat(rawVal, 64)
			if err != nil || math.IsNaN(val) || math.IsInf(val, 0) || val < minVal || val > maxVal {
				m.ActivePane = PaneMain
				m.FocusIndex = i
				m.ErrorMsg = fmt.Sprintf("Invalid score for %s: must be a number between %.0f and %.0f %s.", spec.Label, minVal, maxVal, scoreHint)
				return m, m.focusCurrentInput()
			}
			configuredScores[spec.SectionID] = val
			normalizedScores100[spec.SectionID] = db.NormalizeScoreTo100(val, eng.ScoreType)
		}
	}

	// Step 3: Evaluate weighted score using the user's configured scale, then normalize to 0-100 for DB storage.
	finalScore100, err := m.computeFinalScore100(configuredScores)
	if err != nil {
		m.ErrorMsg = fmt.Sprintf("Calculation Error: %v", err)
		return m, nil
	}

	rec := &db.EngineRecord{
		ID:         m.EditingID,
		EngineName: eng.Name,
		TableName:  eng.TableName,
		Metadata:   metaValues,
		Scores:     normalizedScores100,
		FinalScore: finalScore100,
	}

	cfg := eng.ToEngineConfig()
	action := "Recorded"
	if m.EditingID > 0 {
		err = m.Store.UpdateEngineRecord(cfg, rec)
		action = "Updated"
	} else {
		err = m.Store.InsertEngineRecord(cfg, rec)
	}

	if err != nil {
		title := extractRecordTitle(*rec)
		m.ErrorMsg = fmt.Sprintf("Database Error: failed to save %s \"%s\": %v", eng.Name, title, err)
		return m, nil
	}

	title := extractRecordTitle(*rec)
	m.refreshActiveEngineData()
	m.SuccessMsg = fmt.Sprintf("%s %s \"%s\" (Final Score: %s).", action, eng.Name, title, formatScore100ForEngine(rec.FinalScore, eng.ScoreType))
	m.State = StateSelector
	m.ActivePane = PaneMain
	m.EditingID = 0
	return m, nil
}

func (m Model) updateArchive(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	if m.ConfirmDelete {
		switch msg.String() {
			case "y", "Y":
				m.ErrorMsg = ""
				m.SuccessMsg = ""
				if len(m.Records) > 0 && m.ArchiveCursor < len(m.Records) {
					target := m.Records[m.ArchiveCursor]
					eng := m.activeEngine()
					if err := m.Store.DeleteEngineRecord(eng.ToEngineConfig(), target.ID); err != nil {
						m.ErrorMsg = fmt.Sprintf("Database Error: failed to delete \"%s\": %v", extractRecordTitle(target), err)
					} else {
						m.SuccessMsg = fmt.Sprintf("Deleted \"%s\" (ID %d).", extractRecordTitle(target), target.ID)
						m.refreshActiveEngineData()
						if m.ArchiveCursor >= len(m.Records) && m.ArchiveCursor > 0 {
							m.ArchiveCursor--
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
			m.cycleEngine()
			m.SuccessMsg = fmt.Sprintf("Archive switched to %s records.", m.activeEngine().Name)
		case "tab", "left", "right", "h", "l":
			m.cyclePane(3)
		case "j", "down":
			m.ConfirmDelete = false
			if len(m.Records) > 0 && m.ArchiveCursor < len(m.Records)-1 {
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
			if len(m.Records) > 0 && m.ArchiveCursor < len(m.Records) {
				m.ConfirmDelete = true
			} else {
				m.ErrorMsg = "No record selected to delete."
			}
		case "e", "enter":
			m.ConfirmDelete = false
			m.ErrorMsg = ""
			m.SuccessMsg = ""
			if len(m.Records) > 0 && m.ArchiveCursor < len(m.Records) {
				rec := m.Records[m.ArchiveCursor]
				m.EditingID = rec.ID
				m.initInputs()
				m.loadRecordInputs(rec)
				m.State = StateForm
				m.ActivePane = PaneMain
				return m, m.focusCurrentInput()
			}
			m.ErrorMsg = "No record available to edit."
	}
	return m, nil
}
