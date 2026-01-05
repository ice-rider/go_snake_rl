package utils

import (
	"math"
	"math/rand"
	"time"
)

func init() {
	rand.Seed(time.Now().UnixNano())
}

func Max(values []float64) float64 {
	if len(values) == 0 {
		return 0
	}

	maxVal := -math.MaxFloat64
	for _, v := range values {
		if v > maxVal {
			maxVal = v
		}
	}
	return maxVal
}

func ArgMax(values []float64) int {
	maxIdx := 0
	for i := 1; i < len(values); i++ {
		if values[i] > values[maxIdx] {
			maxIdx = i
		}
	}
	return maxIdx
}

func Clamp(x, min, max float64) float64 {
	if x < min { return min }
	if x > max { return max }
	return x
}