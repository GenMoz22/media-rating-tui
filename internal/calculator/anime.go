package calculator

import "media-rating-tui/internal/models"

// CalculateAnimeScore computes the weighted final score for an anime
func CalculateAnimeScore(a *models.Anime) float64 {
	// Block 1: Narrative and Characters (Weight: 2.0)
	block1Avg := (a.ScorePlot + a.ScoreWorldBuilding + a.ScoreCharacter) / 3.0
	block1Weighted := block1Avg * 2.0

	// Block 2: Visual Arts, Animation and Direction (Weight: 1.0)
	block2Avg := (a.ScoreCharDesign*2.0 + a.ScoreAnimations*2.0 + a.ScoreDirection*2.0 + a.ScoreBackdrops*1.0) / 7.0
	block2Weighted := block2Avg * 1.0

	// Block 3: Audio and Sound Design (Weight: 1.0)
	block3Avg := (a.ScoreOP*2.0 + a.ScoreOST*3.0 + a.ScoreED*2.0 + a.ScoreSync*1.0) / 8.0
	block3Weighted := block3Avg * 1.0

	// Final Calculation
	total := (block1Weighted + block2Weighted + block3Weighted) / 4.0
	if total < 0 {
		return 0.0
	}
	if total > 10 {
		return 10.0
	}
	return total
}
