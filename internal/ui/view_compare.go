package ui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// View satisfies the tea.Model interface.
func (m Model) View() string {
	if m.State == StateHelp {
		return renderHelpView(m)
	}

	if m.State == StateArchive {
		return renderArchiveView(m)
	}

	if m.State == StateForm {
		if m.MediaType == MediaComic {
			return renderComicForm(m)
		} else if m.MediaType == MediaAnime {
			return renderAnimeForm(m)
		}
		return renderGenericForm(m)
	}

	totalW := m.effectiveWidth()
	totalH := m.effectiveHeight()
	mainW, sideW := m.splitPaneWidths(totalW)
	paneH := m.bodyHeight(totalH)
	sideTopH, sideBottomH := m.splitSideHeights(paneH)

	var mainContent strings.Builder
	mainContent.WriteString(SubtitleStyle.Render("ACTIVE ENGINE & ACTIONS") + "\n\n")
	mainContent.WriteString(fmt.Sprintf("Active Engine: %s\n", lipgloss.NewStyle().Bold(true).Foreground(ColorPrimary).Render(m.currentMediaLabel())))
	mainContent.WriteString(fmt.Sprintf("Score Scale:   %s\n\n", strings.ToUpper(m.getMediaConfig().Score)))
	mainContent.WriteString("Commands:\n")
	mainContent.WriteString("  [Enter] Open Evaluation Questionnaire\n")
	mainContent.WriteString("  [m]     Toggle Media Type (Comic / Anime)\n")
	mainContent.WriteString("  [s]     Open SQLite Archive & Record Editor\n")
	mainContent.WriteString("  [Tab]   Cycle Panels\n")
	mainContent.WriteString("  [?]     Open Keybindings Help\n")
	mainPanel := m.stylePane(PaneMain, mainW, paneH).Render(strings.TrimRight(mainContent.String(), "\n"))

	var topContent strings.Builder
	topContent.WriteString(SubtitleStyle.Render("ARCHIVE SUMMARY") + "\n\n")
	topContent.WriteString(fmt.Sprintf("Comics in DB: %d\n", len(m.ComicsList)))
	topContent.WriteString(fmt.Sprintf("Anime in DB:  %d\n", len(m.AnimeList)))
	topContent.WriteString(fmt.Sprintf("Scale Mode:   %s\n", m.getMediaConfig().Score))
	sideTopPanel := m.stylePane(PaneSideTop, sideW, sideTopH).Render(strings.TrimRight(topContent.String(), "\n"))

	var bottomContent strings.Builder
	bottomContent.WriteString(SubtitleStyle.Render("RECENT ENTRIES") + "\n\n")
	if m.MediaType == MediaComic {
		if len(m.ComicsList) == 0 {
			bottomContent.WriteString("No comics stored yet.\n")
		} else {
			for i := 0; i < len(m.ComicsList) && i < 5; i++ {
				c := m.ComicsList[i]
				bottomContent.WriteString(truncate(fmt.Sprintf("%-16s %5.2f", c.Title, c.FinalScore), sideW-4) + "\n")
			}
		}
	} else {
		if len(m.AnimeList) == 0 {
			bottomContent.WriteString("No anime stored yet.\n")
		} else {
			for i := 0; i < len(m.AnimeList) && i < 5; i++ {
				a := m.AnimeList[i]
				bottomContent.WriteString(truncate(fmt.Sprintf("%-16s %5.2f", a.Title, a.FinalScore), sideW-4) + "\n")
			}
		}
	}
	sideBottomPanel := m.stylePane(PaneSideBottom, sideW, sideBottomH).Render(strings.TrimRight(bottomContent.String(), "\n"))

	body := lipgloss.JoinHorizontal(lipgloss.Top, mainPanel, lipgloss.JoinVertical(lipgloss.Left, sideTopPanel, sideBottomPanel))
	return m.composeScreen("MEDIA RATING TUI // DASHBOARD", body, "[Enter] Evaluate | [m] Switch Media | [s] Archive | [?] Help | [Ctrl+C] Quit")
}

