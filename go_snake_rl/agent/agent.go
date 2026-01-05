package agent

import (
	"math/rand"
	"snake-rl/neural"
	"snake-rl/utils"
)

type QLearningAgent struct {
	QNetwork      *neural.QNetwork
	TargetNetwork *neural.QNetwork
	Memory        *ReplayMemory
	Gamma         float64
	Epsilon       float64
	LearningRate  float64
}

func NewQLearningAgent() *QLearningAgent {
	return &QLearningAgent{
		QNetwork:      neural.NewQNetwork(),
		TargetNetwork: neural.NewQNetwork(),
		Memory:        NewReplayMemory(10000),
		Gamma:         0.9,
		Epsilon:       1.0,
		LearningRate:  0.001,
	}
}

func (a *QLearningAgent) GetAction(state []float64) int {
	if rand.Float64() < a.Epsilon {
		// Выполняем случайное действие (исследование)
		return rand.Intn(3)
	}

	// Выбираем действие на основе Q-значений (эксплуатация)
	qValues := a.QNetwork.Forward(state)
	action := utils.ArgMax(qValues)
	return action
}

func (a *QLearningAgent) Remember(state []float64, action int, reward float64, nextState []float64, done bool) {
	a.Memory.Add(Experience{
		State:     state,
		Action:    action,
		Reward:    reward,
		NextState: nextState,
		Done:      done,
	})
}

func (a *QLearningAgent) Replay(batchSize int) {
	batch := a.Memory.Sample(batchSize)

	for _, exp := range batch {
		target := a.calculateTargetQ(exp.Reward, exp.NextState, exp.Done)

		currentQ := a.QNetwork.Forward(exp.State)
		targetQ := make([]float64, len(currentQ))
		copy(targetQ, currentQ)
		targetQ[exp.Action] = target

		a.QNetwork.Train(exp.State, targetQ, a.LearningRate)
	}
}

func (a *QLearningAgent) calculateTargetQ(reward float64, nextState []float64, done bool) float64 {
	if done {
		return reward
	}

	nextQ := a.TargetNetwork.Forward(nextState)
	maxNextQ := utils.Max(nextQ)
	return reward + a.Gamma*maxNextQ
}

func (a *QLearningAgent) UpdateTargetNetwork() {
	// Копируем веса из основной сети в целевую
	a.TargetNetwork.CopyWeightsFrom(a.QNetwork)
}

// SaveWeights saves both the main and target network weights
func (a *QLearningAgent) SaveWeights(mainNetFile, targetNetFile string) error {
	if err := a.QNetwork.SaveWeights(mainNetFile); err != nil {
		return err
	}

	if err := a.TargetNetwork.SaveWeights(targetNetFile); err != nil {
		return err
	}

	return nil
}

// LoadWeights loads both the main and target network weights
func (a *QLearningAgent) LoadWeights(mainNetFile, targetNetFile string) error {
	if err := a.QNetwork.LoadWeights(mainNetFile); err != nil {
		return err
	}

	if err := a.TargetNetwork.LoadWeights(targetNetFile); err != nil {
		return err
	}

	return nil
}