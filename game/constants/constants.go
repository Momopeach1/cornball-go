package constants

import (
	"codeberg.org/anaseto/gruid"
	"codeberg.org/anaseto/gruid/rl"
)

// maxLOS is the maximum sight range.
const MaxLOS = 10

// Those constants represent the generic colors we use in this example.
const (
	ColorPlayer gruid.Color = 1 + iota // skip special zero value gruid.ColorDefault
	ColorLOS
	ColorDark
)

// Those constants represent styling attributes.
const (
	AttrNone gruid.AttrMask = iota
	AttrReverse
)

// Those constants represent the different types of terrains in the map grid.
const (
	Wall rl.Cell = iota
	Ground
	StairsDown
	StairsUp
)

// Explored is a bit flag layered on top of terrain values.
const Explored rl.Cell = 0b100

const (
	ScreenWidth  = 100
	ScreenHeight = 30
)

const (
	MaxInventorySize   = 28 // max items in the bag (equipment slots are separate)
	MaxVisibleBagItems = 11 // max bag rows visible in inventory modal at once
)

const (
	MapWidth  = 300
	MapHeight = 120
)
