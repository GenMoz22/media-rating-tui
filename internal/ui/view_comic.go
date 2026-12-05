package ui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

func renderComicForm(m Model) string {
	totalW := m.effectiveWidth()
	totalH := m.effectiveHeight()
	mainW, sideW := m.splitPaneWidths(totalW)
	paneH := m.bodyHeight(totalH)
	sideTopH, sideBottomH := m.splitSideHeights(paneH)

	_, missingSet := m.missingIndexSet()

	var mainContent strings.Builder
	modeTag := "NEW ENTRY"
	if m.EditingID > 0 {
		modeTag = fmt.Sprintf("EDITING #%d", m.EditingID)
	}
	mainContent.WriteString(SubtitleStyle.Render(fmt.Sprintf("COMIC QUESTIONNAIRE [%s]  (* = Required)", modeTag)) + "\n")

	liveScore, hasLiveScore := m.estimateLiveScore()
	if hasLiveScore {
		mainContent.WriteString(fmt.Sprintf("Live Weighted Score: %s\n", ScoreBadgeStyle.Render(fmt.Sprintf("%.2f", liveScore))))
	} else {
		mainContent.WriteString("Live Weighted Score: -- (enter scores to preview)\n")
	}
	mainContent.WriteString("\n")

	sections := []struct {
		Name  string
		Start int
		End   int
	}{
		{"[F1] METADATA", 0, 4},
		{"[F1] BLOCK 1: NARRATIVE, WORLD & CHARACTERS (w=1.5)", 5, 7},
		{"[F2] BLOCK 2: VISUAL ARTS & DIRECTION (w=1.0)", 8, 10},
		{"[F3] BLOCK 3: PANELING, PACING & LETTERING (w=1.0)", 11, 13},
	}

	innerFieldW := mainW - 8
	if innerFieldW < 18 {
		innerFieldW = 18
	}

	for _, sec := range sections {
		mainContent.WriteString(SubtitleStyle.Render(truncate(sec.Name, innerFieldW)) + "\n")
		for i := sec.Start; i <= sec.End && i < len(m.Inputs); i++ {
			isFocused := m.FocusIndex == i && m.ActivePane == PaneMain
			isMissing := missingSet[i]

			prefix := "  "
			if isFocused {
				prefix = "> "
			}

			reqTag := ""
			if i < len(m.FieldSpecs) && m.FieldSpecs[i].Required {
				if isMissing {
					reqTag = MissingFieldStyle.Render(" [MISSING]")
				} else {
					reqTag = RequiredBadgeStyle.Render(" *")
				}
			}

			line := prefix + m.Inputs[i].View() + reqTag
			if isMissing {
				mainContent.WriteString(MissingFieldStyle.Render(truncate(line, innerFieldW)) + "\n")
			} else if isFocused {
				mainContent.WriteString(SelectedItemStyle.Render(truncate(line, innerFieldW)) + "\n")
			} else {
				mainContent.WriteString(ItemStyle.Render(truncate(line, innerFieldW)) + "\n")
			}
		}
		mainContent.WriteString("\n")
	}

	mainPanel := m.stylePane(PaneMain, mainW, paneH).Render(strings.TrimRight(mainContent.String(), "\n"))

	// Side Top Pane: Guiding questions for the active parameter
	var guideContent strings.Builder
	guideContent.WriteString(SubtitleStyle.Render("GUIDING QUESTIONS") + "\n\n")
	if m.FocusIndex >= 0 && m.FocusIndex < len(m.FieldSpecs) {
		spec := m.FieldSpecs[m.FocusIndex]
		guideContent.WriteString(fmt.Sprintf("Parameter: %s\n", lipgloss.NewStyle().Bold(true).Foreground(ColorPrimary).Render(spec.Label)))
		if spec.Required {
			guideContent.WriteString(RequiredBadgeStyle.Render("Status: Required\n\n"))
		} else {
			guideContent.WriteString("Status: Optional\n\n")
		}
		guideContent.WriteString(wrapText(spec.GuideQuestion, sideW-4) + "\n\n")
		for _, c := range spec.Criteria {
			guideContent.WriteString(" - " + wrapText(c, sideW-6) + "\n")
		}
	}
	sideTopPanel := m.stylePane(PaneSideTop, sideW, sideTopH).Render(strings.TrimRight(guideContent.String(), "\n"))

	// Side Bottom Pane: Score & Archive snapshot
	var simContent strings.Builder
	simContent.WriteString(SubtitleStyle.Render("SCORE & ARCHIVE SNAPSHOT") + "\n\n")
	if hasLiveScore {
		simContent.WriteString(fmt.Sprintf("Current weighted score: %.2f\n\n", liveScore))
	} else {
		simContent.WriteString("Enter numeric scores to calculate live weighted score.\n\n")
	}
	if len(m.ComicsList) == 0 {
		simContent.WriteString("No comic entries in SQLite archive yet.")
	} else {
		limit := len(m.ComicsList)
		if limit > 5 {
			limit = 5
		}
		for i := 0; i < limit; i++ {
			c := m.ComicsList[i]
			row := fmt.Sprintf("%-18s %5.2f", truncate(c.Title, 18), c.FinalScore)
			simContent.WriteString(truncate(row, sideW-4) + "\n")
		}
	}
	sideBottomPanel := m.stylePane(PaneSideBottom, sideW, sideBottomH).Render(strings.TrimRight(simContent.String(), "\n"))

	sideColumn := lipgloss.JoinVertical(lipgloss.Left, sideTopPanel, sideBottomPanel)
	body := lipgloss.JoinHorizontal(lipgloss.Top, mainPanel, sideColumn)

	helpText := "[Tab/Up/Down] Field | [F1-F3] Block | [Alt+P] Pane | [Enter] Submit | [Esc] Cancel"
	return m.composeScreen("MEDIA RATING TUI // COMIC QUESTIONNAIRE", body, helpText)
}
