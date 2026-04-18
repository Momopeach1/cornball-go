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
		Options:     []string{"Fighter", "Paladin", "Rogue", "Archer", "Shaman", "Wizard"},
	},
}

type CharCreation struct {
	Steps   []CreationStep
	StepIdx int
	Cursor  int
	Choices map[string]int
	Profile *CharacterProfile
}

type InventoryUI struct {
	Open   bool
	Cursor int
	Scroll int
}

type TargetUI struct {
	Active        bool
	Cursor        gruid.Point
	SpellMenuOpen bool
	SpellCursor   int
	PendingSpell  SpellID
}

type PauseUI struct {
	Open        bool
	Cursor      int
	QuitConfirm bool
	QuitAction  QuitAction
	FromPause   bool
}

// Game represents our main application state.
type Game struct {
	Grid             gruid.Grid                      // drawing grid
	Mode             GameMode                        // current high-level game mode (title or playing)
	TitleCursor      int                             // highlighted entry in title menu
	Creation         CharCreation                    // character creation flow state and selected profile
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
	Inv              InventoryUI                     // inventory panel state
	Pause            PauseUI                         // pause/quit menu state
	Target           TargetUI                        // ranged targeting and spell menu state
	PromptTransition bool                            // asks for floor transition confirmation
	PromptDelta      int                             // +1 down, -1 up
	PromptStairPos   gruid.Point                     // stair position currently being confirmed
	DirtyRun         bool                            // whether there are unsaved changes in current run
	CharScreen       bool                            // whether the character info screen is open
	DebugMode        bool                            // enables debug-only conveniences at runtime
}

