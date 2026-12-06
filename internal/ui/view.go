package ui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"

	"media-rating-tui/internal/calculator"
	"media-rating-tui/internal/config"
	"media-rating-tui/internal/db"
)

// View satisfies the tea.Model interface.
func (m Model) View() string {
	switch m.State {
		case StateHelp:
			return renderHelpView(m)
		case StateArchive:
			return renderArchiveView(m)
		case StateForm:
			return renderEngineForm(m)
		default:
			return renderDashboardView(m)
	}
}

func renderDashboardView(m Model) string {
	totalW := m.effectiveWidth()
	totalH := m.effectiveHeight()
	mainW, sideW := m.splitPaneWidths(totalW)
	paneH := m.bodyHeight(totalH)
	sideTopH, sideBottomH := m.splitSideHeights(paneH)

	eng := m.activeEngine()
	_, _, scoreHint := GetScoreRange(eng.ScoreType)

	var mainContent strings.Builder
	mainContent.WriteString(SubtitleStyle.Render("ACTIVE ENGINE & ACTIONS") + "\n\n")
	mainContent.WriteString(fmt.Sprintf("Active Engine: %s\n", lipgloss.NewStyle().Bold(true).Foreground(ColorPrimary).Render(eng.Name)))
	mainContent.WriteString(fmt.Sprintf("Table Name:    %s\n", eng.TableName))
	mainContent.WriteString(fmt.Sprintf("Score Scale:   %s %s\n\n", strings.ToUpper(string(eng.ScoreType)), scoreHint))

	if m.EngineState != nil && len(m.EngineState.Engines) > 0 {
		names := make([]string, len(m.EngineState.Engines))
		for i, candidate := range m.EngineState.Engines {
			if i == m.EngineState.ActiveIndex {
				names[i] = "[" + candidate.Name + "]"
			} else {
				names[i] = candidate.Name
			}
		}
		mainContent.WriteString(wrapText("Available Engines: "+strings.Join(names, " | "), mainW-4) + "\n\n")
	}

	mainContent.WriteString("Commands:\n")
	mainContent.WriteString("  [Enter] Open Evaluation Questionnaire\n")
	mainContent.WriteString("  [m]     Cycle Active YAML Engine\n")
	mainContent.WriteString("  [s]     Open SQLite Archive & Record Editor\n")
	mainContent.WriteString("  [Tab]   Cycle Panels\n")
	mainContent.WriteString("  [?]     Open Keybindings Help\n")
	mainPanel := m.stylePane(PaneMain, mainW, paneH).Render(strings.TrimRight(mainContent.String(), "\n"))

	var topContent strings.Builder
	topContent.WriteString(SubtitleStyle.Render("ENGINE BENCHMARK STATS") + "\n\n")
	count := len(m.Records)
	var avgScore100, minScore100, maxScore100 float64
	if m.Stats != nil {
		count = m.Stats.TotalCount
		avgScore100 = m.Stats.AvgScore
		minScore100 = m.Stats.MinScore
		maxScore100 = m.Stats.MaxScore
	}
	topContent.WriteString(fmt.Sprintf("Entries: %d\n", count))
	topContent.WriteString(fmt.Sprintf("Average: %s\n", formatScore100ForEngine(avgScore100, eng.ScoreType)))
	topContent.WriteString(fmt.Sprintf("Min/Max: %.2f / %.2f\n", db.ScaleScoreFrom100(minScore100, eng.ScoreType), db.ScaleScoreFrom100(maxScore100, eng.ScoreType)))
	sideTopPanel := m.stylePane(PaneSideTop, sideW, sideTopH).Render(strings.TrimRight(topContent.String(), "\n"))

	var bottomContent strings.Builder
	bottomContent.WriteString(SubtitleStyle.Render("RECENT ENTRIES") + "\n\n")
	if len(m.Records) == 0 {
		bottomContent.WriteString(fmt.Sprintf("No %s records stored yet.\n", eng.Name))
	} else {
		for i := 0; i < len(m.Records) && i < 5; i++ {
			rec := m.Records[i]
			scaled := db.ScaleScoreFrom100(rec.FinalScore, eng.ScoreType)
			line := fmt.Sprintf("%-16s %5.2f", truncate(extractRecordTitle(rec), 16), scaled)
			bottomContent.WriteString(truncate(line, sideW-4) + "\n")
		}
	}
	sideBottomPanel := m.stylePane(PaneSideBottom, sideW, sideBottomH).Render(strings.TrimRight(bottomContent.String(), "\n"))

	body := lipgloss.JoinHorizontal(lipgloss.Top, mainPanel, lipgloss.JoinVertical(lipgloss.Left, sideTopPanel, sideBottomPanel))
	return m.composeScreen("MEDIA RATING TUI // DASHBOARD", body, "[Enter] Evaluate | [m] Next Engine | [s] Archive | [?] Help | [Ctrl+C] Quit")
}

