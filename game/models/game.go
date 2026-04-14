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

type GameMode int

const (
	GameModeTitle GameMode = iota
	GameModeCharacterCreation
	GameModePlaying
)

type QuitAction int

const (
	QuitActionExitGame QuitAction = iota
	QuitActionSaveAndQuit
	QuitActionQuitToTitle
)

var pauseMenuEntries = []string{
	"Resume",
	"Save",
	"Save and Quit",
	"Quit to Title",
}

var titleMenuEntries = []string{
	"New Game",
	"Load Game",
	"Options",
	"Quit",
}

type CreationStep struct {
	ID          string
	Title       string
	Description string
	Options     []string
}

var defaultCreationSteps = []CreationStep{
	{
		ID:          "class",
		Title:       "Choose Your Class",
		Description: "Select a class. More creation steps will be added later.",
		Options:     []string{"Paladin", "Wizard", "Rogue", "Archer"},
	},
}

// Game represents our main application state.
type Game struct {
	Grid             gruid.Grid                      // drawing grid
	Mode             GameMode                        // current high-level game mode (title or playing)
	TitleCursor      int                             // highlighted entry in title menu
	CreationSteps    []CreationStep                  // step sequence for character creation flow
	CreationStepIdx  int                             // active step index in character creation
	CreationCursor   int                             // selected option index in active creation step
	CreationChoices  map[string]int                  // chosen option index per step ID
	CurrentProfile   *CharacterProfile               // profile used to initialize new runs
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
	PauseMenu        bool                            // whether in-game pause menu is open
	PauseCursor      int                             // highlighted entry in pause menu
	PromptTransition bool                            // asks for floor transition confirmation
	PromptDelta      int                             // +1 down, -1 up
	PromptStairPos   gruid.Point                     // stair position currently being confirmed
	QuitConfirm      bool                            // whether quit confirmation modal is open
	QuitAction       QuitAction                      // selected quit action to execute on confirmation
	QuitFromPause    bool                            // return to pause menu on quit cancellation
	DirtyRun         bool                            // whether there are unsaved changes in current run
	TargetMode       bool                            // whether ranged targeting mode is active
	TargetCursor     gruid.Point                     // cursor position during targeting mode
	DebugMode        bool                            // enables debug-only conveniences at runtime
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
	g.Mode = GameModeTitle
	g.TitleCursor = 0
	g.DirtyRun = false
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
		if m.Mode != GameModePlaying {
			return nil
		}
		if m.Player.Dead || m.PromptTransition || m.ShowInventory || m.TargetMode || m.PauseMenu || m.QuitConfirm {
			return nil
		}
		return m.updateMsgMouse(msg)
	case MsgAutoMove:
		if m.Mode != GameModePlaying {
			return nil
		}
		if m.Player.Dead || m.PromptTransition || m.ShowInventory || m.TargetMode || m.PauseMenu || m.QuitConfirm {
			return nil
		}
		return m.updateMsgAutomove(msg)
	}
	return nil
}

func (m *Game) InitializeMap() {
	m.initializeFloor(false)
	m.DirtyRun = true
	if m.DebugMode && m.Player != nil && len(m.Player.Inventory) == 0 {
		m.Player.DebugFillInventory(m)
		m.AddMessage("Debug mode enabled.")
	}
}

