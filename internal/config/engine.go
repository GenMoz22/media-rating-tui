package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"gopkg.in/yaml.v3"
)

const engineDirName = "Engine"

// ValidateScoreType verifies that the given score scale name is supported.
func ValidateScoreType(score string) (ScoreType, error) {
	switch ScoreType(strings.TrimSpace(score)) {
		case ScoreTypeDefault:
			return ScoreTypeDefault, nil
		case ScoreTypeDecimal:
			return ScoreTypeDecimal, nil
		case ScoreTypeStars:
			return ScoreTypeStars, nil
		default:
			return "", fmt.Errorf("unsupported score type %q: allowed values are %q, %q, %q",
					      score, ScoreTypeDefault, ScoreTypeDecimal, ScoreTypeStars)
	}
}

// MetadataConfig defines required and optional metadata fields for a media engine.
type MetadataConfig struct {
	Required []string `yaml:"required"`
	Optional []string `yaml:"optional"`
}

// SectionConfig represents a single scored section inside a questionnaire block.
type SectionConfig struct {
	ID        string   `yaml:"id"`
	Name      string   `yaml:"name"`
	Weight    float64  `yaml:"weight"`
	Questions []string `yaml:"questions"`
}

// BlockConfig represents a logical group of sections with an overall weight.
type BlockConfig struct {
	ID       string          `yaml:"id"`
	Name     string          `yaml:"name"`
	Weight   float64         `yaml:"weight"`
	Sections []SectionConfig `yaml:"sections"`
}

// QuestionnaireConfig holds the structured evaluation blocks for an engine.
type QuestionnaireConfig struct {
	Blocks []BlockConfig `yaml:"blocks"`
}

// EngineConfig defines a complete YAML-configurable rating engine for a media type.
type EngineConfig struct {
	Name          string              `yaml:"name"`
	Score         string              `yaml:"score"`
	Metadata      MetadataConfig      `yaml:"metadata"`
	Questionnaire QuestionnaireConfig `yaml:"questionnaire"`
	FilePath      string              `yaml:"-"`
}

