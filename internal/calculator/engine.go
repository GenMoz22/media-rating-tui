package calculator

import (
	"errors"
	"fmt"
	"math"
	"strings"

	"media-rating-tui/internal/config"
)

// SectionScoreResult holds the calculated score for a single questionnaire section.
type SectionScoreResult struct {
	SectionID       string
	SectionName     string
	Weight          float64
	RawScore        float64
	NormalizedScore float64 // 0-100 scale
	ScaledScore     float64 // Engine score scale (e.g., 0-100, 0-10, 0-5)
}

// BlockScoreResult holds the aggregated score for a questionnaire block.
type BlockScoreResult struct {
	BlockID         string
	BlockName       string
	Weight          float64
	NormalizedScore float64 // Weighted average of sections on a 0-100 scale
	WeightedScore   float64 // Block normalized score multiplied by block weight
	ScaledScore     float64 // Block normalized score converted to the engine's score scale
	Sections        []SectionScoreResult
}

// EvaluationResult holds the complete breakdown and final score for an engine evaluation.
type EvaluationResult struct {
	EngineName          string
	ScoreType           config.ScoreType
	Blocks              []BlockScoreResult
	FinalNormalized100  float64 // Final weighted score on a 0-100 scale
	FinalScore10        float64 // Final weighted score on a 0-10 scale
	FinalScaledScore    float64 // Final weighted score expressed in the engine's configured scale
}

