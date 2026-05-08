package model

type Play struct {
	player *Player
	stone  *Stone
}

func NewPlay(player *Player, stone *Stone) *Play {
	return &Play{
		player: player,
		stone:  stone,
	}
}

func (play *Play) GetPlayer() *Player {
	return play.player
}

func (play *Play) GetStone() *Stone {
	return play.stone
}
