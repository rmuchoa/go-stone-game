package app

import (
	"fmt"
	"math/rand"
	"stone-game/in"
	"stone-game/model"
	"stone-game/out"
	"time"
)

type Game struct {
	currentPlayer *model.Player
	nextPlayer    *model.Player
	stonePile     *model.StonePile
}

func NewGame() *Game {
	return &Game{}
}

func (game *Game) ExecuteTurn() (winner *model.Player, looser *model.Player, moreTurns bool) {

	if game.stonePile == nil {
		return nil, nil, false
	}

	greet := in.ScanGreetFor(game.currentPlayer)
	fmt.Println(greet)

	play := game.currentPlayer.GrabAStone()
	out.PrintPlay(play)

	if game.stonePile.HasMoreStones() {
		out.PrintNextPlayerTurn(game.stonePile)
		game.switchPlayers()
		return nil, nil, true
	}

	return game.getWinner(), game.getLooser(), false
}

func (game *Game) switchPlayers() {
	game.currentPlayer, game.nextPlayer = game.nextPlayer, game.currentPlayer
}

func (game *Game) getWinner() *model.Player {
	if game.currentPlayer.GetPoints() > game.nextPlayer.GetPoints() {
		return game.currentPlayer
	}
	return game.nextPlayer
}

func (game *Game) getLooser() *model.Player {
	if game.currentPlayer.GetPoints() < game.nextPlayer.GetPoints() {
		return game.currentPlayer
	}
	return game.nextPlayer
}

func (game *Game) PrepareToBegin() {
	game.preparePileStone()
	game.prepareCurrentPlayer()
	game.prepareNextPlayer()
}

func (game *Game) preparePileStone() {
	pileSize := in.ScanPileSize()
	game.stonePile = game.buildStonePile(pileSize)
	out.PrintStonePileSize(game.stonePile.Length())
}

func (game *Game) buildStonePile(size int) *model.StonePile {
	rand.Seed(time.Now().UnixNano())

	stonePile := model.NewStonePile(size)

	for i := 0; i < size; i++ {
		points := rand.Intn(100) + 1 // valores entre 1 e 100 pontos
		stone := model.NewStone(points)
		stonePile.PushStoneOnTop(stone)
	}

	return stonePile
}

func (game *Game) prepareCurrentPlayer() {
	currentPlayerName := in.ScanPlayerName("Current")
	game.currentPlayer = model.NewPlayer(game.stonePile, currentPlayerName)
	out.PrintPlayer(game.currentPlayer, "Current")
}

func (game *Game) prepareNextPlayer() {
	nextPlayerName := in.ScanPlayerName("Next")
	game.nextPlayer = model.NewPlayer(game.stonePile, nextPlayerName)
	out.PrintPlayer(game.nextPlayer, "Next")
}
