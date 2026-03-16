package models

import (
	"time"

	"codeberg.org/anaseto/gruid"
)

// autoMove represents the information for an automatic-movement step.
type AutoMove struct {
	// delta represents a position variation such as (0,1), that
	// will be used in position arithmetic to move from one position to an
	// adjacent one in a certain direction.
	Delta gruid.Point

	Path bool // whether following a path (instead of a simple direction)
}

// msgAutoMove is used to ask Update to move the player's position by delta.
type MsgAutoMove struct {
	Delta gruid.Point
}

// automoveCmd returns a command that signals automatic movement in a given
// direction.
func AutomoveCmd(pdelta gruid.Point) gruid.Cmd {
	d := time.Millisecond * 30 // automatic movement time interval
	return func() gruid.Msg {
		t := time.NewTimer(d)
		<-t.C
		return MsgAutoMove{Delta: pdelta}
	}
}
