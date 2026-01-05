package neural

type LinearLayer struct {
	Weights Matrix
	Bias    Vector
}

func NewLinearLayer(inputSize, outputSize int) *LinearLayer {
	return &LinearLayer{
		Weights: NewMatrix(outputSize, inputSize),
		Bias:    make(Vector, outputSize),
	}
}

func (l *LinearLayer) Forward(x Vector) Vector {
	weighted := make(Vector, len(l.Weights))
	for i := range weighted {
		for j := range x {
			weighted[i] += l.Weights[i][j] * x[j]
		}
 	}

 	output := make(Vector, len(weighted))
 	for i := range output {
 		output[i] = weighted[i] + l.Bias[i]
 	}

 	return output
}

// CopyWeightsFrom копирует веса из другого слоя
func (l *LinearLayer) CopyWeightsFrom(source *LinearLayer) {
	// Копируем веса
	for i := range l.Weights {
		for j := range l.Weights[i] {
			l.Weights[i][j] = source.Weights[i][j]
		}
	}

	// Копируем смещения
	for i := range l.Bias {
		l.Bias[i] = source.Bias[i]
	}
}

func (l *LinearLayer) Backward(x Vector, gradOutput Vector, learningRate float64) Vector {
	// Вычисляем градиенты для весов и смещений
	for i := range l.Weights {
		for j := range l.Weights[i] {
			// gradOutput[i] - градиент, полученный от следующего слоя
			// x[j] - вход, соответствующий весу
			weightGrad := gradOutput[i] * x[j]
			l.Weights[i][j] -= learningRate * weightGrad
		}
		l.Bias[i] -= learningRate * gradOutput[i]
	}

	// Возвращаем градиент для предыдущего слоя
	prevLayerGrad := make(Vector, len(x))
	for j := range x {
		for i := range gradOutput {
			prevLayerGrad[j] += l.Weights[i][j] * gradOutput[i]
		}
	}

	return prevLayerGrad
}
