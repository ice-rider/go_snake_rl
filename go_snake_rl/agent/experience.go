package agent

type Experience struct {
	NextState []float64
	State     []float64
	Reward    float64
	Action    int
	Done      bool
}