// Validate checks all invariants and constraints on the EngineConfig.
func (e *EngineConfig) Validate() error {
	if e == nil {
		return errors.New("engine configuration cannot be nil")
	}

	var errs []error

	if strings.TrimSpace(e.Name) == "" {
		errs = append(errs, errors.New("engine name is required"))
	}

	if _, err := ValidateScoreType(e.Score); err != nil {
		errs = append(errs, err)
	}

	// Validate metadata fields: required must be non-empty, no empty items, no duplicates across/within lists.
	if len(e.Metadata.Required) == 0 {
		errs = append(errs, errors.New("metadata.required must contain at least one field"))
	}

	seenMeta := make(map[string]struct{})
	for i, field := range e.Metadata.Required {
		trimmed := strings.TrimSpace(field)
		if trimmed == "" {
			errs = append(errs, fmt.Errorf("metadata.required[%d] cannot be empty", i))
			continue
		}
		key := strings.ToLower(trimmed)
		if _, exists := seenMeta[key]; exists {
			errs = append(errs, fmt.Errorf("duplicate metadata field %q in metadata.required", field))
			continue
		}
		seenMeta[key] = struct{}{}
	}

	for i, field := range e.Metadata.Optional {
		trimmed := strings.TrimSpace(field)
		if trimmed == "" {
			errs = append(errs, fmt.Errorf("metadata.optional[%d] cannot be empty", i))
			continue
		}
		key := strings.ToLower(trimmed)
		if _, exists := seenMeta[key]; exists {
			errs = append(errs, fmt.Errorf("duplicate metadata field %q across metadata configuration", field))
			continue
		}
		seenMeta[key] = struct{}{}
	}

	// Validate questionnaire blocks and sections.
	if len(e.Questionnaire.Blocks) == 0 {
		errs = append(errs, errors.New("questionnaire.blocks must contain at least one block"))
	}

	seenBlockIDs := make(map[string]struct{})
	seenSectionIDs := make(map[string]struct{})
	var totalBlockWeight float64

	for bIdx, block := range e.Questionnaire.Blocks {
		blockID := strings.TrimSpace(block.ID)
		if blockID == "" {
			errs = append(errs, fmt.Errorf("questionnaire.blocks[%d].id is required", bIdx))
		} else {
			key := strings.ToLower(blockID)
			if _, exists := seenBlockIDs[key]; exists {
				errs = append(errs, fmt.Errorf("duplicate block id %q in engine %q", block.ID, e.Name))
			} else {
				seenBlockIDs[key] = struct{}{}
			}
		}

		if strings.TrimSpace(block.Name) == "" {
			errs = append(errs, fmt.Errorf("questionnaire.blocks[%d].name is required", bIdx))
		}

		if block.Weight <= 0 {
			errs = append(errs, fmt.Errorf("block %q weight must be greater than 0 (got %v)", block.ID, block.Weight))
		} else {
			totalBlockWeight += block.Weight
		}

		if len(block.Sections) == 0 {
			errs = append(errs, fmt.Errorf("block %q must contain at least one section", block.ID))
		}

		var totalSectionWeight float64
		for sIdx, sec := range block.Sections {
			secID := strings.TrimSpace(sec.ID)
			if secID == "" {
				errs = append(errs, fmt.Errorf("block %q sections[%d].id is required", block.ID, sIdx))
			} else {
				key := strings.ToLower(secID)
				if _, exists := seenSectionIDs[key]; exists {
					errs = append(errs, fmt.Errorf("duplicate section id %q in engine %q", sec.ID, e.Name))
				} else {
					seenSectionIDs[key] = struct{}{}
				}
			}

			if strings.TrimSpace(sec.Name) == "" {
				errs = append(errs, fmt.Errorf("block %q section %q name is required", block.ID, sec.ID))
			}

			if sec.Weight <= 0 {
				errs = append(errs, fmt.Errorf("section %q weight must be greater than 0 (got %v)", sec.ID, sec.Weight))
			} else {
				totalSectionWeight += sec.Weight
			}

			for qIdx, q := range sec.Questions {
				if strings.TrimSpace(q) == "" {
					errs = append(errs, fmt.Errorf("section %q question[%d] cannot be empty", sec.ID, qIdx))
				}
			}
		}

		if len(block.Sections) > 0 && totalSectionWeight <= 0 {
			errs = append(errs, fmt.Errorf("block %q total section weight must be greater than 0", block.ID))
		}
	}

	if len(e.Questionnaire.Blocks) > 0 && totalBlockWeight <= 0 {
		errs = append(errs, errors.New("total questionnaire block weight must be greater than 0"))
	}

	return errors.Join(errs...)
}

// ResolveEngineDir returns the path to the Engine subdirectory under the application directory.
func ResolveEngineDir() string {
	return filepath.Join(resolveAppDir(), engineDirName)
}

