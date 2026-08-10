package constants

import (
	"codeberg.org/anaseto/gruid"
	"codeberg.org/anaseto/gruid/rl"
)

// maxLOS is the maximum sight range.
const MaxLOS = 15
const BaseMonsterCount = 50

const (
	ColorPlayer gruid.Color = 1 + iota // skip special zero value gruid.ColorDefault
	ColorLOS
	ColorDark
	ColorRanged
	ColorNPC        // friendly NPCs and mentors
	ColorChampion   // elite/champion monsters
	ColorGrass      // overworld grass tiles
	ColorTree       // overworld tree tiles
	ColorDungeonEnt // overworld dungeon entrance tile
	ColorStone      // overworld rocky tiles near dungeon
)

// Those constants represent styling attributes.
const (
	AttrNone gruid.AttrMask = iota
	AttrReverse
)

// Those constants represent the different types of terrains in the map grid.
// Values must not use bit 7 (128), which is reserved for the Explored flag.
const (
	Wall            rl.Cell = iota // 0
	Ground                         // 1
	StairsDown                     // 2
	StairsUp                       // 3
	DungeonEntrance                // 4 — overworld entrance to the dungeon
)

// Explored is a bit flag ORed on top of terrain values to mark seen tiles.
// Bit 7 (128) keeps it clear of all terrain values (0–127).
const Explored rl.Cell = 128

const (
	ScreenWidth  = 100
	ScreenHeight = 30
)

const (
	MaxInventorySize   = 28 // max items in the bag (equipment slots are separate)
	MaxVisibleBagItems = 11 // max bag rows visible in inventory modal at once
	MaxStashSize       = 20 // max items in the shared overworld stash
	MaxVisibleStashItems = 10 // max stash rows visible at once in stash UI
)

const (
	MapWidth  = 300
	MapHeight = 120
)
