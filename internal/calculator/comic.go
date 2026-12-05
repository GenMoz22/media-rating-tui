package calculator

import (
	"media-rating-tui/internal/config"
	"media-rating-tui/internal/models"
)

// CalculateComicScoreFromEngine evaluates a Comic record using a dynamic EngineConfig.
func CalculateComicScoreFromEngine(c *models.Comic, engineCfg config.EngineConfig) (float64, error) {
	if c == nil {
		return 0.0, nil
	}

	rawScores := map[string]float64{
		"score_plot":         c.ScorePlot,
		"score_worldbuilding": c.ScoreWorldBuilding,
		"score_character":    c.ScoreCharacter,
		"score_drawing":      c.ScoreDrawing,
		"score_direction":    c.ScoreDirection,
		"score_inking_color": c.ScoreInkingColor,
		"score_paneling":     c.ScorePaneling,
		"score_pacing":       c.ScorePacing,
		"score_lettering":    c.ScoreLettering,
	}

	res, err := EvaluateEngine(engineCfg, rawScores)
	if err != nil {
		return 0.0, err
	}

	return res.FinalScore10, nil
}

// CalculateComicScore preserves legacy MediaConfig compatibility by building a Comics EngineConfig
// and delegating to EvaluateEngine.
func CalculateComicScore(c *models.Comic, cfg config.MediaConfig) float64 {
	if c == nil {
		return 0.0
	}

	scoreType := cfg.Score
	if scoreType == "" {
		scoreType = string(config.ScoreTypeStars)
	}

	getSecWeight := func(id string, fallback float64) float64 {
		if cfg.SectionWeight != nil {
			if w, ok := cfg.SectionWeight[id]; ok && w > 0 {
				return w
			}
		}
		return fallback
	}

	getBlockWeight := func(id string, fallback float64) float64 {
		if cfg.BlockWeight != nil {
			if w, ok := cfg.BlockWeight[id]; ok && w > 0 {
				return w
			}
		}
		return fallback
	}

	engineCfg := config.EngineConfig{
		Name:  "Comics",
		Score: scoreType,
		Metadata: config.MetadataConfig{
			Required: []string{"Title"},
		},
		Questionnaire: config.QuestionnaireConfig{
			Blocks: []config.BlockConfig{
				{
					ID:     "block1",
					Name:   "Writing & Story",
					Weight: getBlockWeight("block1", 1.5),
					Sections: []config.SectionConfig{
						{ID: "score_plot", Name: "Plot", Weight: getSecWeight("ScorePlot", 1.0)},
						{ID: "score_worldbuilding", Name: "Worldbuilding", Weight: getSecWeight("ScoreWorldBuilding", 1.0)},
						{ID: "score_character", Name: "Characters", Weight: getSecWeight("ScoreCharacter", 1.0)},
					},
				},
				{
					ID:     "block2",
					Name:   "Artwork & Color",
					Weight: getBlockWeight("block2", 1.0),
					Sections: []config.SectionConfig{
						{ID: "score_drawing", Name: "Drawing", Weight: getSecWeight("ScoreDrawing", 1.5)},
						{ID: "score_inking_color", Name: "Inking & Color", Weight: getSecWeight("ScoreInkingColor", 1.0)},
					},
				},
				{
					ID:     "block3",
					Name:   "Sequential Craft",
					Weight: getBlockWeight("block3", 1.0),
					Sections: []config.SectionConfig{
						{ID: "score_direction", Name: "Direction", Weight: getSecWeight("ScoreDirection", 2.0)},
						{ID: "score_paneling", Name: "Paneling", Weight: getSecWeight("ScorePaneling", 2.0)},
						{ID: "score_pacing", Name: "Pacing", Weight: getSecWeight("ScorePacing", 2.0)},
						{ID: "score_lettering", Name: "Lettering", Weight: getSecWeight("ScoreLettering", 1.0)},
					},
				},
			},
		},
	}

	score, err := CalculateComicScoreFromEngine(c, engineCfg)
	if err != nil {
		return 0.0
	}
	return score
}
