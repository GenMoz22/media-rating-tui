package calculator

import (
	"media-rating-tui/internal/config"
	"media-rating-tui/internal/models"
)

// CalculateAnimeScoreFromEngine evaluates an Anime record using a dynamic EngineConfig.
func CalculateAnimeScoreFromEngine(a *models.Anime, engineCfg config.EngineConfig) (float64, error) {
	if a == nil {
		return 0.0, nil
	}

	rawScores := map[string]float64{
		"score_plot":          a.ScorePlot,
		"score_worldbuilding": a.ScoreWorldBuilding,
		"score_character":     a.ScoreCharacter,
		"score_char_design":   a.ScoreCharDesign,
		"score_animations":    a.ScoreAnimations,
		"score_direction":     a.ScoreDirection,
		"score_backdrops":     a.ScoreBackdrops,
		"score_op":            a.ScoreOP,
		"score_ost":           a.ScoreOST,
		"score_ed":            a.ScoreED,
		"score_sync":          a.ScoreSync,
	}

	res, err := EvaluateEngine(engineCfg, rawScores)
	if err != nil {
		return 0.0, err
	}

	return res.FinalScore10, nil
}

// CalculateAnimeScore preserves legacy MediaConfig compatibility by building an Anime EngineConfig
// and delegating to EvaluateEngine.
func CalculateAnimeScore(a *models.Anime, cfg config.MediaConfig) float64 {
	if a == nil {
		return 0.0
	}

	scoreType := cfg.Score
	if scoreType == "" {
		scoreType = string(config.ScoreTypeDefault)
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
		Name:  "Anime",
		Score: scoreType,
		Metadata: config.MetadataConfig{
			Required: []string{"Title"},
		},
		Questionnaire: config.QuestionnaireConfig{
			Blocks: []config.BlockConfig{
				{
					ID:     "block1",
					Name:   "Narrative & Characters",
					Weight: getBlockWeight("block1", 2.0),
					Sections: []config.SectionConfig{
						{ID: "score_plot", Name: "Plot", Weight: getSecWeight("ScorePlot", 1.0)},
						{ID: "score_worldbuilding", Name: "Worldbuilding", Weight: getSecWeight("ScoreWorldBuilding", 1.0)},
						{ID: "score_character", Name: "Characters", Weight: getSecWeight("ScoreCharacter", 1.0)},
					},
				},
				{
					ID:     "block2",
					Name:   "Visual Craft",
					Weight: getBlockWeight("block2", 1.0),
					Sections: []config.SectionConfig{
						{ID: "score_char_design", Name: "Character Design", Weight: getSecWeight("ScoreCharDesign", 2.0)},
						{ID: "score_animations", Name: "Animations", Weight: getSecWeight("ScoreAnimations", 2.0)},
						{ID: "score_direction", Name: "Direction", Weight: getSecWeight("ScoreDirection", 2.0)},
						{ID: "score_backdrops", Name: "Backdrops", Weight: getSecWeight("ScoreBackdrops", 1.0)},
					},
				},
				{
					ID:     "block3",
					Name:   "Audio & Direction",
					Weight: getBlockWeight("block3", 1.0),
					Sections: []config.SectionConfig{
						{ID: "score_op", Name: "Opening", Weight: getSecWeight("ScoreOP", 2.0)},
						{ID: "score_ost", Name: "Soundtrack", Weight: getSecWeight("ScoreOST", 3.0)},
						{ID: "score_ed", Name: "Ending", Weight: getSecWeight("ScoreED", 2.0)},
						{ID: "score_sync", Name: "Audio Sync & Voice", Weight: getSecWeight("ScoreSync", 1.0)},
					},
				},
			},
		},
	}

	score, err := CalculateAnimeScoreFromEngine(a, engineCfg)
	if err != nil {
		return 0.0
	}
	return score
}
