package ui

import (
	"strings"
)

func renderComicForm(m Model) string {
	var sb strings.Builder
	sb.WriteString(TitleStyle.Render("COMIC EVALUATION QUESTIONNAIRE"))
	sb.WriteString("\n\n")

	sections := []struct {
		Name  string
		Start int
		End   int
	}{
		{"METADATA", 0, 4},
		{"BLOCCO 1: NARRATIVE, WORLDBUILDING AND CHARACTERS (Weight: 1.5)", 5, 7},
		{"BLOCCO 2: VISUAL ARTS AND DIRECTING (Weight: 1.0)", 8, 10},
		{"BLOCCO 3: PANELING, FLOW, AND LETTERING (Weight: 1.0)", 11, 13},
	}

	for _, sec := range sections {
		var blockContent strings.Builder
		blockContent.WriteString(SubtitleStyle.Render(sec.Name) + "\n")
		isActiveBlock := false
		for i := sec.Start; i <= sec.End; i++ {
			if i < len(m.Inputs) {
				cursor := "  "
				if m.FocusIndex == i {
					isActiveBlock = true
					cursor = "> "
					blockContent.WriteString(SelectedItemStyle.Render(cursor+m.Inputs[i].View()) + "\n")
				} else {
					blockContent.WriteString(ItemStyle.Render(cursor+m.Inputs[i].View()) + "\n")
				}
			}
		}

		if isActiveBlock {
			sb.WriteString(ActivePanelStyle.Render(blockContent.String()) + "\n")
		} else {
			sb.WriteString(PanelStyle.Render(blockContent.String()) + "\n")
		}
	}

	sb.WriteString(HelpBarStyle.Render("[Tab/Up/Down] Navigate | [F1-F3] Jump Block | [Enter] Confirm & Submit | [Esc] Cancel"))
	return sb.String()
}
