package model

import (
	"time"
)

type Player struct {
	name   string
	pile   *StonePile
	points int
}

func NewPlayer(pile *StonePile, name string) *Player {
	return &Player{
		name:   name,
		pile:   pile,
		points: 0,
	}
}

func (player *Player) GrabAStone() *Play {
	time.Sleep(1 * time.Second)

	if player.pile == nil {
		return NewPlay(player, nil)
	}

	stone, found := player.pile.PeekStoneFromTop()
	if found {
		player.accumulatePoints(stone.GetPoints())
	}

	return NewPlay(player, stone)
}

func (player *Player) GetName() string {
	return player.name
}

func (player *Player) GetPoints() int {
	return player.points
}

func (player *Player) accumulatePoints(points int) {
	player.points += points
}
