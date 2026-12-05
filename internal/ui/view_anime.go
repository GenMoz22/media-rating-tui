package ui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

func renderAnimeForm(m Model) string {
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
	mainContent.WriteString(SubtitleStyle.Render(fmt.Sprintf("ANIME QUESTIONNAIRE [%s]  (* = Required)", modeTag)) + "\n")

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
		{"[F1] BLOCK 1: NARRATIVE, WORLD & CHARACTERS (w=2.0)", 5, 7},
		{"[F2] BLOCK 2: VISUALS, ANIMATION & DIRECTION (w=1.0)", 8, 11},
		{"[F3] BLOCK 3: AUDIO & SOUND DESIGN (w=1.0)", 12, 15},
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

	// Side Bottom Pane: Real-time benchmark of Anime with similar scores
	var simContent strings.Builder
	simContent.WriteString(SubtitleStyle.Render("SIMILAR ANIME (LIVE)") + "\n\n")
	benchmarkScore := liveScore
	if !hasLiveScore {
		benchmarkScore = 0
		simContent.WriteString("No scores entered yet (baseline 0.00):\n\n")
	} else {
		simContent.WriteString(fmt.Sprintf("Target score: %.2f\n\n", benchmarkScore))
	}

	similar := m.findSimilarAnime(benchmarkScore, 5)
	if len(similar) == 0 {
		simContent.WriteString("No anime records in SQLite yet.\nSave an anime entry to compare.")
	} else {
		for _, item := range similar {
			row := fmt.Sprintf("%-16s %5.2f (d:%.2f)", truncate(item.Title, 16), item.Score, item.Diff)
			simContent.WriteString(truncate(row, sideW-4) + "\n")
		}
	}
	sideBottomPanel := m.stylePane(PaneSideBottom, sideW, sideBottomH).Render(strings.TrimRight(simContent.String(), "\n"))

	sideColumn := lipgloss.JoinVertical(lipgloss.Left, sideTopPanel, sideBottomPanel)
	body := lipgloss.JoinHorizontal(lipgloss.Top, mainPanel, sideColumn)

	helpText := "[Tab/Up/Down] Field | [F1-F3] Block | [Alt+P] Pane | [Enter] Submit | [Esc] Cancel"
	return m.composeScreen("MEDIA RATING TUI // ANIME QUESTIONNAIRE", body, helpText)
}
