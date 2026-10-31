package calculator

// Clamp ensures scores are strictly within the valid 0.0 to 10.0 range.
func Clamp(val float64) float64 {
	if val < 0.0 {
		return 0.0
	}
	if val > 10.0 {
		return 10.0
	}
	return val
}
