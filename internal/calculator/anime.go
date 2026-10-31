package calculator

import (
	"media-rating-tui/internal/config"
	"media-rating-tui/internal/models"
)

// CalculateAnimeScore computes the weighted final score for an anime using external configuration weights and normalizations.
func CalculateAnimeScore(a *models.Anime, cfg config.MediaConfig) float64 {
	st := cfg.Score
	sw := cfg.SectionWeight
	bw := cfg.BlockWeight

	getWeight := func(key string, defaultVal float64) float64 {
		if val, ok := sw[key]; ok {
			return val
		}
		return defaultVal
	}

	wPlot := getWeight("ScorePlot", 1.0)
	wWorld := getWeight("ScoreWorldBuilding", 1.0)
	wChar := getWeight("ScoreCharacter", 1.0)
	wCharDesign := getWeight("ScoreCharDesign", 2.0)
	wAnimations := getWeight("ScoreAnimations", 2.0)
	wDirection := getWeight("ScoreDirection", 2.0)
	wBackdrops := getWeight("ScoreBackdrops", 1.0)
	wOP := getWeight("ScoreOP", 2.0)
	wOST := getWeight("ScoreOST", 3.0)
	wED := getWeight("ScoreED", 2.0)
	wSync := getWeight("ScoreSync", 1.0)

	b1Weight := bw["block1"]
	if b1Weight == 0 {
		b1Weight = 2.0
	}
	b2Weight := bw["block2"]
	if b2Weight == 0 {
		b2Weight = 1.0
	}
	b3Weight := bw["block3"]
	if b3Weight == 0 {
		b3Weight = 1.0
	}

	pPlot := NormalizeScore(a.ScorePlot, st)
	pWorld := NormalizeScore(a.ScoreWorldBuilding, st)
	pChar := NormalizeScore(a.ScoreCharacter, st)
	pCharDesign := NormalizeScore(a.ScoreCharDesign, st)
	pAnimations := NormalizeScore(a.ScoreAnimations, st)
	pDirection := NormalizeScore(a.ScoreDirection, st)
	pBackdrops := NormalizeScore(a.ScoreBackdrops, st)
	pOP := NormalizeScore(a.ScoreOP, st)
	pOST := NormalizeScore(a.ScoreOST, st)
	pED := NormalizeScore(a.ScoreED, st)
	pSync := NormalizeScore(a.ScoreSync, st)

	// Block 1: Narrative and Characters
	block1SumWeighted := (pPlot * wPlot) + (pWorld * wWorld) + (pChar * wChar)
	block1SumWeights := wPlot + wWorld + wChar
	block1Avg := 0.0
	if block1SumWeights > 0 {
		block1Avg = block1SumWeighted / block1SumWeights
	}
	block1Weighted := block1Avg * b1Weight

	// Block 2: Visual Arts, Animation and Direction
	block2SumWeighted := (pCharDesign * wCharDesign) + (pAnimations * wAnimations) + (pDirection * wDirection) + (pBackdrops * wBackdrops)
	block2SumWeights := wCharDesign + wAnimations + wDirection + wBackdrops
	block2Avg := 0.0
	if block2SumWeights > 0 {
		block2Avg = block2SumWeighted / block2SumWeights
	}
	block2Weighted := block2Avg * b2Weight

	// Block 3: Audio and Sound Design
	block3SumWeighted := (pOP * wOP) + (pOST * wOST) + (pED * wED) + (pSync * wSync)
	block3SumWeights := wOP + wOST + wED + wSync
	block3Avg := 0.0
	if block3SumWeights > 0 {
		block3Avg = block3SumWeighted / block3SumWeights
	}
	block3Weighted := block3Avg * b3Weight

	// Final Calculation
	divisor := (b1Weight + b2Weight + b3Weight)
	if divisor == 0 {
		divisor = 4.0
	}
	totalScore100 := (block1Weighted + block2Weighted + block3Weighted) / divisor
	total := totalScore100 / 10.0

	if total < 0 {
		return 0.0
	}
	if total > 10 {
		return 10.0
	}
	return total
}