func renderEngineForm(m Model) string {
	totalW := m.effectiveWidth()
	totalH := m.effectiveHeight()
	mainW, sideW := m.splitPaneWidths(totalW)
	paneH := m.bodyHeight(totalH)
	sideTopH, sideBottomH := m.splitSideHeights(paneH)

	eng := m.activeEngine()
	_, _, scoreHint := GetScoreRange(eng.ScoreType)
	_, missingSet := m.missingIndexSet()

	var mainContent strings.Builder
	modeTag := "NEW ENTRY"
	if m.EditingID > 0 {
		modeTag = fmt.Sprintf("EDITING #%d", m.EditingID)
	}
	mainContent.WriteString(SubtitleStyle.Render(fmt.Sprintf("%s QUESTIONNAIRE [%s]  Scale: %s %s  (* = Required)", strings.ToUpper(eng.Name), modeTag, eng.ScoreType, scoreHint)) + "\n")

	liveScore100, hasLiveScore := m.estimateLiveScore()
	if hasLiveScore {
		mainContent.WriteString(fmt.Sprintf("Live Weighted Score: %s\n", ScoreBadgeStyle.Render(formatScore100ForEngine(liveScore100, eng.ScoreType))))
	} else {
		mainContent.WriteString("Live Weighted Score: -- (enter scores to preview)\n")
	}
	mainContent.WriteString("\n")

	innerFieldW := maxInt(18, mainW-6)

	// 1. Dynamic Metadata group ([F1])
	var metaIndices []int
	for i, spec := range m.FieldSpecs {
		if spec.Kind == FieldMetadata {
			metaIndices = append(metaIndices, i)
		}
	}
	if len(metaIndices) > 0 {
		mainContent.WriteString(SubtitleStyle.Render(truncate("[F1] METADATA (REQUIRED & OPTIONAL)", innerFieldW)) + "\n")
		for _, idx := range metaIndices {
			mainContent.WriteString(renderFormInputLine(m, idx, innerFieldW, missingSet[idx]))
		}
		mainContent.WriteString("\n")
	}

	// 2. Dynamic Questionnaire Blocks and Sections ([F2]-[F4] for first 3 blocks)
	for bIdx, block := range eng.Blocks {
		fKey := ""
		if bIdx < 3 {
			fKey = fmt.Sprintf("[F%d] ", bIdx+2)
		}
		blockHeader := fmt.Sprintf("%sBLOCK %d: %s (w=%.1f)", fKey, bIdx+1, strings.ToUpper(strings.TrimSpace(block.Name)), block.Weight)
		mainContent.WriteString(SubtitleStyle.Render(truncate(blockHeader, innerFieldW)) + "\n")

		for i, spec := range m.FieldSpecs {
			if spec.Kind == FieldScore && spec.BlockIndex == bIdx {
				mainContent.WriteString(renderFormInputLine(m, i, innerFieldW, missingSet[i]))
			}
		}
		mainContent.WriteString("\n")
	}

	mainPanel := m.stylePane(PaneMain, mainW, paneH).Render(strings.TrimRight(mainContent.String(), "\n"))

	// Side Top Pane: Dynamic guiding questions for active field/section/block
	var guideContent strings.Builder
	guideContent.WriteString(SubtitleStyle.Render("GUIDING QUESTIONS") + "\n\n")
	guideInnerW := maxInt(12, sideW-4)
	if m.FocusIndex >= 0 && m.FocusIndex < len(m.FieldSpecs) {
		spec := m.FieldSpecs[m.FocusIndex]
		guideContent.WriteString(fmt.Sprintf("Field: %s\n", lipgloss.NewStyle().Bold(true).Foreground(ColorPrimary).Render(spec.Label)))
		if spec.Kind == FieldScore {
			guideContent.WriteString(fmt.Sprintf("Block: %s (w=%.1f)\n", spec.BlockName, spec.BlockWeight))
			guideContent.WriteString(fmt.Sprintf("Section: %s (w=%.1f)\n", spec.SectionName, spec.SectionWeight))
		}
		if spec.Required {
			guideContent.WriteString(RequiredBadgeStyle.Render("Status: Required") + "\n\n")
		} else {
			guideContent.WriteString("Status: Optional\n\n")
		}
		for _, q := range spec.Questions {
			cleanQ := strings.TrimSpace(q)
			if cleanQ == "" {
				continue
			}
			guideContent.WriteString(renderBulletQuestion(cleanQ, guideInnerW) + "\n")
		}
	}
	sideTopPanel := m.stylePane(PaneSideTop, sideW, sideTopH).Render(strings.TrimRight(guideContent.String(), "\n"))

	// Side Bottom Pane: Score benchmark & engine scale statistics
	var simContent strings.Builder
	simContent.WriteString(SubtitleStyle.Render(fmt.Sprintf("%s BENCHMARK (%s)", strings.ToUpper(eng.Name), eng.ScoreType)) + "\n\n")
	benchmarkScore100 := liveScore100
	if !hasLiveScore {
		benchmarkScore100 = 0
		simContent.WriteString("No scores entered yet (baseline 0.00).\n")
	} else {
		simContent.WriteString(fmt.Sprintf("Current score: %s\n", formatScore100ForEngine(benchmarkScore100, eng.ScoreType)))
	}
	if m.Stats != nil && m.Stats.TotalCount > 0 {
		simContent.WriteString(fmt.Sprintf("DB Avg: %.2f | Count: %d\n\n", db.ScaleScoreFrom100(m.Stats.AvgScore, eng.ScoreType), m.Stats.TotalCount))
	} else {
		simContent.WriteString("\n")
	}

	similar := m.findSimilarRecords(benchmarkScore100, 5)
	if len(similar) == 0 {
		simContent.WriteString(fmt.Sprintf("No %s records in SQLite yet.", eng.Name))
	} else {
		for _, item := range similar {
			row := fmt.Sprintf("%-16s %5.2f (d:%.2f)", truncate(item.Title, 16), item.Score, item.Diff)
			simContent.WriteString(truncate(row, sideW-4) + "\n")
		}
	}
	sideBottomPanel := m.stylePane(PaneSideBottom, sideW, sideBottomH).Render(strings.TrimRight(simContent.String(), "\n"))

	sideColumn := lipgloss.JoinVertical(lipgloss.Left, sideTopPanel, sideBottomPanel)
	body := lipgloss.JoinHorizontal(lipgloss.Top, mainPanel, sideColumn)

	helpText := "[Tab/Up/Down] Field | [F1] Meta [F2-F4] Block | [Alt+P] Pane | [Enter] Submit | [Esc] Cancel"
	return m.composeScreen(fmt.Sprintf("MEDIA RATING TUI // %s QUESTIONNAIRE", strings.ToUpper(eng.Name)), body, helpText)
}

