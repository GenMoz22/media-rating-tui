package calculator

import "strings"

// Clamp ensures scores are strictly within the valid 0.0 to 10.0 final normalized range.
func Clamp(val float64) float64 {
	if val < 0.0 {
		return 0.0
	}
	if val > 10.0 {
		return 10.0
	}
	return val
}

// ClampRawScore ensures raw input scores are strictly within the valid bounds based on the score type configuration.
func ClampRawScore(val float64, scoreType string) float64 {
	st := strings.ToLower(scoreType)
	var maxVal float64
	switch st {
		case "decimal":
			maxVal = 10.0
		case "stars":
			maxVal = 5.0
		default:
			maxVal = 100.0
	}

	if val < 0.0 {
		return 0.0
	}
	if val > maxVal {
		return maxVal
	}
	return val
}

// NormalizeScore converts a raw input score based on the score type configuration (Default, Decimal, Stars) into a 0-100 scale value.
func NormalizeScore(rawScore float64, scoreType string) float64 {
	st := strings.ToLower(scoreType)
	switch st {
		case "decimal":
			// Converts from 0-10 scale to 0-100 scale
			val := rawScore * 10.0
			if val < 0 {
				return 0
			}
			if val > 100 {
				return 100
			}
			return val
		case "stars":
			// Converts from 0-5 scale to 0-100 scale
			val := rawScore * 20.0
			if val < 0 {
				return 0
			}
			if val > 100 {
				return 100
			}
			return val
		default:
			if rawScore < 0 {
				return 0
			}
			if rawScore > 100 {
				return 100
			}
			return rawScore
	}
}