// DefaultEngineConfigs returns the built-in default engines seeded when Engine/ is empty.
func DefaultEngineConfigs() map[string]EngineConfig {
	return map[string]EngineConfig{
		"Anime.yaml": {
			Name:  "Anime",
			Score: string(ScoreTypeDefault),
			Metadata: MetadataConfig{
				Required: []string{"Title"},
				Optional: []string{"Studio", "Director", "Episodes", "Year"},
			},
			Questionnaire: QuestionnaireConfig{
				Blocks: []BlockConfig{
					{
						ID:     "narrative",
						Name:   "Narrative & Characters",
						Weight: 2.0,
						Sections: []SectionConfig{
							{
								ID:     "score_plot",
								Name:   "Plot",
								Weight: 1.0,
								Questions: []string{
									"Is the overarching plot cohesive and engaging from start to finish?",
									"Are twists, pacing, and resolutions earned within the story's rules?",
								},
							},
							{
								ID:     "score_worldbuilding",
								Name:   "Worldbuilding",
								Weight: 1.0,
								Questions: []string{
									"How well-defined and consistent are the setting, lore, and internal rules?",
									"Does the world enhance atmosphere and narrative stakes?",
								},
							},
							{
								ID:     "score_character",
								Name:   "Characters",
								Weight: 1.0,
								Questions: []string{
									"Do protagonists and supporting characters have clear motivations and arcs?",
									"Are character interactions and dynamics compelling?",
								},
							},
						},
					},
					{
						ID:     "visuals",
						Name:   "Visual Craft",
						Weight: 1.0,
						Sections: []SectionConfig{
							{
								ID:     "score_char_design",
								Name:   "Character Design",
								Weight: 2.0,
								Questions: []string{
									"Are character silhouettes, expressions, and designs distinct and readable?",
								},
							},
							{
								ID:     "score_animations",
								Name:   "Animations",
								Weight: 2.0,
								Questions: []string{
									"Is key animation, movement fluidity, and sakuga consistent and impactful?",
								},
							},
							{
								ID:     "score_direction",
								Name:   "Direction",
								Weight: 2.0,
								Questions: []string{
									"How effectively do framing, storyboarding, and scene composition guide attention?",
								},
							},
							{
								ID:     "score_backdrops",
								Name:   "Backdrops",
								Weight: 1.0,
								Questions: []string{
									"Do backgrounds, lighting, and color palettes support mood and spatial clarity?",
								},
							},
						},
					},
					{
						ID:     "audio",
						Name:   "Audio & Direction",
						Weight: 1.0,
						Sections: []SectionConfig{
							{
								ID:     "score_op",
								Name:   "Opening",
								Weight: 2.0,
								Questions: []string{
									"How strong are the opening sequence's music, visuals, and thematic tone?",
								},
							},
							{
								ID:     "score_ost",
								Name:   "Soundtrack",
								Weight: 3.0,
								Questions: []string{
									"Does the background score elevate emotional beats and tension across episodes?",
								},
							},
							{
								ID:     "score_ed",
								Name:   "Ending",
								Weight: 2.0,
								Questions: []string{
									"Does the ending sequence provide an effective tonal wind-down or reflection?",
								},
							},
							{
								ID:     "score_sync",
								Name:   "Audio Sync & Voice",
								Weight: 1.0,
								Questions: []string{
									"Are voice acting, sound effects, and audio-visual timing well synchronized?",
								},
							},
						},
					},
				},
			},
		},
		"Comics.yaml": {
			Name:  "Comics",
			Score: string(ScoreTypeStars),
			Metadata: MetadataConfig{
				Required: []string{"Title"},
				Optional: []string{"Author", "Artist", "Publisher", "Year"},
			},
			Questionnaire: QuestionnaireConfig{
				Blocks: []BlockConfig{
					{
						ID:     "writing",
						Name:   "Writing & Story",
						Weight: 1.5,
						Sections: []SectionConfig{
							{
								ID:     "score_plot",
								Name:   "Plot",
								Weight: 1.0,
								Questions: []string{
									"Does the narrative arc hold attention with clear structure and payoff?",
								},
							},
							{
								ID:     "score_worldbuilding",
								Name:   "Worldbuilding",
								Weight: 1.0,
								Questions: []string{
									"Are the setting, factions, and rules consistent and richly realized?",
								},
							},
							{
								ID:     "score_character",
								Name:   "Characters",
								Weight: 1.0,
								Questions: []string{
									"Do characters feel distinct in voice, choices, and development?",
								},
							},
						},
					},
					{
						ID:     "art",
						Name:   "Artwork & Color",
						Weight: 1.0,
						Sections: []SectionConfig{
							{
								ID:     "score_drawing",
								Name:   "Drawing",
								Weight: 1.5,
								Questions: []string{
									"Are anatomy, proportions, detail, and linework consistent and expressive?",
								},
							},
							{
								ID:     "score_inking_color",
								Name:   "Inking & Color",
								Weight: 1.0,
								Questions: []string{
									"Do inks, shading, and color choices enhance depth and atmosphere?",
								},
							},
						},
					},
					{
						ID:     "craft",
						Name:   "Sequential Craft",
						Weight: 1.0,
						Sections: []SectionConfig{
							{
								ID:     "score_direction",
								Name:   "Direction",
								Weight: 2.0,
								Questions: []string{
									"How effectively does page composition stage dramatic moments and visual storytelling?",
								},
							},
							{
								ID:     "score_paneling",
								Name:   "Paneling",
								Weight: 2.0,
								Questions: []string{
									"Is panel layout and eye flow intuitive without clutter or confusion?",
								},
							},
							{
								ID:     "score_pacing",
								Name:   "Pacing",
								Weight: 2.0,
								Questions: []string{
									"Does page-turn rhythm balance action, dialogue, and quiet beats?",
								},
							},
							{
								ID:     "score_lettering",
								Name:   "Lettering",
								Weight: 1.0,
								Questions: []string{
									"Are dialogue balloons, captions, and sound effects legible and well placed?",
								},
							},
						},
					},
				},
			},
		},
	}
}