func renderBulletQuestion(question string, maxWidth int) string {
	const firstPrefix = "  - "
	const contPrefix = "    "

	availFirst := maxInt(8, maxWidth-lipgloss.Width(firstPrefix))
	availCont := maxInt(8, maxWidth-lipgloss.Width(contPrefix))

	wrapped := wrapTextToWidth(question, availFirst, availCont)
	lines := strings.Split(wrapped, "\n")
	for i, line := range lines {
		if i == 0 {
			lines[i] = firstPrefix + line
		} else {
			lines[i] = contPrefix + line
		}
	}
	return strings.Join(lines, "\n")
}

func renderFormInputLine(m Model, idx, innerFieldW int, isMissing bool) string {
	if idx < 0 || idx >= len(m.Inputs) {
		return ""
	}
	isFocused := m.FocusIndex == idx && m.ActivePane == PaneMain
	prefix := "  "
	if isFocused {
		prefix = "> "
	}

	reqTag := ""
	if idx < len(m.FieldSpecs) && m.FieldSpecs[idx].Required {
		if isMissing {
			reqTag = MissingFieldStyle.Render(" [MISSING]")
		} else {
			reqTag = RequiredBadgeStyle.Render(" *")
		}
	}

	label := ""
	if idx < len(m.FieldSpecs) {
		label = m.FieldSpecs[idx].Label
	}

	// Render a compact inline field row: indicator + label + input box + status marker.
	labelColW := maxInt(10, minInt(22, innerFieldW/3))
	labelText := fmt.Sprintf("%-*s ", labelColW, truncate(label, labelColW))
	inputView := m.Inputs[idx].View()

	rawLine := prefix + labelText + inputView + reqTag
	styledLine := rawLine
	if isMissing {
		styledLine = MissingFieldStyle.Render(rawLine)
	} else if isFocused {
		styledLine = SelectedItemStyle.Render(rawLine)
	} else {
		styledLine = ItemStyle.Render(rawLine)
	}

	if lipgloss.Width(styledLine) > innerFieldW {
		styledLine = lipgloss.NewStyle().MaxWidth(innerFieldW).Render(styledLine)
	}
	return styledLine + "\n"
}

