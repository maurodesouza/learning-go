// Package mathx lives under an `internal` folder, so only code inside
// src/classes/basic/shapes/... can import it. The go tool enforces this.
package mathx

import "math"

// Round2 rounds a number to 2 decimal places
func Round2(value float64) float64 {
	return math.Round(value*100) / 100
}