func renderGenericForm(m Model) string {
	totalW := m.effectiveWidth()
	totalH := m.effectiveHeight()
	mainW, sideW := m.splitPaneWidths(totalW)
	paneH := m.bodyHeight(totalH)
	sideTopH, sideBottomH := m.splitSideHeights(paneH)

	var mainContent strings.Builder
	mainContent.WriteString(SubtitleStyle.Render("GENERIC QUESTIONNAIRE (* = Required)") + "\n\n")
	for i := range m.Inputs {
		prefix := "  "
		if m.FocusIndex == i && m.ActivePane == PaneMain {
			prefix = "> "
			mainContent.WriteString(SelectedItemStyle.Render(prefix+m.Inputs[i].View()) + "\n")
		} else {
			mainContent.WriteString(ItemStyle.Render(prefix+m.Inputs[i].View()) + "\n")
		}
	}
	mainPanel := m.stylePane(PaneMain, mainW, paneH).Render(strings.TrimRight(mainContent.String(), "\n"))

	var guideContent strings.Builder
	guideContent.WriteString(SubtitleStyle.Render("GUIDING QUESTIONS") + "\n\n")
	if m.FocusIndex >= 0 && m.FocusIndex < len(m.FieldSpecs) {
		guideContent.WriteString(wrapText(m.FieldSpecs[m.FocusIndex].GuideQuestion, sideW-4))
	}
	sideTopPanel := m.stylePane(PaneSideTop, sideW, sideTopH).Render(guideContent.String())

	sideBottomPanel := m.stylePane(PaneSideBottom, sideW, sideBottomH).Render(SubtitleStyle.Render("BENCHMARK") + "\n\nGeneric scale mode active.")

	body := lipgloss.JoinHorizontal(lipgloss.Top, mainPanel, lipgloss.JoinVertical(lipgloss.Left, sideTopPanel, sideBottomPanel))
	return m.composeScreen("MEDIA RATING TUI // GENERIC QUESTIONNAIRE", body, "[Tab] Field | [Enter] Submit | [Esc] Cancel")
}

