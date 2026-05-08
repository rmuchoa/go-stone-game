package model

type Stone struct {
	points int
}

func NewStone(points int) *Stone {
	return &Stone{points: points}
}

func (stone *Stone) GetPoints() int {
	return stone.points
}

func (stone *Stone) SetPoints(points int) {
	stone.points = points
}
