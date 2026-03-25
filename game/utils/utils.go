package utils

import (
	"math/rand/v2"

	"codeberg.org/anaseto/gruid"
	"codeberg.org/anaseto/gruid/rl"
	"github.com/Momopeach1/cornball-go/game/constants"
)

func Cell(c rl.Cell) rl.Cell {
	return c &^ constants.Explored
}

func Explored(c rl.Cell) bool {
	return c&constants.Explored != 0
}

func Abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

func Distance(p, q gruid.Point) int {
	p = p.Sub(q)
	return Abs(p.X) + Abs(p.Y)
}

func Min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

// FindRandomWalkablePosition finds a random walkable position on the given map grid.
func FindRandomWalkablePosition(mapgd rl.Grid, rand *rand.Rand) gruid.Point {
	max := mapgd.Size()
	var p gruid.Point
	for {
		p = gruid.Point{X: rand.IntN(max.X), Y: rand.IntN(max.Y)}
		if Cell(mapgd.At(p)) != constants.Wall { // Remove "utils." prefix
			return p
		}
	}
}

func Max(a, b int) int {
	if a > b {
		return a
	}
	return b
}
