package neural

import (
	"encoding/json"
	"os"
)

type QNetwork struct {
	InputLayer  *LinearLayer
	HiddenLayer *LinearLayer
	OutputLayer *LinearLayer
}

func NewQNetwork() *QNetwork {
	return &QNetwork{
		InputLayer:  NewLinearLayer(11, 4),
		HiddenLayer: NewLinearLayer(4, 4),
		OutputLayer: NewLinearLayer(4, 3),
	}
}

func (net *QNetwork) Forward(state Vector) Vector {
	hidden1 := net.InputLayer.Forward(state)
	hidden1 = ReLU(hidden1)

	hidden2 := net.HiddenLayer.Forward(hidden1)
	hidden2 = ReLU(hidden2)

	qValues := net.OutputLayer.Forward(hidden2)

	return qValues
}

func (net *QNetwork) Backward(state Vector, target Vector, learningRate float64) {
	// Forward pass to get intermediate values
	hidden1 := net.InputLayer.Forward(state)
	activated1 := ReLU(hidden1)

	hidden2 := net.HiddenLayer.Forward(activated1)
	activated2 := ReLU(hidden2)

	qValues := net.OutputLayer.Forward(hidden2)

	// Calculate output error
	outputError := make(Vector, len(qValues))
	for i := range qValues {
		outputError[i] = qValues[i] - target[i]
	}

	// Update output layer weights and biases
	for i := range net.OutputLayer.Weights {
		for j := range net.OutputLayer.Weights[i] {
			grad := outputError[i] * activated2[j]
			net.OutputLayer.Weights[i][j] -= learningRate * grad
		}
		net.OutputLayer.Bias[i] -= learningRate * outputError[i]
	}

	// Calculate error for hidden layer 2
	hidden2Error := make(Vector, len(activated2))
	for j := range hidden2Error {
		for i := range outputError {
			hidden2Error[j] += net.OutputLayer.Weights[i][j] * outputError[i]
		}

		if activated2[j] <= 0 {  // Use activated2 instead of hidden2
			hidden2Error[j] = 0
		}
	}

	// Update hidden layer weights and biases
	for i := range net.HiddenLayer.Weights {
		for j := range net.HiddenLayer.Weights[i] {
			grad := hidden2Error[i] * activated1[j]  // Use hidden2Error instead of outputError
			net.HiddenLayer.Weights[i][j] -= learningRate * grad
		}
		net.HiddenLayer.Bias[i] -= learningRate * hidden2Error[i]  // Use hidden2Error instead of outputError
	}

	// Calculate error for hidden layer 1
	hidden1Error := make(Vector, len(activated1))
	for j := range hidden1Error {
		for i := range hidden2Error {  // Use hidden2Error instead of outputError
			hidden1Error[j] += net.HiddenLayer.Weights[i][j] * hidden2Error[i]
		}

		if activated1[j] <= 0 {  // Use activated1 instead of hidden1
			hidden1Error[j] = 0
		}
	}

	// Update input layer weights and biases
	for i := range net.InputLayer.Weights {
		for j := range net.InputLayer.Weights[i] {
			grad := hidden1Error[i] * state[j]  // Use hidden1Error
			net.InputLayer.Weights[i][j] -= learningRate * grad
		}
		net.InputLayer.Bias[i] -= learningRate * hidden1Error[i]  // Use hidden1Error
	}
}

// CopyWeightsFrom копирует веса из другой сети
func (net *QNetwork) CopyWeightsFrom(source *QNetwork) {
	net.InputLayer.CopyWeightsFrom(source.InputLayer)
	net.HiddenLayer.CopyWeightsFrom(source.HiddenLayer)
	net.OutputLayer.CopyWeightsFrom(source.OutputLayer)
}

func (net *QNetwork) Train(state, target Vector, learningRate float64) float64 {
	pred := net.Forward(state)

	loss := MSE(pred, target)
	net.Backward(state, target, learningRate)
	return loss
}

// SaveWeights saves the network weights to a JSON file
func (net *QNetwork) SaveWeights(filename string) error {
	weights := struct {
		InputWeights  Matrix `json:"input_weights"`
		InputBias     Vector `json:"input_bias"`
		HiddenWeights Matrix `json:"hidden_weights"`
		HiddenBias    Vector `json:"hidden_bias"`
		OutputWeights Matrix `json:"output_weights"`
		OutputBias    Vector `json:"output_bias"`
	}{
		InputWeights:  net.InputLayer.Weights,
		InputBias:     net.InputLayer.Bias,
		HiddenWeights: net.HiddenLayer.Weights,
		HiddenBias:    net.HiddenLayer.Bias,
		OutputWeights: net.OutputLayer.Weights,
		OutputBias:    net.OutputLayer.Bias,
	}

	file, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	encoder := json.NewEncoder(file)
	return encoder.Encode(weights)
}

// LoadWeights loads the network weights from a JSON file
func (net *QNetwork) LoadWeights(filename string) error {
	file, err := os.Open(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	var weights struct {
		InputWeights  Matrix `json:"input_weights"`
		InputBias     Vector `json:"input_bias"`
		HiddenWeights Matrix `json:"hidden_weights"`
		HiddenBias    Vector `json:"hidden_bias"`
		OutputWeights Matrix `json:"output_weights"`
		OutputBias    Vector `json:"output_bias"`
	}

	decoder := json.NewDecoder(file)
	err = decoder.Decode(&weights)
	if err != nil {
		return err
	}

	// Copy loaded weights to the network layers
	net.InputLayer.Weights = weights.InputWeights
	net.InputLayer.Bias = weights.InputBias
	net.HiddenLayer.Weights = weights.HiddenWeights
	net.HiddenLayer.Bias = weights.HiddenBias
	net.OutputLayer.Weights = weights.OutputWeights
	net.OutputLayer.Bias = weights.OutputBias

	return nil
}