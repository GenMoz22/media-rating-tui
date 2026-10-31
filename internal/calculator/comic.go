package calculator

import "media-rating-tui/internal/models"

// CalculateComicScore computes the weighted final score for a comic
func CalculateComicScore(c *models.Comic) float64 {
	// Block 1: Story and Narrative (Weight: 1.5)
	block1Avg := (c.ScorePlot + c.ScoreWorldBuilding + c.ScoreCharacter) / 3.0
	block1Weighted := block1Avg * 1.5

	// Block 2: Visual Art and Direction (Weight: 1.0)
	block2Avg := (c.ScoreDrawing*1.5 + c.ScoreDirection*2.0 + c.ScoreInkingColor*1.0) / 4.5
	block2Weighted := block2Avg * 1.0

	// Block 3: Paneling, Flow and Lettering (Weight: 1.0)
	block3Avg := (c.ScorePaneling*2.0 + c.ScorePacing*2.0 + c.ScoreLettering*1.0) / 5.0
	block3Weighted := block3Avg * 1.0

	// Final Calculation
	total := (block1Weighted + block2Weighted + block3Weighted) / 3.5
	if total < 0 {
		return 0.0
	}
	if total > 10 {
		return 10.0
	}
	return total
}
