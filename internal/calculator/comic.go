package calculator

import (
	"media-rating-tui/internal/config"
	"media-rating-tui/internal/models"
)

// CalculateComicScore computes the weighted final score for a comic using external configuration weights and normalizations.
func CalculateComicScore(c *models.Comic, cfg config.MediaConfig) float64 {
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
	wDrawing := getWeight("ScoreDrawing", 1.5)
	wDirection := getWeight("ScoreDirection", 2.0)
	wInkingColor := getWeight("ScoreInkingColor", 1.0)
	wPaneling := getWeight("ScorePaneling", 2.0)
	wPacing := getWeight("ScorePacing", 2.0)
	wLettering := getWeight("ScoreLettering", 1.0)

	b1Weight := bw["block1"]
	if b1Weight == 0 {
		b1Weight = 1.5
	}
	b2Weight := bw["block2"]
	if b2Weight == 0 {
		b2Weight = 1.0
	}
	b3Weight := bw["block3"]
	if b3Weight == 0 {
		b3Weight = 1.0
	}

	pPlot := NormalizeScore(c.ScorePlot, st)
	pWorld := NormalizeScore(c.ScoreWorldBuilding, st)
	pChar := NormalizeScore(c.ScoreCharacter, st)
	pDrawing := NormalizeScore(c.ScoreDrawing, st)
	pDirection := NormalizeScore(c.ScoreDirection, st)
	pInkingColor := NormalizeScore(c.ScoreInkingColor, st)
	pPaneling := NormalizeScore(c.ScorePaneling, st)
	pPacing := NormalizeScore(c.ScorePacing, st)
	pLettering := NormalizeScore(c.ScoreLettering, st)

	// Block 1: Story and Narrative
	block1SumWeighted := (pPlot * wPlot) + (pWorld * wWorld) + (pChar * wChar)
	block1SumWeights := wPlot + wWorld + wChar
	block1Avg := 0.0
	if block1SumWeights > 0 {
		block1Avg = block1SumWeighted / block1SumWeights
	}
	block1Weighted := block1Avg * b1Weight

	// Block 2: Visual Art and Direction
	block2SumWeighted := (pDrawing * wDrawing) + (pDirection * wDirection) + (pInkingColor * wInkingColor)
	block2SumWeights := wDrawing + wDirection + wInkingColor
	block2Avg := 0.0
	if block2SumWeights > 0 {
		block2Avg = block2SumWeighted / block2SumWeights
	}
	block2Weighted := block2Avg * b2Weight

	// Block 3: Paneling, Flow and Lettering
	block3SumWeighted := (pPaneling * wPaneling) + (pPacing * wPacing) + (pLettering * wLettering)
	block3SumWeights := wPaneling + wPacing + wLettering
	block3Avg := 0.0
	if block3SumWeights > 0 {
		block3Avg = block3SumWeighted / block3SumWeights
	}
	block3Weighted := block3Avg * b3Weight

	divisor := (b1Weight + b2Weight + b3Weight)
	if divisor == 0 {
		divisor = 3.5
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