// Draw implements gruid.Model.Draw.
func (m *Game) Draw() gruid.Grid {
	if m.Mode == GameModeTitle {
		m.drawTitleScreen()
		if m.QuitConfirm {
			m.drawQuitConfirm()
		}
		return m.Grid
	}
	if m.Mode == GameModeCharacterCreation {
		m.drawCharacterCreationScreen()
		if m.QuitConfirm {
			m.drawQuitConfirm()
		}
		return m.Grid
	}

	m.drawMapLayer()
	m.drawItemLayer()
	m.drawMonsterLayer()
	m.drawPathLayer()
	if m.TargetMode {
		m.drawTargetLayer()
	}
	m.LogPanel.drawMessageLog(m)
	m.drawHUD()
	if m.Player.Dead {
		m.drawGameOver()
	} else if m.PromptTransition {
		m.drawTransitionPrompt()
	} else if m.ShowInventory {
		m.drawInventory()
	}
	if m.PauseMenu {
		m.drawPauseMenu()
	}
	if m.QuitConfirm {
		m.drawQuitConfirm()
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
	m.Mode = GameModePlaying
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
	m.PauseMenu = false
	m.PauseCursor = 0
	m.TargetMode = false
	m.TargetCursor = gruid.Point{}
	m.QuitConfirm = false
	m.QuitAction = QuitActionExitGame
	m.QuitFromPause = false
	m.DirtyRun = false
	m.LogPanel = NewLogPanel()
	m.Player = nil
	m.InitializeMap()
	if m.CurrentProfile != nil && m.Player != nil {
		m.Player.ApplyCharacterProfile(*m.CurrentProfile, m)
	}
}

func (m *Game) AddMessage(format string, args ...any) {
	m.LogPanel.AddMessage(m, format, args...)
}

func (m *Game) openPauseMenu() {
	m.stopAuto()
	m.Path = nil
	m.ShowInventory = false
	m.TargetMode = false
	m.PauseMenu = true
	if m.PauseCursor < 0 || m.PauseCursor >= len(pauseMenuEntries) {
		m.PauseCursor = 0
	}
}

func (m *Game) requestQuitConfirm(action QuitAction, fromPause bool) {
	m.QuitConfirm = true
	m.QuitAction = action
	m.QuitFromPause = fromPause
	if fromPause {
		m.PauseMenu = false
	}
}

func (m *Game) saveRun() bool {
	// Save system is not implemented yet.
	m.AddMessage("Save is not implemented yet.")
	return false
}

func (m *Game) performQuitAction() gruid.Effect {
	switch m.QuitAction {
	case QuitActionSaveAndQuit:
		m.saveRun()
		return gruid.End()
	case QuitActionQuitToTitle:
		m.enterTitleScreen()
		m.PauseMenu = false
		m.QuitConfirm = false
		return nil
	default:
		return gruid.End()
	}
}

func (m *Game) enterTitleScreen() {
	m.stopAuto()
	m.Path = nil
	m.Mode = GameModeTitle
	m.TitleCursor = 0
	m.PauseMenu = false
	m.ShowInventory = false
	m.TargetMode = false
	m.PromptTransition = false
	m.QuitConfirm = false
}

func (m *Game) beginCharacterCreation() {
	m.stopAuto()
	m.Path = nil
	m.Mode = GameModeCharacterCreation
	m.CreationSteps = append([]CreationStep(nil), defaultCreationSteps...)
	m.CreationStepIdx = 0
	m.CreationCursor = 0
	m.CreationChoices = make(map[string]int)
	m.QuitConfirm = false
}

func (m *Game) advanceCharacterCreation() {
	if len(m.CreationSteps) == 0 || m.CreationStepIdx >= len(m.CreationSteps) {
		return
	}
	step := m.CreationSteps[m.CreationStepIdx]
	if len(step.Options) > 0 {
		choice := m.CreationCursor
		if choice < 0 {
			choice = 0
		}
		if choice >= len(step.Options) {
			choice = len(step.Options) - 1
		}
		m.CreationChoices[step.ID] = choice
	}
	m.CreationStepIdx++
	if m.CreationStepIdx >= len(m.CreationSteps) {
		m.finishCharacterCreation()
		return
	}
	m.CreationCursor = 0
}

func (m *Game) finishCharacterCreation() {
	idx := m.CreationChoices["class"]
	classList := ClassTemplates()
	if idx < 0 || idx >= len(classList) {
		idx = 0
	}
	profile := ProfileFromClassTemplate(classList[idx])
	m.CurrentProfile = &profile
	m.restart()
	m.AddMessage("You begin your journey as a %s.", profile.Class)
}
