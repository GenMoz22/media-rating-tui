package models

import (
	"errors"
	"fmt"
	"strings"

	"media-rating-tui/internal/config"
)

// MetadataField describes a single metadata input field required or optional for an engine.
type MetadataField struct {
	Key      string
	Label    string
	Required bool
}

// SectionDefinition describes a scorable section, its weight, and its guiding questions.
type SectionDefinition struct {
	ID        string
	Name      string
	Weight    float64
	Questions []string
}

// BlockDefinition describes a questionnaire block, its weight, and its ordered sections.
type BlockDefinition struct {
	ID       string
	Name     string
	Weight   float64
	Sections []SectionDefinition
}

// EngineDefinition provides a UI- and persistence-ready view of a configured YAML engine.
type EngineDefinition struct {
	Name            string
	TableName       string
	ScoreType       config.ScoreType
	MinScore        float64
	MaxScore        float64
	RequiredMeta    []MetadataField
	OptionalMeta    []MetadataField
	Blocks          []BlockDefinition
	SectionIDsOrder []string
	FilePath        string
}

// EngineState holds the dynamic collection of loaded engines and the currently active engine.
type EngineState struct {
	Engines     []EngineDefinition
	ActiveIndex int
}

func scoreBoundsForType(scoreType config.ScoreType) (float64, float64, error) {
	st, err := config.ValidateScoreType(string(scoreType))
	if err != nil {
		return 0, 0, err
	}

	switch st {
		case config.ScoreTypeDecimal:
			return 0.0, 10.0, nil
		case config.ScoreTypeStars:
			return 0.0, 5.0, nil
		default:
			return 0.0, 100.0, nil
	}
}

// NewEngineDefinition builds a normalized EngineDefinition from a validated EngineConfig.
func NewEngineDefinition(cfg config.EngineConfig, tableName string) (EngineDefinition, error) {
	if err := cfg.Validate(); err != nil {
		return EngineDefinition{}, fmt.Errorf("invalid engine config %q: %w", cfg.Name, err)
	}

	scoreType, err := config.ValidateScoreType(cfg.Score)
	if err != nil {
		return EngineDefinition{}, err
	}

	minScore, maxScore, err := scoreBoundsForType(scoreType)
	if err != nil {
		return EngineDefinition{}, err
	}

	reqMeta := make([]MetadataField, 0, len(cfg.Metadata.Required))
	for _, raw := range cfg.Metadata.Required {
		label := strings.TrimSpace(raw)
		key := strings.ToLower(label)
		reqMeta = append(reqMeta, MetadataField{
			Key:      key,
			Label:    label,
			Required: true,
		})
	}

	optMeta := make([]MetadataField, 0, len(cfg.Metadata.Optional))
	for _, raw := range cfg.Metadata.Optional {
		label := strings.TrimSpace(raw)
		key := strings.ToLower(label)
		optMeta = append(optMeta, MetadataField{
			Key:      key,
			Label:    label,
			Required: false,
		})
	}

	blocks := make([]BlockDefinition, 0, len(cfg.Questionnaire.Blocks))
	var sectionOrder []string

	for _, b := range cfg.Questionnaire.Blocks {
		secs := make([]SectionDefinition, 0, len(b.Sections))
		for _, s := range b.Sections {
			secID := strings.TrimSpace(s.ID)
			questions := append([]string(nil), s.Questions...)
			secs = append(secs, SectionDefinition{
				ID:        secID,
				Name:      strings.TrimSpace(s.Name),
				      Weight:    s.Weight,
				      Questions: questions,
			})
			sectionOrder = append(sectionOrder, secID)
		}
		blocks = append(blocks, BlockDefinition{
			ID:       strings.TrimSpace(b.ID),
				Name:     strings.TrimSpace(b.Name),
				Weight:   b.Weight,
				Sections: secs,
		})
	}

	return EngineDefinition{
		Name:            strings.TrimSpace(cfg.Name),
		TableName:       strings.TrimSpace(tableName),
		ScoreType:       scoreType,
		MinScore:        minScore,
		MaxScore:        maxScore,
		RequiredMeta:    reqMeta,
		OptionalMeta:    optMeta,
		Blocks:          blocks,
		SectionIDsOrder: sectionOrder,
		FilePath:        cfg.FilePath,
	}, nil
}

