package models

import (
	"math/rand/v2"

	"codeberg.org/anaseto/gruid"
)

// walker implements rl.RandomWalker.
type Walker struct {
	Rand *rand.Rand
}

// NewWalker creates and initializes a new Walker instance.
func NewWalker(r *rand.Rand) Walker {
	return Walker{Rand: r}
}

// Neighbor returns a random neighbor position, favoring horizontal directions
// (because the maps we use are longer in that direction).
func (w Walker) Neighbor(p gruid.Point) gruid.Point {
	switch w.Rand.IntN(6) {
	case 0, 1:
		return p.Shift(1, 0)
	case 2, 3:
		return p.Shift(-1, 0)
	case 4:
		return p.Shift(0, 1)
	default:
		return p.Shift(0, -1)
	}
}
