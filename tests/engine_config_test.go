package tests

import (
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"media-rating-tui/internal/config"
)

func TestLoadEngines_SeedsAndParsesDefaults(t *testing.T) {
	tmpDir := t.TempDir()
	engineDir := filepath.Join(tmpDir, "Engine")

	engines, err := config.LoadEnginesFromDir(engineDir)
	if err != nil {
		t.Fatalf("expected LoadEnginesFromDir to succeed on empty dir, got error: %v", err)
	}

	if len(engines) != 2 {
		t.Fatalf("expected 2 default engines (Anime, Comics), got %d", len(engines))
	}

	// Verify seeded YAML files exist on disk.
	for _, filename := range []string{"Anime.yaml", "Comics.yaml"} {
		fullPath := filepath.Join(engineDir, filename)
		if _, statErr := os.Stat(fullPath); statErr != nil {
			t.Fatalf("expected seeded file %q to exist: %v", fullPath, statErr)
		}
	}

	byName := make(map[string]config.EngineConfig, len(engines))
	for _, eng := range engines {
		byName[eng.Name] = eng
	}

	anime, ok := byName["Anime"]
	if !ok {
		t.Fatalf("expected Anime engine to be loaded")
	}
	if anime.Score != string(config.ScoreTypeDefault) {
		t.Errorf("expected Anime score scale %q, got %q", config.ScoreTypeDefault, anime.Score)
	}
	if len(anime.Metadata.Required) == 0 {
		t.Errorf("expected Anime required metadata to be non-empty")
	}
	if len(anime.Questionnaire.Blocks) != 3 {
		t.Errorf("expected Anime questionnaire to have 3 blocks, got %d", len(anime.Questionnaire.Blocks))
	}

	comics, ok := byName["Comics"]
	if !ok {
		t.Fatalf("expected Comics engine to be loaded")
	}
	if comics.Score != string(config.ScoreTypeStars) {
		t.Errorf("expected Comics score scale %q, got %q", config.ScoreTypeStars, comics.Score)
	}
	if len(comics.Questionnaire.Blocks) != 3 {
		t.Errorf("expected Comics questionnaire to have 3 blocks, got %d", len(comics.Questionnaire.Blocks))
	}
}