// NewEngineState creates an EngineState from a non-empty slice of EngineDefinition values.
func NewEngineState(engines []EngineDefinition) (*EngineState, error) {
	if len(engines) == 0 {
		return nil, errors.New("at least one engine definition is required")
	}
	copied := append([]EngineDefinition(nil), engines...)
	return &EngineState{
		Engines:     copied,
		ActiveIndex: 0,
	}, nil
}

// ActiveEngine returns the currently selected EngineDefinition.
func (s *EngineState) ActiveEngine() (EngineDefinition, bool) {
	if s == nil || len(s.Engines) == 0 {
		return EngineDefinition{}, false
	}
	if s.ActiveIndex < 0 || s.ActiveIndex >= len(s.Engines) {
		s.ActiveIndex = 0
	}
	return s.Engines[s.ActiveIndex], true
}

// NextEngine advances ActiveIndex modulo the number of available engines and returns it.
func (s *EngineState) NextEngine() (EngineDefinition, bool) {
	if s == nil || len(s.Engines) == 0 {
		return EngineDefinition{}, false
	}
	s.ActiveIndex = (s.ActiveIndex + 1) % len(s.Engines)
	return s.Engines[s.ActiveIndex], true
}

// PrevEngine moves ActiveIndex backwards modulo the number of available engines and returns it.
func (s *EngineState) PrevEngine() (EngineDefinition, bool) {
	if s == nil || len(s.Engines) == 0 {
		return EngineDefinition{}, false
	}
	s.ActiveIndex = (s.ActiveIndex - 1 + len(s.Engines)) % len(s.Engines)
	return s.Engines[s.ActiveIndex], true
}

// SetActiveByName selects the engine matching name (case-insensitive).
func (s *EngineState) SetActiveByName(name string) bool {
	if s == nil || len(s.Engines) == 0 {
		return false
	}
	target := strings.ToLower(strings.TrimSpace(name))
	for i, eng := range s.Engines {
		if strings.ToLower(strings.TrimSpace(eng.Name)) == target {
			s.ActiveIndex = i
			return true
		}
	}
	return false
}

// AllMetadata returns required metadata fields followed by optional metadata fields.
func (d EngineDefinition) AllMetadata() []MetadataField {
	out := make([]MetadataField, 0, len(d.RequiredMeta)+len(d.OptionalMeta))
	out = append(out, d.RequiredMeta...)
	out = append(out, d.OptionalMeta...)
	return out
}

// SectionByID finds a SectionDefinition and its parent BlockDefinition by section ID.
func (d EngineDefinition) SectionByID(sectionID string) (BlockDefinition, SectionDefinition, bool) {
	target := strings.ToLower(strings.TrimSpace(sectionID))
	for _, b := range d.Blocks {
		for _, s := range b.Sections {
			if strings.ToLower(strings.TrimSpace(s.ID)) == target {
				return b, s, true
			}
		}
	}
	return BlockDefinition{}, SectionDefinition{}, false
}

// ToEngineConfig reconstructs a config.EngineConfig from the EngineDefinition.
func (d EngineDefinition) ToEngineConfig() config.EngineConfig {
	req := make([]string, 0, len(d.RequiredMeta))
	for _, m := range d.RequiredMeta {
		req = append(req, m.Label)
	}
	opt := make([]string, 0, len(d.OptionalMeta))
	for _, m := range d.OptionalMeta {
		opt = append(opt, m.Label)
	}

	blocks := make([]config.BlockConfig, 0, len(d.Blocks))
	for _, b := range d.Blocks {
		secs := make([]config.SectionConfig, 0, len(b.Sections))
		for _, s := range b.Sections {
			secs = append(secs, config.SectionConfig{
				ID:        s.ID,
				Name:      s.Name,
				Weight:    s.Weight,
				Questions: append([]string(nil), s.Questions...),
			})
		}
		blocks = append(blocks, config.BlockConfig{
			ID:       b.ID,
			Name:     b.Name,
			Weight:   b.Weight,
			Sections: secs,
		})
	}

	return config.EngineConfig{
		Name:  d.Name,
		Score: string(d.ScoreType),
		Metadata: config.MetadataConfig{
			Required: req,
			Optional: opt,
		},
		Questionnaire: config.QuestionnaireConfig{
			Blocks: blocks,
		},
		FilePath: d.FilePath,
	}
}
