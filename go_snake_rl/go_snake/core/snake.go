package core

type SnakeSegment struct {
	Pos Position
	Next *SnakeSegment
}

type Snake struct {
	Head *SnakeSegment
	Direction Direction
	Size int
	MaxSize int
}

func NewSnake(startPos Position, startDirection Direction) *Snake {
	head := &SnakeSegment{Pos: startPos}
	return &Snake{
		Head: head,
		Direction: startDirection,
		Size: 1,
		MaxSize: 1,
	}
}

func (s *Snake) Move(newPos Position) {
	newHead := &SnakeSegment{Pos: newPos, Next: s.Head}
	s.Head = newHead

	// Remove tail if snake is longer than max size
	current := s.Head
	for i := 0; i < s.MaxSize-1 && current.Next != nil; i++ {
		current = current.Next
	}
	if current.Next != nil {
		current.Next = nil
	}

	s.Size = 0
	current = s.Head
	for current != nil {
		s.Size++
		current = current.Next
	}
}