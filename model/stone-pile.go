package model

import (
	"sync"
)

type StonePile struct {
	mutex  sync.Mutex
	stones []*Stone
}

func NewStonePile(maxSize int) *StonePile {
	stonePile := &StonePile{
		stones: make([]*Stone, 0, maxSize),
	}
	return stonePile
}

func (pile *StonePile) PeekStoneFromTop() (*Stone, bool) {
	pile.mutex.Lock()
	defer pile.mutex.Unlock()

	if len(pile.stones) == 0 {
		return nil, false
	}

	position := len(pile.stones) - 1
	stone := pile.stones[position]
	pile.stones = pile.stones[:position]
	return stone, true
}

func (pile *StonePile) PushStoneOnTop(stone *Stone) {
	if stone == nil {
		return
	}

	pile.mutex.Lock()
	defer pile.mutex.Unlock()
	pile.stones = append(pile.stones, stone)
}

func (pile *StonePile) HasMoreStones() bool {
	pile.mutex.Lock()
	defer pile.mutex.Unlock()
	return len(pile.stones) > 0
}

func (pile *StonePile) Length() int {
	pile.mutex.Lock()
	defer pile.mutex.Unlock()
	return len(pile.stones)
}
