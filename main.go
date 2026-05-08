package main

import (
	"stone-game/app"
	"stone-game/model"
	"stone-game/out"
	"time"
)

func main() {
	game := app.NewGame()
	game.PrepareToBegin()

	time.Sleep(2 * time.Second)

	var hasMoreTurns bool = true
	var winner *model.Player
	var looser *model.Player
	for hasMoreTurns {
		winner, looser, hasMoreTurns = game.ExecuteTurn()
	}

	time.Sleep(2 * time.Second)
	out.PrintGameOver(winner, looser)
}
