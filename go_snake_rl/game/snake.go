package game

import (
	"github.com/ice-rider/go_snake/core"
)

type SnakeGame struct {
	game   *core.Game
	isOver bool
}

func NewSnakeGame() *SnakeGame {
	return &SnakeGame{
		game: createGame(),
		isOver: false,
	}
}

// map direction to direction. map[snakeHead][neuralAction]
func CorrectDirectionMatrix(current core.Direction, action int) core.Direction {
    offset := []int{-1, 0, 1}[action]  // TurnLeft: -1, GoStraight: 0, TurnRight: 1

    newDir := (int(current) + offset + 4) % 4
    return core.Direction(newDir)
}

func (g *SnakeGame) Step(action int) (float64, []float64, bool) {
	done := false
	reward := 0.0
	// snake game want new direction.
	// neural do step regarding current snake direction
	newDirection := CorrectDirectionMatrix(
		g.game.Snake.Direction, action)

	oldScore := g.game.Snake.Size

	func() {
		defer func() {
			if r := recover(); r != nil {
				g.isOver = true
			}
		}()

		if newDirection != g.game.Snake.Direction {
			g.game.RotateSnake(newDirection)
		}
		g.game.Next()
	}()

	newScore := g.game.Snake.Size
	if g.isOver {
		reward = -100.0
	} else if newScore > oldScore {
		reward = 10.0 + 0.1 * float64(g.game.Snake.Size)
	} else {
		reward = 0.1
	}
	done = g.game.Snake.Size + 1 >= g.game.MaxScore
	if done {
		g.isOver = true
	}
	return reward, g.GetState(), done
}

func (g *SnakeGame) IsOver() bool {
	return g.isOver
}

func (g *SnakeGame) GetScore() int {
	return g.game.Snake.Size
}

func (g *SnakeGame) Reset() {
	g.game = createGame()
	g.isOver = false
}

func createGame() *core.Game {
	game := core.NewGame(7, 7)
	game.Start()
	return game
}

// GetGameFieldString возвращает строковое представление игрового поля для визуализации
func (g *SnakeGame) GetGameFieldString() string {
	var out string
	field := g.game.Field
	for x := 0; x < field.Width; x++ {
		for y := 0; y < field.Height; y++ {
			obj := field.Get(core.NewPoint(x,y))
			switch int(obj) {
			case 0: // Empty
				out += " "
			case 1: // Wall
				out += "#"
			case 2: // SnakePart
				out += "@"
			case 3: // Apple
				out += "*"
			default:
				out += "?"
			}
		}
		out += "\n"
	}
	return out
}