func renderArchiveView(m Model) string {
	totalW := m.effectiveWidth()
	totalH := m.effectiveHeight()
	mainW, sideW := m.splitPaneWidths(totalW)
	paneH := m.bodyHeight(totalH)
	sideTopH, sideBottomH := m.splitSideHeights(paneH)

	eng := m.activeEngine()

	var mainContent strings.Builder
	mainContent.WriteString(SubtitleStyle.Render(fmt.Sprintf("SQLITE ARCHIVE [%s // %s]", strings.ToUpper(eng.Name), eng.TableName)) + "\n\n")

	if len(m.Records) == 0 {
		mainContent.WriteString(fmt.Sprintf("No %s records found in SQLite database.\n", eng.Name))
	} else {
		mainContent.WriteString(truncate(fmt.Sprintf("%-26s %-8s %7s", "TITLE", "YEAR", "SCORE"), mainW-4) + "\n")
		mainContent.WriteString(strings.Repeat("-", maxInt(10, mainW-4)) + "\n")
		for i, rec := range m.Records {
			title := extractRecordTitle(rec)
			year := extractRecordYear(rec)
			scaled := db.ScaleScoreFrom100(rec.FinalScore, eng.ScoreType)
			line := fmt.Sprintf("%-26s %-8d %7.2f", truncate(title, 26), year, scaled)
			if i == m.ArchiveCursor {
				mainContent.WriteString(SelectedItemStyle.Render("> "+truncate(line, mainW-6)) + "\n")
			} else {
				mainContent.WriteString(ItemStyle.Render("  "+truncate(line, mainW-6)) + "\n")
			}
		}
	}

	if m.ConfirmDelete {
		targetTitle := m.selectedArchiveTitle()
		mainContent.WriteString("\n" + MissingFieldStyle.Render(fmt.Sprintf("Confirm delete \"%s\"? [y] Yes / [n] No", targetTitle)))
	}
	mainPanel := m.stylePane(PaneMain, mainW, paneH).Render(strings.TrimRight(mainContent.String(), "\n"))

	var detailContent strings.Builder
	detailContent.WriteString(SubtitleStyle.Render("RECORD DETAILS") + "\n\n")
	if len(m.Records) > 0 && m.ArchiveCursor < len(m.Records) {
		rec := m.Records[m.ArchiveCursor]
		var b strings.Builder
		b.WriteString(fmt.Sprintf("Title: %s\n", extractRecordTitle(rec)))
		for _, meta := range eng.AllMetadata() {
			if meta.Key == "title" {
				continue
			}
			if val, ok := rec.Metadata[meta.Key]; ok && val != nil && strings.TrimSpace(fmt.Sprint(val)) != "" {
				b.WriteString(fmt.Sprintf("%s: %v\n", meta.Label, val))
			}
		}
		b.WriteString(fmt.Sprintf("Final Score: %s\n", formatScore100ForEngine(rec.FinalScore, eng.ScoreType)))
		detailContent.WriteString(wrapText(strings.TrimRight(b.String(), "\n"), sideW-4))
	} else {
		detailContent.WriteString("Select a record to inspect details.")
	}
	sideTopPanel := m.stylePane(PaneSideTop, sideW, sideTopH).Render(detailContent.String())

	var actionContent strings.Builder
	actionContent.WriteString(SubtitleStyle.Render("ARCHIVE ACTIONS") + "\n\n")
	actionContent.WriteString("  [j/k] Move cursor\n")
	actionContent.WriteString("  [e]   Edit record\n")
	actionContent.WriteString("  [d]   Delete record\n")
	actionContent.WriteString("  [m]   Switch engine\n")
	actionContent.WriteString("  [Esc] Dashboard\n")
	sideBottomPanel := m.stylePane(PaneSideBottom, sideW, sideBottomH).Render(actionContent.String())

	body := lipgloss.JoinHorizontal(lipgloss.Top, mainPanel, lipgloss.JoinVertical(lipgloss.Left, sideTopPanel, sideBottomPanel))
	return m.composeScreen("MEDIA RATING TUI // SQLITE ARCHIVE", body, "[j/k] Navigate | [e] Edit | [d] Delete | [m] Switch Engine | [Esc] Back")
}