func TestLoadEngines_CustomYAMLAndValidationErrors(t *testing.T) {
	t.Run("valid custom engine with Decimal scale", func(t *testing.T) {
		dir := t.TempDir()
		customYAML := strings.Join([]string{
			"name: BoardGames",
			"score: Decimal",
			"metadata:",
			"  required:",
			"    - Title",
			"  optional:",
			"    - Designer",
			"    - Players",
			"    - Year",
			"questionnaire:",
			"  blocks:",
			"    - id: gameplay",
			"      name: Gameplay Mechanics",
			"      weight: 2.0",
			"      sections:",
			"        - id: score_rules",
			"          name: Rules & Depth",
			"          weight: 1.5",
			"          questions:",
			"            - Are the rules intuitive and well balanced?",
			"        - id: score_replay",
			"          name: Replayability",
			"          weight: 1.0",
			"          questions:",
			"            - Does setup and variable strategy keep sessions fresh?",
			"    - id: components",
			"      name: Components & Table Presence",
			"      weight: 1.0",
			"      sections:",
			"        - id: score_art_pieces",
			"          name: Art & Components",
			"          weight: 1.0",
			"          questions:",
			"            - Are tokens, cards, and board illustrations durable and clear?",
		}, "\n")
		if err := os.WriteFile(filepath.Join(dir, "BoardGames.yaml"), []byte(customYAML), 0644); err != nil {
			t.Fatalf("failed to write custom YAML: %v", err)
		}

		engines, err := config.LoadEnginesFromDir(dir)
		if err != nil {
			t.Fatalf("unexpected error loading custom engine: %v", err)
		}
		if len(engines) != 1 {
			t.Fatalf("expected 1 engine, got %d", len(engines))
		}
		if engines[0].Name != "BoardGames" {
			t.Errorf("expected engine name BoardGames, got %q", engines[0].Name)
		}
		if engines[0].Score != "Decimal" {
			t.Errorf("expected score scale Decimal, got %q", engines[0].Score)
		}
	})

	t.Run("invalid configurations return clear errors", func(t *testing.T) {
		tests := []struct {
			name        string
			yamlLines   []string
			wantErrPart string
		}{
			{
				name: "missing required metadata",
				yamlLines: []string{
					"name: InvalidMeta",
					"score: Default",
					"metadata:",
					"  required: []",
					"  optional:",
					"    - Author",
					"questionnaire:",
					"  blocks:",
					"    - id: b1",
					"      name: Block 1",
					"      weight: 1.0",
					"      sections:",
					"        - id: s1",
					"          name: Section 1",
					"          weight: 1.0",
					"          questions:",
					"            - Question 1?",
				},
				wantErrPart: "metadata.required must contain at least one field",
			},
			{
				name: "unsupported score scale",
				yamlLines: []string{
					"name: InvalidScore",
					"score: Percentage1000",
					"metadata:",
					"  required:",
					"    - Title",
					"questionnaire:",
					"  blocks:",
					"    - id: b1",
					"      name: Block 1",
					"      weight: 1.0",
					"      sections:",
					"        - id: s1",
					"          name: Section 1",
					"          weight: 1.0",
				},
				wantErrPart: "unsupported score type",
			},
			{
				name: "non-positive section weight",
				yamlLines: []string{
					"name: InvalidWeight",
					"score: Default",
					"metadata:",
					"  required:",
					"    - Title",
					"questionnaire:",
					"  blocks:",
					"    - id: b1",
					"      name: Block 1",
					"      weight: 1.0",
					"      sections:",
					"        - id: s1",
					"          name: Section 1",
					"          weight: 0",
				},
				wantErrPart: "weight must be greater than 0",
			},
			{
				name: "duplicate section IDs",
				yamlLines: []string{
					"name: DuplicateSections",
					"score: Default",
					"metadata:",
					"  required:",
					"    - Title",
					"questionnaire:",
					"  blocks:",
					"    - id: b1",
					"      name: Block 1",
					"      weight: 1.0",
					"      sections:",
					"        - id: score_dup",
					"          name: Section A",
					"          weight: 1.0",
					"    - id: b2",
					"      name: Block 2",
					"      weight: 1.0",
					"      sections:",
					"        - id: score_dup",
					"          name: Section B",
					"          weight: 1.0",
				},
				wantErrPart: "duplicate section id",
			},
		}

		for _, tc := range tests {
			t.Run(tc.name, func(t *testing.T) {
				dir := t.TempDir()
				filePath := filepath.Join(dir, "test.yaml")
				yamlContent := strings.Join(tc.yamlLines, "\n")
				if err := os.WriteFile(filePath, []byte(yamlContent), 0644); err != nil {
					t.Fatalf("failed to write test YAML: %v", err)
				}

				_, err := config.LoadEnginesFromDir(dir)
				if err == nil {
					t.Fatalf("expected validation error containing %q, got nil", tc.wantErrPart)
				}
				if !strings.Contains(strings.ToLower(err.Error()), strings.ToLower(tc.wantErrPart)) {
					t.Errorf("expected error %q to contain %q", err.Error(), tc.wantErrPart)
				}
			})
		}
	})
}

func TestValidateScoreType(t *testing.T) {
	for _, valid := range []string{"Default", "Decimal", "Stars"} {
		if _, err := config.ValidateScoreType(valid); err != nil {
			t.Errorf("expected %q to be valid, got error: %v", valid, err)
		}
	}

	if _, err := config.ValidateScoreType("InvalidScale"); err == nil {
		t.Errorf("expected error for invalid score type")
	}
	_ = math.Pi
}
