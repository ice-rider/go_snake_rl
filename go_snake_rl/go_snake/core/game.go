package core

var MoveMatrix = map[Direction]Position{
	Up:    {X: 0, Y: -1},
	Right: {X: 1, Y: 0},
	Down:  {X: 0, Y: 1},
	Left:  {X: -1, Y: 0},
}

type Game struct {
	Field     *Field
	Snake     *Snake
	ApplePos  Position
	MaxScore  int
	IsRunning bool
}

func NewGame(width, height int) *Game {
	field := NewField(width, height)
	
	// Initialize snake in the middle
	snakeStart := Position{X: width / 2, Y: height / 2}
	snake := NewSnake(snakeStart, Right)
	
	// Initialize apple at a random position (simplified)
	applePos := Position{X: width / 3, Y: height / 3}
	
	return &Game{
		Field:    field,
		Snake:    snake,
		ApplePos: applePos,
		MaxScore: width * height, // Max possible score
	}
}

func (g *Game) Start() {
	g.IsRunning = true
	g.updateField()
}

func (g *Game) RotateSnake(direction Direction) {
	g.Snake.Direction = direction
}

func (g *Game) Next() {
	// Move snake
	headPos := g.Snake.Head.Pos
	moveOffset := MoveMatrix[g.Snake.Direction]
	newPos := headPos.Add(moveOffset)

	// Check for collisions
	if newPos.X < 0 || newPos.X >= g.Field.Width || newPos.Y < 0 || newPos.Y >= g.Field.Height {
		// Snake hit wall - game over
		g.IsRunning = false
		return
	}

	// Check if snake hit itself
	current := g.Snake.Head
	for current != nil {
		if current.Pos.X == newPos.X && current.Pos.Y == newPos.Y {
			// Snake hit itself - game over
			g.IsRunning = false
			return
		}
		current = current.Next
	}

	// Check if snake ate apple
	ateApple := (newPos.X == g.ApplePos.X && newPos.Y == g.ApplePos.Y)
	
	// Move snake
	g.Snake.Move(*newPos)
	
	if ateApple {
		// Increase max size when eating apple
		g.Snake.MaxSize++
		
		// Generate new apple position (simplified)
		g.ApplePos = Position{X: g.Field.Width / 2, Y: g.Field.Height / 2}
	}
	
	g.updateField()
}

func (g *Game) updateField() {
	// Clear field
	for y := 0; y < g.Field.Height; y++ {
		for x := 0; x < g.Field.Width; x++ {
			g.Field.Grid[y][x] = Empty
		}
	}

	// Place walls around the border
	for x := 0; x < g.Field.Width; x++ {
		g.Field.Grid[0][x] = Wall
		g.Field.Grid[g.Field.Height-1][x] = Wall
	}
	for y := 0; y < g.Field.Height; y++ {
		g.Field.Grid[y][0] = Wall
		g.Field.Grid[y][g.Field.Width-1] = Wall
	}

	// Place snake
	current := g.Snake.Head
	for current != nil {
		if current.Pos.X >= 0 && current.Pos.X < g.Field.Width &&
		   current.Pos.Y >= 0 && current.Pos.Y < g.Field.Height {
			g.Field.Grid[current.Pos.Y][current.Pos.X] = SnakeBody
		}
		current = current.Next
	}

	// Place apple
	if g.ApplePos.X >= 0 && g.ApplePos.X < g.Field.Width &&
	   g.ApplePos.Y >= 0 && g.ApplePos.Y < g.Field.Height {
		g.Field.Grid[g.ApplePos.Y][g.ApplePos.X] = Apple
	}
}