package in

import (
	"fmt"
	"stone-game/model"
)

func ScanPileSize() int {
	var size int
	fmt.Print("Enter how many stones will be contained in the Stone Pile: ")
	fmt.Scan(&size)
	return size
}

func ScanPlayerName(playerType string) string {
	var name string
	fmt.Printf("\nEnter the name for the %s Player: ", playerType)
	fmt.Scan(&name)
	return name
}

func ScanGreetFor(player *model.Player) string {
	var greet string
	fmt.Printf("\nHello %s! Say something and Take that Stone!!! -> ", player.GetName())
	fmt.Scan(&greet)
	return greet
}
