package main

import (
	"strconv"

	"github.com/mind-vm/tabler-templ/blocks/game"
)

func itoaDemo(n int) string { return strconv.Itoa(n) }

// gameCommunityBoard is the leaderboard of the community home: the shorter rows of a narrow column.
func gameCommunityBoard() []game.Entry {
	es := gameBoard(3)
	for i := range es {
		es[i].Note = ""
	}
	return es
}