func renderHelpView(m Model) string {
	totalW := m.effectiveWidth()
	totalH := m.effectiveHeight()
	mainW, sideW := m.splitPaneWidths(totalW)
	paneH := m.bodyHeight(totalH)
	sideTopH, sideBottomH := m.splitSideHeights(paneH)

	var mainContent strings.Builder
	mainContent.WriteString(SubtitleStyle.Render("KEYBINDINGS REFERENCE") + "\n\n")
	mainContent.WriteString("  Tab / Up / Down : Navigate form fields or cycle panes\n")
	mainContent.WriteString("  F1              : Jump to Metadata fields\n")
	mainContent.WriteString("  F2 / F3 / F4    : Jump directly to evaluation block 1-3\n")
	mainContent.WriteString("  Alt+P           : Focus Main / Guiding / Benchmark pane\n")
	mainContent.WriteString("  Enter           : Submit questionnaire immediately\n")
	mainContent.WriteString("  m               : Cycle active YAML engine\n")
	mainContent.WriteString("  s               : Open SQLite archive & record editor\n")
	mainContent.WriteString("  e / d           : Edit / Delete selected record in archive\n")
	mainContent.WriteString("  ?               : Toggle help screen\n")
	mainContent.WriteString("  Esc             : Return to dashboard / Cancel\n")
	mainContent.WriteString("  Ctrl+C          : Exit application\n")
	mainPanel := m.stylePane(PaneMain, mainW, paneH).Render(strings.TrimRight(mainContent.String(), "\n"))

	sideTopPanel := m.stylePane(PaneSideTop, sideW, sideTopH).Render(SubtitleStyle.Render("LAYOUT STYLE") + "\n\n" + wrapText("Multi-pane layout with responsive width and height scaling.", sideW-4))
	sideBottomPanel := m.stylePane(PaneSideBottom, sideW, sideBottomH).Render(SubtitleStyle.Render("VALIDATION") + "\n\n" + wrapText("Required fields are marked with *. Press Enter at any time to validate and save.", sideW-4))

	body := lipgloss.JoinHorizontal(lipgloss.Top, mainPanel, lipgloss.JoinVertical(lipgloss.Left, sideTopPanel, sideBottomPanel))
	return m.composeScreen("MEDIA RATING TUI // HELP", body, "[Esc] or [?] Close Help")
}

func formatScore100ForEngine(score100 float64, scoreType config.ScoreType) string {
	scaled := db.ScaleScoreFrom100(score100, scoreType)
	switch strings.ToLower(strings.TrimSpace(string(scoreType))) {
		case "decimal":
			return calculator.FormatScore(scaled, "Decimal")
		case "stars":
			return calculator.FormatScore(scaled, "Stars")
		default:
			return fmt.Sprintf("%.2f/100", scaled)
	}
}

