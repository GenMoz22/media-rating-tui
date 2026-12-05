package tests

import (
	"math"
	"testing"

	"media-rating-tui/internal/calculator"
	"media-rating-tui/internal/config"
)

func TestEvaluateEngine_WeightedBlocksAndSections(t *testing.T) {
	cfg := config.EngineConfig{
		Name:  "CustomMedia",
		Score: string(config.ScoreTypeDefault),
		Metadata: config.MetadataConfig{
			Required: []string{"Title"},
		},
		Questionnaire: config.QuestionnaireConfig{
			Blocks: []config.BlockConfig{
				{
					ID:     "core",
					Name:   "Core Craft",
					Weight: 3.0,
					Sections: []config.SectionConfig{
						{ID: "sec_a", Name: "Section A", Weight: 1.0}, // 80 * 1 = 80
						{ID: "sec_b", Name: "Section B", Weight: 3.0}, // 60 * 3 = 180 -> block avg = 260/4 = 65
					},
				},
				{
					ID:     "polish",
					Name:   "Polish",
					Weight: 1.0,
					Sections: []config.SectionConfig{
						{ID: "sec_c", Name: "Section C", Weight: 1.0}, // 100 * 1 = 100 -> block avg = 100
					},
				},
			},
		},
	}

	// Block 1 weighted contribution: 65 * 3.0 = 195
	// Block 2 weighted contribution: 100 * 1.0 = 100
	// Total block weights: 3.0 + 1.0 = 4.0
	// Final normalized 0-100: (195 + 100) / 4.0 = 73.75
	// Final 0-10 score: 7.375
	res, err := calculator.EvaluateEngine(cfg, map[string]float64{
		"sec_a": 80,
		"sec_b": 60,
		"sec_c": 100,
	})
	if err != nil {
		t.Fatalf("unexpected error from EvaluateEngine: %v", err)
	}

	if math.Abs(res.Blocks[0].NormalizedScore-65.0) > 1e-6 {
		t.Errorf("expected block 0 normalized score 65.0, got %.4f", res.Blocks[0].NormalizedScore)
	}
	if math.Abs(res.Blocks[0].WeightedScore-195.0) > 1e-6 {
		t.Errorf("expected block 0 weighted score 195.0, got %.4f", res.Blocks[0].WeightedScore)
	}
	if math.Abs(res.Blocks[1].NormalizedScore-100.0) > 1e-6 {
		t.Errorf("expected block 1 normalized score 100.0, got %.4f", res.Blocks[1].NormalizedScore)
	}
	if math.Abs(res.FinalNormalized100-73.75) > 1e-6 {
		t.Errorf("expected final normalized 100 score 73.75, got %.4f", res.FinalNormalized100)
	}
	if math.Abs(res.FinalScore10-7.375) > 1e-6 {
		t.Errorf("expected final 0-10 score 7.375, got %.4f", res.FinalScore10)
	}
}

func TestEvaluateEngine_ScoreScalesAndValidation(t *testing.T) {
	makeCfg := func(scale string) config.EngineConfig {
		return config.EngineConfig{
			Name:  "ScaleTest",
			Score: scale,
			Metadata: config.MetadataConfig{
				Required: []string{"Title"},
			},
			Questionnaire: config.QuestionnaireConfig{
				Blocks: []config.BlockConfig{
					{
						ID:     "main",
						Name:   "Main",
						Weight: 1.0,
						Sections: []config.SectionConfig{
							{ID: "s1", Name: "S1", Weight: 1.0},
						},
					},
				},
			},
		}
	}

	// Decimal scale (0-10): 8.5 -> 85.0 normalized -> 8.5 final score on 0-10 scale.
	decRes, err := calculator.EvaluateEngine(makeCfg("Decimal"), map[string]float64{"s1": 8.5})
	if err != nil {
		t.Fatalf("unexpected error for Decimal score: %v", err)
	}
	if math.Abs(decRes.FinalNormalized100-85.0) > 1e-6 {
		t.Errorf("expected normalized 85.0 for Decimal 8.5, got %.4f", decRes.FinalNormalized100)
	}
	if math.Abs(decRes.FinalScore10-8.5) > 1e-6 {
		t.Errorf("expected final score 8.5 for Decimal 8.5, got %.4f", decRes.FinalScore10)
	}

	// Stars scale (0-5): 4.0 -> 80.0 normalized -> 8.0 final score on 0-10 scale.
	starsRes, err := calculator.EvaluateEngine(makeCfg("Stars"), map[string]float64{"s1": 4.0})
	if err != nil {
		t.Fatalf("unexpected error for Stars score: %v", err)
	}
	if math.Abs(starsRes.FinalNormalized100-80.0) > 1e-6 {
		t.Errorf("expected normalized 80.0 for Stars 4.0, got %.4f", starsRes.FinalNormalized100)
	}
	if math.Abs(starsRes.FinalScore10-8.0) > 1e-6 {
		t.Errorf("expected final score 8.0 for Stars 4.0, got %.4f", starsRes.FinalScore10)
	}

	// Out of range score on Stars scale (6.0 > 5.0) should fail validation.
	if _, err := calculator.EvaluateEngine(makeCfg("Stars"), map[string]float64{"s1": 6.0}); err == nil {
		t.Errorf("expected error when score 6.0 exceeds Stars max 5.0")
	}

	// Out of range score on Decimal scale (-1.0 < 0.0) should fail validation.
	if _, err := calculator.EvaluateEngine(makeCfg("Decimal"), map[string]float64{"s1": -1.0}); err == nil {
		t.Errorf("expected error when score -1.0 is below Decimal min 0.0")
	}
}
