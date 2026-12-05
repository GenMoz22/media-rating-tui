package ui

import (
	"fmt"
	"strings"

	"media-rating-tui/internal/db"

	"github.com/charmbracelet/lipgloss"
)

// View satisfies the tea.Model interface.
func (m Model) View() string {
	if m.State == StateHelp {
		return renderHelpView()
	}

	if m.State == StateArchive {
		return renderArchiveView(m)
	}

	if m.State == StateForm {
		if m.MediaType == MediaComic {
			return renderComicForm(m)
		} else if m.MediaType == MediaAnime {
			return renderAnimeForm(m)
		} else {
			return renderGenericForm(m)
		}
	}

	var sb strings.Builder
	sb.WriteString(TitleStyle.Render("MEDIA RATING TUI - DASHBOARD"))
	sb.WriteString("\n\n")

	mediaName := "COMIC"
	if m.MediaType == MediaAnime {
		mediaName = "ANIME"
	} else if m.MediaType == MediaBook {
		mediaName = "BOOK (Future Expansion)"
	} else if m.MediaType == MediaMovie {
		mediaName = "MOVIE (Future Expansion)"
	}

	var dashPanel strings.Builder
	dashPanel.WriteString(SubtitleStyle.Render("ACTIVE ENGINE PANEL") + "\n\n")
	dashPanel.WriteString(fmt.Sprintf("Current Engine: %s\n\n", lipgloss.NewStyle().Bold(true).Foreground(ColorPrimary).Render(mediaName)))
	dashPanel.WriteString("Actions:\n")
	dashPanel.WriteString("  [Enter] Start New Evaluation Questionnaire\n")
	dashPanel.WriteString("  [m]     Toggle Media Type (Comic -> Anime -> Book -> Movie)\n")
	dashPanel.WriteString("  [s]     View SQLite Database Archive & Edit Records\n")
	sb.WriteString(ActivePanelStyle.Render(dashPanel.String()) + "\n")

	if m.SuccessMsg != "" {
		sb.WriteString(lipgloss.NewStyle().Foreground(ColorHighlight).Render(m.SuccessMsg) + "\n")
	}
	if m.ErrorMsg != "" {
		sb.WriteString(lipgloss.NewStyle().Foreground(ColorDanger).Render("Error: "+m.ErrorMsg) + "\n")
	}

	sb.WriteString(HelpBarStyle.Render("[?] Toggle Help Overlay    [Ctrl+C] Exit Application"))
	return sb.String()
}

func renderGenericForm(m Model) string {
	var sb strings.Builder
	sb.WriteString(TitleStyle.Render("GENERIC EVALUATION QUESTIONNAIRE"))
	sb.WriteString("\n\n")

	var panel strings.Builder
	panel.WriteString(SubtitleStyle.Render("BASIC METADATA & SCORE") + "\n")
	for i := range m.Inputs {
		cursor := "  "
		if m.FocusIndex == i {
			cursor = "> "
			panel.WriteString(SelectedItemStyle.Render(cursor+m.Inputs[i].View()) + "\n")
		} else {
			panel.WriteString(ItemStyle.Render(cursor+m.Inputs[i].View()) + "\n")
		}
	}
	sb.WriteString(ActivePanelStyle.Render(panel.String()) + "\n")
	sb.WriteString(HelpBarStyle.Render("[Tab/Up/Down] Navigate | [Enter] Confirm & Submit | [Esc] Cancel"))
	return sb.String()
}

