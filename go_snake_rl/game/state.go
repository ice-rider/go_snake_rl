package game

import (
	"github.com/ice-rider/go_snake/core"
)


func (g *SnakeGame) GetState() []float64 {
	state  := make([]bool, 11)
	stateF := make([]float64, 11)
	snake := g.game.Snake

	// danger
	state[0] = g.HasDangerByAction(0)
	state[1] = g.HasDangerByAction(1)
	state[2] = g.HasDangerByAction(2)

	// direction == const_direction
	state[3] = snake.Direction == core.Left
	state[4] = snake.Direction == core.Right
	state[5] = snake.Direction == core.Up
	state[6] = snake.Direction == core.Down

	// food location
	state[7] = g.game.ApplePos.X < g.game.Snake.Head.Pos.X // food on left side
	state[8] = g.game.ApplePos.X > g.game.Snake.Head.Pos.X // right side
	state[9] = g.game.ApplePos.Y < g.game.Snake.Head.Pos.Y // up
	state[10] = g.game.ApplePos.Y > g.game.Snake.Head.Pos.Y // down

	// bool 2 float
	for i, elem := range state {
		if elem {
			stateF[i] = 1.0
		} else {
			stateF[i] = 0.0
		}
	}

	return stateF
}

func (g *SnakeGame) HasDanger(snake *core.Snake, mock_action int) bool {
	direction := CorrectDirectionMatrix(snake.Direction, mock_action)
	mock_pos := snake.Head.Pos.Add(core.MoveMatrix[direction])

	// Проверяем, является ли позиция стеной или частью змейки
	if mock_pos.X < 0 || mock_pos.X >= g.game.Field.Width || mock_pos.Y < 0 || mock_pos.Y >= g.game.Field.Height {
		return true // Столкновение со стеной
	}

	// Проверяем, является ли позиция частью змейки
	fieldObject := g.game.Field.Get(*mock_pos)
	return fieldObject == core.Wall || fieldObject == core.SnakeBody
}

func (g *SnakeGame) HasDangerByAction(mock_action int) bool {
	snake := g.game.Snake
	direction := CorrectDirectionMatrix(snake.Direction, mock_action)
	mock_pos := snake.Head.Pos.Add(core.MoveMatrix[direction])

	// Проверяем, является ли позиция стеной или частью змейки
	if mock_pos.X < 0 || mock_pos.X >= g.game.Field.Width || mock_pos.Y < 0 || mock_pos.Y >= g.game.Field.Height {
		return true // Столкновение со стеной
	}

	// Проверяем, является ли позиция частью змейки
	fieldObject := g.game.Field.Get(*mock_pos)
	return fieldObject == core.Wall || fieldObject == core.SnakeBody
}