// seedDefaultEngines writes default engine YAML files when the target directory has no YAML files.
func seedDefaultEngines(dir string) error {
	defaults := DefaultEngineConfigs()
		filenames := make([]string, 0, len(defaults))
		for name := range defaults {
			filenames = append(filenames, name)
		}
		sort.Strings(filenames)

		for _, name := range filenames {
			cfg := defaults[name]
			data, err := yaml.Marshal(&cfg)
			if err != nil {
				return fmt.Errorf("failed to marshal default engine %q: %w", name, err)
			}
			targetPath := filepath.Join(dir, name)
			if err := os.WriteFile(targetPath, data, 0644); err != nil {
				return fmt.Errorf("failed to write default engine file %q: %w", targetPath, err)
			}
		}

		return nil
}

// LoadEngines ensures the Engine directory exists, seeds default configs if empty,
// parses all .yaml/.yml files, validates them, and returns them sorted by engine name.
func LoadEngines() ([]EngineConfig, error) {
	return LoadEnginesFromDir(ResolveEngineDir())
}

// LoadEnginesFromDir loads and validates all .yaml and .yml engine definitions from dir.
func LoadEnginesFromDir(dir string) ([]EngineConfig, error) {
	if strings.TrimSpace(dir) == "" {
		return nil, errors.New("engine directory path cannot be empty")
	}

	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create engine directory %q: %w", dir, err)
	}

	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, fmt.Errorf("failed to read engine directory %q: %w", dir, err)
	}

	var yamlFiles []string
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		ext := strings.ToLower(filepath.Ext(entry.Name()))
		if ext == ".yaml" || ext == ".yml" {
			yamlFiles = append(yamlFiles, filepath.Join(dir, entry.Name()))
		}
	}

	if len(yamlFiles) == 0 {
		if err := seedDefaultEngines(dir); err != nil {
			return nil, err
		}
		entries, err = os.ReadDir(dir)
		if err != nil {
			return nil, fmt.Errorf("failed to re-read engine directory %q: %w", dir, err)
		}
		for _, entry := range entries {
			if entry.IsDir() {
				continue
			}
			ext := strings.ToLower(filepath.Ext(entry.Name()))
			if ext == ".yaml" || ext == ".yml" {
				yamlFiles = append(yamlFiles, filepath.Join(dir, entry.Name()))
			}
		}
	}

	sort.Strings(yamlFiles)

	engines := make([]EngineConfig, 0, len(yamlFiles))
	seenEngineNames := make(map[string]string)
	var loadErrs []error

	for _, filePath := range yamlFiles {
		raw, readErr := os.ReadFile(filePath)
		if readErr != nil {
			loadErrs = append(loadErrs, fmt.Errorf("%s: failed to read file: %w", filepath.Base(filePath), readErr))
			continue
		}

		var eng EngineConfig
		if unmarshalErr := yaml.Unmarshal(raw, &eng); unmarshalErr != nil {
			loadErrs = append(loadErrs, fmt.Errorf("%s: invalid YAML syntax: %w", filepath.Base(filePath), unmarshalErr))
			continue
		}

		if strings.TrimSpace(eng.Name) == "" {
			base := strings.TrimSuffix(filepath.Base(filePath), filepath.Ext(filePath))
			eng.Name = base
		}
		eng.FilePath = filePath

		if valErr := eng.Validate(); valErr != nil {
			loadErrs = append(loadErrs, fmt.Errorf("%s: %w", filepath.Base(filePath), valErr))
			continue
		}

		nameKey := strings.ToLower(strings.TrimSpace(eng.Name))
		if prevFile, dup := seenEngineNames[nameKey]; dup {
			loadErrs = append(loadErrs, fmt.Errorf("%s: duplicate engine name %q (already defined in %s)",
							       filepath.Base(filePath), eng.Name, filepath.Base(prevFile)))
			continue
		}
		seenEngineNames[nameKey] = filePath

		engines = append(engines, eng)
	}

	if len(loadErrs) > 0 {
		return nil, errors.Join(loadErrs...)
	}

	sort.Slice(engines, func(i, j int) bool {
		return strings.ToLower(engines[i].Name) < strings.ToLower(engines[j].Name)
	})

	return engines, nil
}