func renderArchiveView(m Model) string {
	var sb strings.Builder
	sb.WriteString(TitleStyle.Render("SQLITE DATABASE ARCHIVE & RECORD EDITOR"))
	sb.WriteString("\n\n")

	var panel strings.Builder
	if m.MediaType == MediaComic {
		comics, err := db.GetAllComics(m.DB)
		if err != nil || len(comics) == 0 {
			panel.WriteString("No comic records found in database.\n")
		} else {
			panel.WriteString(fmt.Sprintf("%-25s | %-15s | %-6s | %-5s\n", "TITLE", "AUTHOR", "YEAR", "SCORE"))
			panel.WriteString(strings.Repeat("-", 60) + "\n")
			for i, c := range comics {
				line := fmt.Sprintf("%-25s | %-15s | %-6d | %.2f", truncate(c.Title, 25), truncate(c.Author, 15), c.Year, c.FinalScore)
				if i == m.ArchiveCursor {
					panel.WriteString(SelectedItemStyle.Render("> " + line) + "\n")
				} else {
					panel.WriteString("  " + line + "\n")
				}
			}
		}
	} else if m.MediaType == MediaAnime {
		animeList, err := db.GetAllAnime(m.DB)
		if err != nil || len(animeList) == 0 {
			panel.WriteString("No anime records found in database.\n")
		} else {
			panel.WriteString(fmt.Sprintf("%-25s | %-15s | %-6s | %-5s\n", "TITLE", "STUDIO", "YEAR", "SCORE"))
			panel.WriteString(strings.Repeat("-", 60) + "\n")
			for i, a := range animeList {
				line := fmt.Sprintf("%-25s | %-15s | %-6d | %.2f", truncate(a.Title, 25), truncate(a.Studio, 15), a.Year, a.FinalScore)
				if i == m.ArchiveCursor {
					panel.WriteString(SelectedItemStyle.Render("> " + line) + "\n")
				} else {
					panel.WriteString("  " + line + "\n")
				}
			}
		}
	} else {
		panel.WriteString("Archive view not implemented yet for this media type.\n")
	}

	sb.WriteString(ActivePanelStyle.Render(panel.String()) + "\n")

	if m.ConfirmDelete {
		targetTitle := ""
		var targetID int64
		if m.MediaType == MediaComic && len(m.ComicsList) > 0 && m.ArchiveCursor < len(m.ComicsList) {
			targetTitle = m.ComicsList[m.ArchiveCursor].Title
			targetID = m.ComicsList[m.ArchiveCursor].ID
		} else if m.MediaType == MediaAnime && len(m.AnimeList) > 0 && m.ArchiveCursor < len(m.AnimeList) {
			targetTitle = m.AnimeList[m.ArchiveCursor].Title
			targetID = m.AnimeList[m.ArchiveCursor].ID
		}
		confirmText := fmt.Sprintf("CONFIRM DELETE: \"%s\" (ID %d) — Press [y] to delete or [n/Esc] to cancel.", targetTitle, targetID)
		sb.WriteString(lipgloss.NewStyle().Bold(true).Foreground(ColorDanger).Render(confirmText) + "\n")
	}

	if m.SuccessMsg != "" {
		sb.WriteString(lipgloss.NewStyle().Foreground(ColorHighlight).Render(m.SuccessMsg) + "\n")
	}
	if m.ErrorMsg != "" {
		sb.WriteString(lipgloss.NewStyle().Foreground(ColorDanger).Render("Error: "+m.ErrorMsg) + "\n")
	}

	sb.WriteString(HelpBarStyle.Render("[j/k] Up/Down | [e] Edit Selected Record | [d] Delete Selected Record | [Esc] Return to Dashboard"))
	return sb.String()
}

func renderHelpView() string {
	var sb strings.Builder
	sb.WriteString(TitleStyle.Render("HELP & KEYBINDINGS"))
	sb.WriteString("\n\n")

	var panel strings.Builder
	panel.WriteString(SubtitleStyle.Render("KEYBINDINGS REFERENCE") + "\n\n")
	panel.WriteString("  Tab / Up / Down : Navigate form fields\n")
	panel.WriteString("  m               : Switch media type (Comic / Anime / Book / Movie)\n")
	panel.WriteString("  F1 / F2 / F3    : Jump directly to evaluation block\n")
	panel.WriteString("  Enter           : Submit form or start evaluation\n")
	panel.WriteString("  s               : Open SQLite database archive & record editor\n")
	panel.WriteString("  e               : Edit selected record in archive view\n")
	panel.WriteString("  d               : Delete selected record in archive view\n")
	panel.WriteString("  ?               : Toggle help screen\n")
	panel.WriteString("  Esc             : Back / Clear filter\n")
	panel.WriteString("  Ctrl+C          : Exit application\n")
	sb.WriteString(ActivePanelStyle.Render(panel.String()) + "\n")

	sb.WriteString(HelpBarStyle.Render("[Esc] Exit help overlay"))
	return sb.String()
}

func truncate(s string, max int) string {
	if len(s) <= max {
		return s
	}
	return s[:max-3] + "..."
}
