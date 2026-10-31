package ui

import (
	"strings"
)

func renderAnimeForm(m Model) string {
	var sb strings.Builder
	sb.WriteString(TitleStyle.Render("ANIME EVALUATION QUESTIONNAIRE"))
	sb.WriteString("\n\n")

	sections := []struct {
		Name  string
		Start int
		End   int
	}{
		{"METADATA", 0, 4},
		{"BLOCCO 1: NARRATIVE, WORLDBUILDING AND CHARACTERS (Weight: 2.0)", 5, 7},
		{"BLOCCO 2: VISUAL ARTS, ANIMATION, AND DIRECTING (Weight: 1.0)", 8, 11},
		{"BLOCCO 3: AUDIO AND SOUND DESIGN (Weight: 1.0)", 12, 15},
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