func (m Model) effectiveWidth() int {
	if m.Width >= 40 {
		return m.Width
	}
	return 100
}

func (m Model) effectiveHeight() int {
	if m.Height >= 16 {
		return m.Height
	}
	return 32
}

func (m Model) mainPaneWidth(totalW int) int {
	usable := totalW - 2
	if usable < 36 {
		return usable
	}
	w := int(float64(usable) * 0.62)
	if w < 30 {
		w = 30
	}
	if usable-w < 24 && usable > 54 {
		w = usable - 24
	}
	return w
}

func (m Model) splitPaneWidths(totalW int) (int, int) {
	usable := totalW - 2
	mainW := m.mainPaneWidth(totalW)
	sideW := usable - mainW
	if sideW < 22 {
		sideW = 22
		mainW = maxInt(20, usable-sideW)
	}
	return mainW, sideW
}

func (m Model) bodyHeight(totalH int) int {
	reserved := 3
	if m.ErrorMsg != "" || m.SuccessMsg != "" {
		reserved = 4
	}
	h := totalH - reserved
	if h < 10 {
		return 10
	}
	return h
}

func (m Model) splitSideHeights(paneH int) (int, int) {
	top := paneH / 2
	bottom := paneH - top
	if top < 5 {
		top = 5
	}
	if bottom < 5 {
		bottom = 5
	}
	return top, bottom
}

func (m Model) stylePane(pane ActivePane, width, height int) lipgloss.Style {
	style := PanelStyle
	if m.ActivePane == pane {
		style = ActivePanelStyle
	}
	return style.Width(maxInt(12, width-2)).Height(maxInt(3, height-2))
}

func (m Model) composeScreen(headerTitle, body, helpText string) string {
	w := m.effectiveWidth()
	header := HeaderBarStyle.Width(maxInt(20, w-2)).Render(truncate(headerTitle, maxInt(16, w-4)))

	var banner string
	if m.ErrorMsg != "" {
		banner = ErrorBannerStyle.Width(maxInt(20, w-2)).Render("ERROR: " + truncate(m.ErrorMsg, maxInt(16, w-10)))
	} else if m.SuccessMsg != "" {
		banner = SuccessBannerStyle.Width(maxInt(20, w-2)).Render("SUCCESS: " + truncate(m.SuccessMsg, maxInt(16, w-12)))
	}

	footer := HelpBarStyle.Width(maxInt(20, w-2)).Render(truncate(helpText, maxInt(16, w-4)))

	parts := []string{header, body}
	if banner != "" {
		parts = append(parts, banner)
	}
	parts = append(parts, footer)

	return AppStyle.Render(lipgloss.JoinVertical(lipgloss.Left, parts...))
}

func (m Model) selectedArchiveTitle() string {
	if len(m.Records) > 0 && m.ArchiveCursor < len(m.Records) {
		return extractRecordTitle(m.Records[m.ArchiveCursor])
	}
	return ""
}

func truncate(s string, max int) string {
	if max <= 0 {
		return ""
	}
	runes := []rune(s)
	if len(runes) <= max {
		return s
	}
	if max <= 3 {
		return string(runes[:max])
	}
	return string(runes[:max-3]) + "..."
}

func wrapText(s string, width int) string {
	return wrapTextToWidth(s, width, width)
}

func wrapTextToWidth(s string, firstLineWidth, nextLineWidth int) string {
	if firstLineWidth <= 6 {
		return strings.TrimSpace(s)
	}
	if nextLineWidth <= 6 {
		nextLineWidth = firstLineWidth
	}

	paragraphs := strings.Split(s, "\n")
	out := make([]string, 0, len(paragraphs))
	for _, p := range paragraphs {
		words := strings.Fields(p)
		if len(words) == 0 {
			out = append(out, "")
			continue
		}
		limit := firstLineWidth
		line := words[0]
		for _, w := range words[1:] {
			candidate := line + " " + w
			if lipgloss.Width(candidate) <= limit {
				line = candidate
			} else {
				out = append(out, line)
				line = w
				limit = nextLineWidth
			}
		}
		out = append(out, line)
	}
	return strings.Join(out, "\n")
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}
