package neural

import (
	"math/rand"
	"time"
)

type Vector []float64

type Matrix []Vector

func NewMatrix(rows, cols int) Matrix {
	rand.Seed(time.Now().UnixNano())
	matrix := make(Matrix, rows)
	for i := range matrix {
		matrix[i] = make(Vector, cols)
		for j := range matrix[i] {
			matrix[i][j] = rand.Float64()*0.2 - 0.1
		}
	}
	return matrix
}

func MatMul(A, B Matrix) Matrix {
	m := len(A)
	n := len(A[0])
	p := len(B[0])

	C := make(Matrix, m)
	for i := range C {
		C[i] = make(Vector, p)
		for k := 0; k < n; k++ {
			for j := 0; j < p; j++ {
				C[i][j] += A[i][k] * B[k][j]
			}
		}
	}
	return C
}

func AddBias(matrix Matrix, bias Vector) Matrix {
	result := make(Matrix, len(matrix))
	for i := range matrix {
		result[i] = make(Vector, len(matrix[i]))
		for j := range matrix[i] {
			result[i][j] = matrix[i][j] + bias[j]
		}
	}
	return result
}

func VecAdd(a, b Vector) Vector {
	if len(a) != len(b) {
		panic("Vector dimensions must match for addition")
	}

	result := make(Vector, len(a))
	for i := range a {
		result[i] = a[i] + b[i]
	}
	return result
}

func Dot(a, b Vector) float64 {
	if len(a) != len(b) {
		panic("Vector dimensions must match for dot product")
	}

	result := 0.0
	for i := range a {
		result += a[i] * b[i]
	}
	return result
}

func MSE(pred, target Vector) float64 {
	if len(pred) != len(target) {
		panic("Prediction and target vector dimensions must match")
	}

	sum := 0.0
	for i := range pred {
		diff := pred[i] - target[i]
		sum += diff * diff
	}
	return sum / float64(len(pred))
}