package agent

import (
	"math/rand"
)

type ReplayMemory struct {
	buffer   []Experience
	capacity int
	size     int
}

func NewReplayMemory(capacity int) *ReplayMemory {
	return &ReplayMemory{
		buffer: make([]Experience, capacity),
		capacity: capacity,
		size: 0,
	}
}

func (m *ReplayMemory) Add(exp Experience) {
	if m.size < m.capacity {
		m.buffer[m.size] = exp
		m.size++
	} else {
		// Заменяем случайный элемент
		idx := rand.Intn(m.capacity)
		m.buffer[idx] = exp
	}
}

func (m *ReplayMemory) Sample(batchSize int) []Experience {
	if m.size < batchSize {
		// Если размер меньше batchSize, возвращаем все элементы
		result := make([]Experience, m.size)
		copy(result, m.buffer[:m.size])
		return result
	}

	sample := make([]Experience, batchSize)
	for i := range sample {
		// Выбираем случайные элементы из реально заполненной части буфера
		idx := rand.Intn(m.size)
		sample[i] = m.buffer[idx]
	}
	return sample
}

// Size returns the current size of the replay memory
func (m *ReplayMemory) Size() int {
	return m.size
}