// NewGame creates and initializes a new Game instance.
func NewGame(gd gruid.Grid, debug bool) *Game {
	g := &Game{
		Grid:       gd,
		LogPanel:   NewLogPanel(),
		FloorCache: make(map[int]*FloorState),
		StairLinks: make(map[StairEndpoint]StairEndpoint),
		DebugMode:  debug,
	}
	g.InitializeMap()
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
		if m.Player.Dead || m.PromptTransition || m.Inv.Open || m.Target.Active || m.Target.SpellMenuOpen || m.CharScreen || m.Pause.Open || m.Pause.QuitConfirm {
			return nil
		}
		return m.updateMsgMouse(msg)
	case MsgAutoMove:
		if m.Mode != GameModePlaying {
			return nil
		}
		if m.Player.Dead || m.PromptTransition || m.Inv.Open || m.Target.Active || m.Target.SpellMenuOpen || m.CharScreen || m.Pause.Open || m.Pause.QuitConfirm {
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
		drawTitleScreen(m.Grid, m.TitleCursor)
		if m.Pause.QuitConfirm {
			drawQuitConfirm(m.Grid, m.Pause, m.DirtyRun)
		}
		return m.Grid
	}
	if m.Mode == GameModeCharacterCreation {
		drawCharacterCreationScreen(m.Grid, m.Creation)
		if m.Pause.QuitConfirm {
			drawQuitConfirm(m.Grid, m.Pause, m.DirtyRun)
		}
		return m.Grid
	}

	drawMapLayer(m.Grid, m.Mapgd, m.Cam, m.Fov, m.Player.Pos)
	drawItemLayer(m.Grid, m.FloorItems, m.Fov, m.Player.Pos, m.Cam)
	drawMonsterLayer(m.Grid, m.Mapgd, m.Monsters, m.Fov, m.Player.Pos, m.Cam)
	drawPathLayer(m.Grid, m.Path, m.Cam)
	if m.Target.Active {
		drawTargetLayer(m.Grid, m.Player.Pos, m.Target.Cursor, m.Cam)
	}
	m.LogPanel.drawMessageLog(m.Grid)
	drawHUD(m.Grid, m.Player, m.Floor)
	if m.Player.Dead {
		drawGameOver(m.Grid, m.Player, m.Floor, m.MonstersKilled)
	} else if m.PromptTransition {
		drawTransitionPrompt(m.Grid, m.PromptDelta)
	} else if m.Inv.Open {
		drawInventory(m.Grid, m.Player, &m.Inv)
	}
	if m.Pause.Open {
		drawPauseMenu(m.Grid, m.Pause)
	}
	if m.Target.SpellMenuOpen {
		drawSpellMenu(m.Grid, m.Player, m.Target)
	}
	if m.CharScreen {
		drawCharScreen(m.Grid, m.Player)
	}
	if m.Pause.QuitConfirm {
		drawQuitConfirm(m.Grid, m.Pause, m.DirtyRun)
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
	DeleteRunSave()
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
	m.Inv = InventoryUI{}
	m.Pause = PauseUI{}
	m.Target = TargetUI{}
	m.CharScreen = false
	m.DirtyRun = false
	m.LogPanel = NewLogPanel()
	m.Player = nil
	m.InitializeMap()
	if m.Creation.Profile != nil && m.Player != nil {
		m.Player.ApplyCharacterProfile(*m.Creation.Profile, m)
	}
}

func (m *Game) AddMessage(format string, args ...any) {
	m.LogPanel.AddMessage(m.Grid.Size(), format, args...)
}

func (m *Game) openPauseMenu() {
	m.stopAuto()
	m.Path = nil
	m.Inv.Open = false
	m.Target.Active = false
	m.Target.SpellMenuOpen = false
	m.CharScreen = false
	m.Pause.Open = true
	if m.Pause.Cursor < 0 || m.Pause.Cursor >= len(pauseMenuEntries) {
		m.Pause.Cursor = 0
	}
}

func (m *Game) requestQuitConfirm(action QuitAction, fromPause bool) {
	m.Pause.QuitConfirm = true
	m.Pause.QuitAction = action
	m.Pause.FromPause = fromPause
	if fromPause {
		m.Pause.Open = false
	}
}

func (m *Game) saveRun() bool {
	if err := SaveRun(m); err != nil {
		m.AddMessage("Save failed: %v", err)
		return false
	}
	m.DirtyRun = false
	m.AddMessage("Run saved.")
	return true
}

func (m *Game) performQuitAction() gruid.Effect {
	switch m.Pause.QuitAction {
	case QuitActionSaveAndQuit:
		if !m.saveRun() {
			m.Pause.QuitConfirm = false
			m.Pause.Open = true
			return nil
		}
		return gruid.End()
	case QuitActionQuitToTitle:
		m.enterTitleScreen()
		m.Pause.Open = false
		m.Pause.QuitConfirm = false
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
	m.Pause.Open = false
	m.Inv.Open = false
	m.Target.Active = false
	m.PromptTransition = false
	m.Pause.QuitConfirm = false
}

func (m *Game) beginCharacterCreation() {
	m.stopAuto()
	m.Path = nil
	m.Mode = GameModeCharacterCreation
	m.Creation.Steps = append([]CreationStep(nil), defaultCreationSteps...)
	m.Creation.StepIdx = 0
	m.Creation.Cursor = 0
	m.Creation.Choices = make(map[string]int)
	m.Pause.QuitConfirm = false
}

func (m *Game) advanceCharacterCreation() {
	if len(m.Creation.Steps) == 0 || m.Creation.StepIdx >= len(m.Creation.Steps) {
		return
	}
	step := m.Creation.Steps[m.Creation.StepIdx]
	if len(step.Options) > 0 {
		choice := m.Creation.Cursor
		if choice < 0 {
			choice = 0
		}
		if choice >= len(step.Options) {
			choice = len(step.Options) - 1
		}
		m.Creation.Choices[step.ID] = choice
	}
	m.Creation.StepIdx++
	if m.Creation.StepIdx >= len(m.Creation.Steps) {
		m.finishCharacterCreation()
		return
	}
	m.Creation.Cursor = 0
}

func (m *Game) finishCharacterCreation() {
	idx := m.Creation.Choices["class"]
	classList := ClassTemplates()
	if idx < 0 || idx >= len(classList) {
		idx = 0
	}
	profile := ProfileFromClassTemplate(classList[idx])
	m.Creation.Profile = &profile
	m.restart()
	m.AddMessage("You begin your journey as a %s.", profile.Class)
}