func renderArchiveView(m Model) string {
	totalW := m.effectiveWidth()
	totalH := m.effectiveHeight()
	mainW, sideW := m.splitPaneWidths(totalW)
	paneH := m.bodyHeight(totalH)
	sideTopH, sideBottomH := m.splitSideHeights(paneH)

	var mainContent strings.Builder
	mainContent.WriteString(SubtitleStyle.Render(fmt.Sprintf("SQLITE ARCHIVE [%s]", m.currentMediaLabel())) + "\n\n")

	if m.MediaType == MediaComic {
		if len(m.ComicsList) == 0 {
			mainContent.WriteString("No comic records found in SQLite database.\n")
		} else {
			mainContent.WriteString(truncate(fmt.Sprintf("%-22s %-14s %-6s %6s", "TITLE", "AUTHOR", "YEAR", "SCORE"), mainW-4) + "\n")
			mainContent.WriteString(strings.Repeat("-", maxInt(10, mainW-4)) + "\n")
			for i, c := range m.ComicsList {
				line := fmt.Sprintf("%-22s %-14s %-6d %6.2f", truncate(c.Title, 22), truncate(c.Author, 14), c.Year, c.FinalScore)
				if i == m.ArchiveCursor {
					mainContent.WriteString(SelectedItemStyle.Render("> "+truncate(line, mainW-6)) + "\n")
				} else {
					mainContent.WriteString(ItemStyle.Render("  "+truncate(line, mainW-6)) + "\n")
				}
			}
		}
	} else if m.MediaType == MediaAnime {
		if len(m.AnimeList) == 0 {
			mainContent.WriteString("No anime records found in SQLite database.\n")
		} else {
			mainContent.WriteString(truncate(fmt.Sprintf("%-22s %-14s %-6s %6s", "TITLE", "STUDIO", "YEAR", "SCORE"), mainW-4) + "\n")
			mainContent.WriteString(strings.Repeat("-", maxInt(10, mainW-4)) + "\n")
			for i, a := range m.AnimeList {
				line := fmt.Sprintf("%-22s %-14s %-6d %6.2f", truncate(a.Title, 22), truncate(a.Studio, 14), a.Year, a.FinalScore)
				if i == m.ArchiveCursor {
					mainContent.WriteString(SelectedItemStyle.Render("> "+truncate(line, mainW-6)) + "\n")
				} else {
					mainContent.WriteString(ItemStyle.Render("  "+truncate(line, mainW-6)) + "\n")
				}
			}
		}
	} else {
		mainContent.WriteString("Archive view not available for this media type.\n")
	}

	if m.ConfirmDelete {
		targetTitle := m.selectedArchiveTitle()
		mainContent.WriteString("\n" + MissingFieldStyle.Render(fmt.Sprintf("Confirm delete \"%s\"? [y] Yes / [n] No", targetTitle)))
	}
	mainPanel := m.stylePane(PaneMain, mainW, paneH).Render(strings.TrimRight(mainContent.String(), "\n"))

	var detailContent strings.Builder
	detailContent.WriteString(SubtitleStyle.Render("RECORD DETAILS") + "\n\n")
	if m.MediaType == MediaComic && len(m.ComicsList) > 0 && m.ArchiveCursor < len(m.ComicsList) {
		c := m.ComicsList[m.ArchiveCursor]
		detailContent.WriteString(wrapText(fmt.Sprintf("Title: %s\nAuthor: %s\nArtist: %s\nPublisher: %s\nYear: %d\nFinal: %.2f", c.Title, c.Author, c.Artist, c.Publisher, c.Year, c.FinalScore), sideW-4))
	} else if m.MediaType == MediaAnime && len(m.AnimeList) > 0 && m.ArchiveCursor < len(m.AnimeList) {
		a := m.AnimeList[m.ArchiveCursor]
		detailContent.WriteString(wrapText(fmt.Sprintf("Title: %s\nStudio: %s\nDirector: %s\nEpisodes: %d\nYear: %d\nFinal: %.2f", a.Title, a.Studio, a.Director, a.Episodes, a.Year, a.FinalScore), sideW-4))
	} else {
		detailContent.WriteString("Select a record to inspect details.")
	}
	sideTopPanel := m.stylePane(PaneSideTop, sideW, sideTopH).Render(detailContent.String())

	var actionContent strings.Builder
	actionContent.WriteString(SubtitleStyle.Render("ARCHIVE ACTIONS") + "\n\n")
	actionContent.WriteString("  [j/k] Move cursor\n")
	actionContent.WriteString("  [e]   Edit record\n")
	actionContent.WriteString("  [d]   Delete record\n")
	actionContent.WriteString("  [m]   Switch media\n")
	actionContent.WriteString("  [Esc] Dashboard\n")
	sideBottomPanel := m.stylePane(PaneSideBottom, sideW, sideBottomH).Render(actionContent.String())

	body := lipgloss.JoinHorizontal(lipgloss.Top, mainPanel, lipgloss.JoinVertical(lipgloss.Left, sideTopPanel, sideBottomPanel))
	return m.composeScreen("MEDIA RATING TUI // SQLITE ARCHIVE", body, "[j/k] Navigate | [e] Edit | [d] Delete | [m] Switch Media | [Esc] Back")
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
	mainContent.WriteString("  F1 / F2 / F3    : Jump directly to evaluation block\n")
	mainContent.WriteString("  Alt+P           : Focus Main / Guiding / Benchmark pane\n")
	mainContent.WriteString("  Enter           : Submit questionnaire immediately\n")
	mainContent.WriteString("  m               : Switch active media type\n")
	mainContent.WriteString("  s               : Open SQLite archive & record editor\n")
	mainContent.WriteString("  e / d           : Edit / Delete selected record in archive\n")
	mainContent.WriteString("  ?               : Toggle help screen\n")
	mainContent.WriteString("  Esc             : Return to dashboard / Cancel\n")
	mainContent.WriteString("  Ctrl+C          : Exit application\n")
	mainPanel := m.stylePane(PaneMain, mainW, paneH).Render(strings.TrimRight(mainContent.String(), "\n"))

	sideTopPanel := m.stylePane(PaneSideTop, sideW, sideTopH).Render(SubtitleStyle.Render("LAYOUT STYLE") + "\n\n" + wrapText("Mlti-pane layout with responsive width and height scaling.", sideW-4))
	sideBottomPanel := m.stylePane(PaneSideBottom, sideW, sideBottomH).Render(SubtitleStyle.Render("VALIDATION") + "\n\n" + wrapText("Required fields are marked with *. Press Enter at any time to validate and save.", sideW-4))

	body := lipgloss.JoinHorizontal(lipgloss.Top, mainPanel, lipgloss.JoinVertical(lipgloss.Left, sideTopPanel, sideBottomPanel))
	return m.composeScreen("MEDIA RATING TUI // HELP", body, "[Esc] or [?] Close Help")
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
	// Reserve lines for header bar, optional feedback banner, and footer bar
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

func (m Model) missingIndexSet() ([]int, map[int]bool) {
	var indices []int
	set := make(map[int]bool)
	for i, spec := range m.FieldSpecs {
		if !spec.Required || i >= len(m.Inputs) {
			continue
		}
		if strings.TrimSpace(m.Inputs[i].Value()) == "" {
			indices = append(indices, i)
			set[i] = true
		}
	}
	return indices, set
}

func (m Model) selectedArchiveTitle() string {
	if m.MediaType == MediaComic && len(m.ComicsList) > 0 && m.ArchiveCursor < len(m.ComicsList) {
		return m.ComicsList[m.ArchiveCursor].Title
	}
	if m.MediaType == MediaAnime && len(m.AnimeList) > 0 && m.ArchiveCursor < len(m.AnimeList) {
		return m.AnimeList[m.ArchiveCursor].Title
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
	if width <= 8 {
		return s
	}
	paragraphs := strings.Split(s, "\n")
	out := make([]string, 0, len(paragraphs))
	for _, p := range paragraphs {
		words := strings.Fields(p)
		if len(words) == 0 {
			out = append(out, "")
			continue
		}
		line := words[0]
		for _, w := range words[1:] {
			if len([]rune(line+" "+w)) <= width {
				line += " " + w
			} else {
				out = append(out, line)
				line = w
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
