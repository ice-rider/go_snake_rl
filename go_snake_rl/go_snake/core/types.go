package core

type Direction int

const (
	Up Direction = iota
	Right
	Down
	Left
)

type Position struct {
	X, Y int
}

func (p Position) Add(other Position) *Position {
	return &Position{X: p.X + other.X, Y: p.Y + other.Y}
}

type FieldObject int

const (
	Empty FieldObject = iota
	Wall
	SnakeBody
	Apple
)

type Field struct {
	Width, Height int
	Grid          [][]FieldObject
}

func NewField(width, height int) *Field {
	grid := make([][]FieldObject, height)
	for i := range grid {
		grid[i] = make([]FieldObject, width)
	}
	return &Field{
		Width:  width,
		Height: height,
		Grid:   grid,
	}
}

func (f *Field) Get(pos Position) FieldObject {
	if pos.X < 0 || pos.X >= f.Width || pos.Y < 0 || pos.Y >= f.Height {
		return Wall // Treat out of bounds as wall
	}
	return f.Grid[pos.Y][pos.X]
}

func (f *Field) Set(pos Position, obj FieldObject) {
	if pos.X >= 0 && pos.X < f.Width && pos.Y >= 0 && pos.Y < f.Height {
		f.Grid[pos.Y][pos.X] = obj
	}
}