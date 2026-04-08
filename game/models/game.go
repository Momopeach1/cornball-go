package models

import (
	"math/rand/v2"

	"codeberg.org/anaseto/gruid"
	"codeberg.org/anaseto/gruid/paths"
	"codeberg.org/anaseto/gruid/rl"
	"github.com/Momopeach1/cornball-go/game/constants"
	"github.com/Momopeach1/cornball-go/game/utils"
)

type FloorState struct {
	Mapgd            rl.Grid
	Monsters         []*Monster
	MonsterPositions map[gruid.Point]*Monster
	FloorItems       map[gruid.Point]*Item
}

type StairEndpoint struct {
	Floor int
	Pos   gruid.Point
}

// Game represents our main application state.
type Game struct {
	Grid             gruid.Grid                      // drawing grid
	Move             AutoMove                        // automatic movement
	Pr               *paths.PathRange                // path finding in the grid range
	Path             []gruid.Point                   // current path (reverse highlighting)
	Mapgd            rl.Grid                         // map grid
	Rand             *rand.Rand                      // random number generator
	Fov              *rl.FOV                         // field of vision
	Monsters         []*Monster                      // list of monsters in the game
	MonsterPositions map[gruid.Point]*Monster        // for O(1) monster position checks
	Player           *Player                         // player entity
	LogPanel         *LogPanel                       // log panel state
	Cam              gruid.Point                     // camera position (top-left of the screen in map coordinates)
	EntryStair       rl.Cell                         // stair type at spawn position when entering a floor
	EntryPos         gruid.Point                     // exact entry position when re-entering through a linked stair
	UseEntryPos      bool                            // whether EntryPos should be used for spawn
	Floor            int                             // current dungeon floor
	FloorCache       map[int]*FloorState             // cached floor states by floor number
	StairLinks       map[StairEndpoint]StairEndpoint // explicit stair-to-stair links across floors
	MonstersKilled   int                             // total monsters defeated this run
	FloorItems       map[gruid.Point]*Item           // items currently on the floor
	ShowInventory    bool                            // whether the inventory panel is open
	InvCursor        int                             // cursor row in the inventory modal (equipment slots first, then bag)
	InvScroll        int                             // scroll offset into the bag section of the inventory modal
	PromptTransition bool                            // asks for floor transition confirmation
	PromptDelta      int                             // +1 down, -1 up
	PromptStairPos   gruid.Point                     // stair position currently being confirmed
}

// NewGame creates and initializes a new Game instance.
func NewGame(gd gruid.Grid) *Game {
	g := &Game{
		Grid:       gd,
		LogPanel:   NewLogPanel(),
		FloorCache: make(map[int]*FloorState),
		StairLinks: make(map[StairEndpoint]StairEndpoint),
	}
	g.InitializeMap() // Call the initialization method here
	return g
}

// Update implements gruid.Model.Update. It handles keyboard and mouse input
// messages and updates the model in response to them.
func (m *Game) Update(msg gruid.Msg) gruid.Effect {
	switch msg := msg.(type) {
	case gruid.MsgInit:
		m.InitializeMap()
	case gruid.MsgKeyDown:
		return m.updateMsgKeyDown(msg)
	case gruid.MsgMouse:
		if m.Player.Dead || m.PromptTransition || m.ShowInventory {
			return nil
		}
		return m.updateMsgMouse(msg)
	case MsgAutoMove:
		if m.Player.Dead || m.PromptTransition || m.ShowInventory {
			return nil
		}
		return m.updateMsgAutomove(msg)
	}
	return nil
}

func (m *Game) InitializeMap() {
	m.initializeFloor(false)
}

// Draw implements gruid.Model.Draw.
func (m *Game) Draw() gruid.Grid {
	m.drawMapLayer()
	m.drawItemLayer()
	m.drawMonsterLayer()
	m.drawPathLayer()
	m.LogPanel.drawMessageLog(m)
	m.drawHUD()
	if m.Player.Dead {
		m.drawGameOver()
	} else if m.PromptTransition {
		m.drawTransitionPrompt()
	} else if m.ShowInventory {
		m.drawInventory()
	}
	return m.Grid
}

func (m *Game) passable(p gruid.Point) bool {
	if p == m.Player.Pos {
		return false
	}
	unit := utils.Cell(m.Mapgd.At(p))
	if unit == constants.Wall {
		return false
	}
	// Prevent entities (especially monsters) from moving onto tiles already
	// occupied by a monster, so MonsterPositions remains a one-monster-per-tile
	// index and is not silently overwritten.
	if _, occupied := m.MonsterPositions[p]; occupied {
		return false
	}
	return true
}

func (m *Game) playerCanActAt(p gruid.Point) bool {
	if !m.Mapgd.Contains(p) {
		return false
	}
	return utils.Cell(m.Mapgd.At(p)) != constants.Wall
}

func (m *Game) restart() {
	m.MonstersKilled = 0
	m.Floor = 1
	m.EntryStair = constants.Ground
	m.EntryPos = gruid.Point{}
	m.UseEntryPos = false
	m.FloorCache = make(map[int]*FloorState)
	m.StairLinks = make(map[StairEndpoint]StairEndpoint)
	m.PromptTransition = false
	m.PromptDelta = 0
	m.PromptStairPos = gruid.Point{}
	m.ShowInventory = false
	m.InvCursor = 0
	m.InvScroll = 0
	m.LogPanel = NewLogPanel()
	m.Player = nil
	m.InitializeMap()
}

func (m *Game) AddMessage(format string, args ...any) {
	m.LogPanel.AddMessage(m, format, args...)
}
