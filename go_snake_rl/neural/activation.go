package neural

import "math"

func ReLU(x Vector) Vector {
	result := make(Vector, len(x))
	for i, val := range x {
		if val > 0 {
			result[i] = val
		} else {
			result[i] = 0
		}
	}
	return result
}

func ReLUDeriative(x Vector) Vector {
	result := make(Vector, len(x))
	for i, val := range x {
		if val > 0 {
			result[i] = 1.0
		} else {
			result[i] = 0.0
		}
	}
	return result
}

func Sigmoid(x float64) float64 {
	if x < 0 {
		return 1 / (1 + Exp(-x))
	}
	return Exp(x) / (1 + Exp(x))
}

func SigmoidDerivative(x float64) float64 {
	s := Sigmoid(x)
	return s * (1 - s)
}

// Вспомогательная функция для экспоненты
func Exp(x float64) float64 {
	// Реализация через стандартную библиотеку
	return math.Exp(x)
}