package out

import (
	"fmt"
	"stone-game/model"
)

func PrintPlay(play *model.Play) {
	if play == nil {
		fmt.Println("\nNo valid play to display.")
		return
	}

	playerName := play.GetPlayer().GetName()
	stonePoints := 0
	if play.GetStone() != nil {
		stonePoints = play.GetStone().GetPoints()
	}

	fmt.Printf("\nPlayer: %s has grabbed a Stone with %d Points.\n%s has %d Points in total.\n", playerName, stonePoints, playerName, play.GetPlayer().GetPoints())
}

func PrintGameOver(player *model.Player, looser *model.Player) {
	fmt.Println("Game Over!")

	if player == nil {
		fmt.Println("\nNo valid winner to display.")
		return
	}

	fmt.Printf("\nThe winner is: %s with %d Points.\nThe looser is: %s with %d Points.\n", player.GetName(), player.GetPoints(), looser.GetName(), looser.GetPoints())
}

func PrintStonePileSize(size int) {
	fmt.Printf("\nStone Pile size: %d\n", size)
}

func PrintPlayer(player *model.Player, playerType string) {
	if player == nil {
		fmt.Println("\nNo valid player to display.")
		return
	}

	fmt.Printf("\n%s Player: %s with %d Points.\n", playerType, player.GetName(), player.GetPoints())
}

func PrintNextPlayerTurn(pile *model.StonePile) {
	if pile == nil {
		fmt.Println("\nNo valid stone pile to display.")
		return
	}

	fmt.Printf("\nNext player's turn... %d stones left.\n", pile.Length())
}