// ScoreBounds returns the minimum and maximum allowed raw score values for a given score scale.
func ScoreBounds(scoreType string) (minVal, maxVal float64, err error) {
	st, err := config.ValidateScoreType(scoreType)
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

// ValidateScore checks that scoreType is valid and that val falls within its allowed range.
func ValidateScore(val float64, scoreType string) error {
	if math.IsNaN(val) || math.IsInf(val, 0) {
		return fmt.Errorf("score value must be a finite number (got %v)", val)
	}

	minVal, maxVal, err := ScoreBounds(scoreType)
	if err != nil {
		return err
	}

	if val < minVal || val > maxVal {
		return fmt.Errorf("score %.2f is out of range [%.2f, %.2f] for scale %q", val, minVal, maxVal, scoreType)
	}

	return nil
}

// Clamp ensures scores are strictly within the valid 0.0 to 10.0 final scale range.
func Clamp(val float64) float64 {
	if math.IsNaN(val) || val < 0.0 {
		return 0.0
	}
	if val > 10.0 {
		return 10.0
	}
	return val
}

// ClampRawScore ensures raw input scores are strictly within the valid bounds based on the score type configuration.
func ClampRawScore(val float64, scoreType string) float64 {
	if math.IsNaN(val) {
		return 0.0
	}

	minVal, maxVal, err := ScoreBounds(scoreType)
	if err != nil {
		minVal, maxVal = 0.0, 100.0
	}

	if val < minVal {
		return minVal
	}
	if val > maxVal {
		return maxVal
	}
	return val
}

// NormalizeScore converts a raw input score based on the score type configuration
// (Default: 0-100, Decimal: 0-10, Stars: 0-5) into a 0-100 scale value.
func NormalizeScore(rawScore float64, scoreType string) float64 {
	clamped := ClampRawScore(rawScore, scoreType)

	st, err := config.ValidateScoreType(scoreType)
	if err != nil {
		st = config.ScoreTypeDefault
	}

	var normalized float64
	switch st {
		case config.ScoreTypeDecimal:
			normalized = clamped * 10.0
		case config.ScoreTypeStars:
			normalized = clamped * 20.0
		default:
			normalized = clamped
	}

	if normalized < 0.0 {
		return 0.0
	}
	if normalized > 100.0 {
		return 100.0
	}
	return normalized
}

// DenormalizeScore converts a 0-100 normalized score back to the target score scale.
func DenormalizeScore(score100 float64, scoreType string) float64 {
	if math.IsNaN(score100) {
		return 0.0
	}
	clamped100 := math.Max(0.0, math.Min(100.0, score100))

	st, err := config.ValidateScoreType(scoreType)
	if err != nil {
		st = config.ScoreTypeDefault
	}

	switch st {
		case config.ScoreTypeDecimal:
			return clamped100 / 10.0
		case config.ScoreTypeStars:
			return clamped100 / 20.0
		default:
			return clamped100
	}
}

// FormatScore formats a score value according to the configured score scale.
func FormatScore(val float64, scoreType string) string {
	st, err := config.ValidateScoreType(scoreType)
	if err != nil {
		return fmt.Sprintf("%.1f", val)
	}

	switch st {
		case config.ScoreTypeDecimal:
			return fmt.Sprintf("%.1f/10", val)
		case config.ScoreTypeStars:
			return fmt.Sprintf("%.1f/5", val)
		default:
			return fmt.Sprintf("%.1f/100", val)
	}
}

// EvaluateEngine computes section, block, and final weighted scores from an EngineConfig
// and a map of section IDs to raw scores. Missing section IDs default to 0.0.
func EvaluateEngine(cfg config.EngineConfig, rawScores map[string]float64) (*EvaluationResult, error) {
	if err := cfg.Validate(); err != nil {
		return nil, fmt.Errorf("invalid engine configuration: %w", err)
	}

	scoreType, err := config.ValidateScoreType(cfg.Score)
	if err != nil {
		return nil, err
	}

	// Normalize lookup keys for raw scores so IDs match reliably regardless of casing/whitespace.
	normalizedInputs := make(map[string]float64, len(rawScores))
	for k, v := range rawScores {
		key := strings.ToLower(strings.TrimSpace(k))
		if err := ValidateScore(v, cfg.Score); err != nil {
			return nil, fmt.Errorf("invalid score for section %q: %w", k, err)
		}
		normalizedInputs[key] = v
	}

	var (
		blockResults      = make([]BlockScoreResult, 0, len(cfg.Questionnaire.Blocks))
		totalWeightedBloc = 0.0
		totalBlockWeights = 0.0
		validationErrs    []error
	)

	for _, block := range cfg.Questionnaire.Blocks {
		if block.Weight <= 0 {
			validationErrs = append(validationErrs, fmt.Errorf("block %q has non-positive weight %.2f", block.ID, block.Weight))
			continue
		}

		var (
			sectionResults       = make([]SectionScoreResult, 0, len(block.Sections))
			weightedSectionSum   = 0.0
			sectionWeightTotal   = 0.0
			blockHasInvalidSec   = false
		)

		for _, sec := range block.Sections {
			if sec.Weight <= 0 {
				validationErrs = append(validationErrs, fmt.Errorf("section %q in block %q has non-positive weight %.2f", sec.ID, block.ID, sec.Weight))
				blockHasInvalidSec = true
				continue
			}

			secKey := strings.ToLower(strings.TrimSpace(sec.ID))
			rawVal := normalizedInputs[secKey]
			norm100 := NormalizeScore(rawVal, cfg.Score)
			scaled := DenormalizeScore(norm100, cfg.Score)

			sectionResults = append(sectionResults, SectionScoreResult{
				SectionID:       sec.ID,
				SectionName:     sec.Name,
				Weight:          sec.Weight,
				RawScore:        rawVal,
				NormalizedScore: norm100,
				ScaledScore:     scaled,
			})

			weightedSectionSum += norm100 * sec.Weight
			sectionWeightTotal += sec.Weight
		}

		if blockHasInvalidSec {
			continue
		}

		if sectionWeightTotal <= 0 {
			validationErrs = append(validationErrs, fmt.Errorf("block %q has zero total section weight", block.ID))
			continue
		}

		// Block normalized score (0-100) is the weighted mean of its sections.
		blockNorm100 := weightedSectionSum / sectionWeightTotal
		// Block weighted contribution applies the block's configured weight.
		blockWeighted := blockNorm100 * block.Weight
		blockScaled := DenormalizeScore(blockNorm100, cfg.Score)

		blockResults = append(blockResults, BlockScoreResult{
			BlockID:         block.ID,
			BlockName:       block.Name,
			Weight:          block.Weight,
			NormalizedScore: blockNorm100,
			WeightedScore:   blockWeighted,
			ScaledScore:     blockScaled,
			Sections:        sectionResults,
		})

		totalWeightedBloc += blockWeighted
		totalBlockWeights += block.Weight
	}

	if len(validationErrs) > 0 {
		return nil, errors.Join(validationErrs...)
	}

	if totalBlockWeights <= 0 || len(blockResults) == 0 {
		return nil, errors.New("cannot compute final score: total block weight must be greater than zero")
	}

	// Final score on a 0-100 scale is the weighted mean across all blocks.
	finalNorm100 := totalWeightedBloc / totalBlockWeights
	if finalNorm100 < 0.0 {
		finalNorm100 = 0.0
	}
	if finalNorm100 > 100.0 {
		finalNorm100 = 100.0
	}

	finalScore10 := Clamp(finalNorm100 / 10.0)
	finalScaled := DenormalizeScore(finalNorm100, cfg.Score)

	return &EvaluationResult{
		EngineName:         cfg.Name,
		ScoreType:          scoreType,
		Blocks:             blockResults,
		FinalNormalized100: finalNorm100,
		FinalScore10:       finalScore10,
		FinalScaledScore:   finalScaled,
	}, nil
}
