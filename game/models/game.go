package models

import (
	"fmt"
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
	NPCs             []*NPC
	NPCPositions     map[gruid.Point]*NPC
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
	GameModeOverworld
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

type LegacyUI struct {
	Open     bool
	Cursor   int
	Feedback string
}

type ShopUI struct {
	Open     bool
	Cursor   int
	Merchant *NPC
}

type StashUI struct {
	Open        bool
	FocusStash  bool // true = navigating stash panel, false = navigating bag panel
	StashCursor int
	BagCursor   int
	StashScroll int
	BagScroll   int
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
	NPCs             []*NPC                          // NPCs on the current floor
	NPCPositions     map[gruid.Point]*NPC            // for O(1) NPC position checks
	Meta             *MetaProgress                   // persistent meta-progress across runs
	EchosThisRun     int                             // echo shards earned in the current run
	RunEnded         bool                            // true once handleRunEnd has fired for this run
	Legacy               LegacyUI                        // legacy upgrade shop state
	Shop                 ShopUI                          // in-game merchant shop state
	Stash                StashUI                         // overworld shared stash UI state
	OverworldMapgd        rl.Grid                   // static overworld map (built once, reused)
	OverworldNPCs         []*NPC                    // persistent overworld NPCs (party, sage)
	OverworldNPCPositions map[gruid.Point]*NPC      // O(1) lookup for overworld NPCs
	PromptEnterDungeon    bool                      // "enter the dungeon?" confirmation prompt
	ClassSwitchPrompt     bool                      // "switch to this class?" confirmation prompt
	ClassSwitchTarget     CharacterClass            // class the player is being asked to switch to
}

// NewGame creates and initializes a new Game instance.
func NewGame(gd gruid.Grid, debug bool) *Game {
	meta, err := LoadMeta()
	if err != nil {
		meta = defaultMeta()
	}
	g := &Game{
		Grid:                  gd,
		LogPanel:              NewLogPanel(),
		FloorCache:            make(map[int]*FloorState),
		StairLinks:            make(map[StairEndpoint]StairEndpoint),
		DebugMode:             debug,
		Meta:                  meta,
		OverworldNPCPositions: make(map[gruid.Point]*NPC),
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
		if m.Player.Dead || m.PromptTransition || m.Inv.Open || m.Target.Active || m.Target.SpellMenuOpen || m.CharScreen || m.Pause.Open || m.Pause.QuitConfirm || m.Shop.Open {
			return nil
		}
		return m.updateMsgMouse(msg)
	case MsgAutoMove:
		if m.Mode != GameModePlaying {
			return nil
		}
		if m.Player.Dead || m.PromptTransition || m.Inv.Open || m.Target.Active || m.Target.SpellMenuOpen || m.CharScreen || m.Pause.Open || m.Pause.QuitConfirm || m.Shop.Open {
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

	if m.Mode == GameModeOverworld {
		drawOverworld(m.Grid, m.Mapgd, m.NPCs, m.Player.Pos, m.Cam)
		drawHUD(m.Grid, m.Player, 0)
		m.LogPanel.drawMessageLog(m.Grid)
		if m.PromptEnterDungeon {
			drawDungeonEntrancePrompt(m.Grid)
		}
		if m.ClassSwitchPrompt {
			drawClassSwitchPrompt(m.Grid, m.ClassSwitchTarget)
		}
		if m.Legacy.Open {
			drawLegacyMenu(m.Grid, m.Meta, &m.Legacy)
		}
		if m.Stash.Open {
			drawStashUI(m.Grid, m.Meta.Stash, m.Player, &m.Stash)
		}
		if m.Inv.Open {
			drawInventory(m.Grid, m.Player, &m.Inv)
		}
		if m.CharScreen {
			drawCharScreen(m.Grid, m.Player)
		}
		if m.Target.SpellMenuOpen {
			drawSpellMenu(m.Grid, m.Player, m.Target)
		}
		if m.Pause.Open {
			drawPauseMenu(m.Grid, m.Pause)
		}
		if m.Pause.QuitConfirm {
			drawQuitConfirm(m.Grid, m.Pause, m.DirtyRun)
		}
		return m.Grid
	}

	drawMapLayer(m.Grid, m.Mapgd, m.Cam, m.Fov, m.Player.Pos)
	drawItemLayer(m.Grid, m.FloorItems, m.Fov, m.Player.Pos, m.Cam)
	drawMonsterLayer(m.Grid, m.Mapgd, m.Monsters, m.Fov, m.Player.Pos, m.Cam)
	drawNPCLayer(m.Grid, m.NPCs, m.Fov, m.Player.Pos, m.Cam)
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
	if m.Shop.Open {
		drawShopMenu(m.Grid, m.Player, m.Shop)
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
	cell := utils.Cell(m.Mapgd.At(p))
	return cell != constants.Wall
}

func (m *Game) restart() {
	DeleteRunSave()
	m.MonstersKilled = 0
	m.EchosThisRun = 0
	m.RunEnded = false
	m.NPCs = nil
	m.NPCPositions = make(map[gruid.Point]*NPC)
	m.Legacy = LegacyUI{}
	m.Shop = ShopUI{}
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
	m.applyMetaUpgrades()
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
		if m.Mode == GameModeOverworld {
			if m.Meta != nil {
				m.Meta.InOverworld = true
				m.Meta.OverworldPlayerPos = m.Player.Pos
				if err := SaveMeta(m.Meta); err != nil {
					m.AddMessage("Save failed: %v", err)
					m.Pause.QuitConfirm = false
					m.Pause.Open = true
					return nil
				}
			}
			return gruid.End()
		}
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

	unlocked := m.Meta.UnlockedClasses
	if len(unlocked) == 0 {
		unlocked = defaultUnlockedClasses
	}
	opts := make([]string, len(unlocked))
	for i, c := range unlocked {
		opts[i] = string(c)
	}
	m.Creation.Steps = []CreationStep{{
		ID:          "class",
		Title:       "Choose Your Class",
		Description: "Select a class. More creation steps will be added later.",
		Options:     opts,
	}}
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
	step := m.Creation.Steps[0]
	if idx < 0 || idx >= len(step.Options) {
		idx = 0
	}
	tmpl, ok := ClassTemplateByName(step.Options[idx])
	if !ok {
		tmpl = ClassTemplates()[0]
	}
	profile := ProfileFromClassTemplate(tmpl)
	m.Creation.Profile = &profile

	// Build the player with the chosen class but don't start the dungeon yet.
	if m.Rand == nil {
		m.Rand = rand.New(rand.NewPCG(rand.Uint64(), rand.Uint64()))
	}
	fov := rl.NewFOV(gruid.NewRange(0, 0, 1, 1)) // placeholder; overworld will reassign
	m.Player = NewPlayer(gruid.Point{}, fov)
	m.Player.ApplyCharacterProfile(profile, m)
	m.applyMetaUpgrades()

	m.LogPanel = NewLogPanel()
	m.FloorCache = make(map[int]*FloorState)
	m.StairLinks = make(map[StairEndpoint]StairEndpoint)
	m.MonstersKilled = 0
	m.EchosThisRun = 0
	m.RunEnded = false

	m.enterOverworld()
	m.AddMessage("You and your companions arrive at the dungeon entrance.")
}

func (m *Game) applyMetaUpgrades() {
	if m.Meta == nil || m.Player == nil {
		return
	}
	u := m.Meta.Upgrades
	if lvl := u[UpgradeStartingHP]; lvl > 0 {
		bonus := lvl * 5
		m.Player.MaxHP += bonus
		m.Player.HP += bonus
	}
	if lvl := u[UpgradeStartingGold]; lvl > 0 {
		m.Player.Gold += lvl * 10
	}
	if u[UpgradeStartingPotion] >= 1 {
		if len(m.Player.Inventory) < constants.MaxInventorySize {
			if item := NewItemByName("Health Potion", m.Rand); item != nil {
				m.Player.Inventory = append(m.Player.Inventory, item)
			}
		}
	}
}

func (m *Game) purchaseUpgrade() {
	if m.Legacy.Cursor < 0 || m.Legacy.Cursor >= len(UpgradeCatalog) {
		return
	}
	def := UpgradeCatalog[m.Legacy.Cursor]
	current := m.Meta.Upgrades[def.ID]
	if current >= def.MaxLevel {
		m.Legacy.Feedback = "Already at maximum level."
		return
	}
	if m.Meta.EchoShards < def.CostPerLevel {
		m.Legacy.Feedback = fmt.Sprintf("Need %d shards (have %d).", def.CostPerLevel, m.Meta.EchoShards)
		return
	}
	m.Meta.Upgrades[def.ID]++
	m.Meta.EchoShards -= def.CostPerLevel
	if err := SaveMeta(m.Meta); err != nil {
		m.Legacy.Feedback = fmt.Sprintf("Save failed: %v", err)
		return
	}
	m.Legacy.Feedback = fmt.Sprintf("Purchased! (%d shards remaining)", m.Meta.EchoShards)
}

func (m *Game) buyShopItem() {
	if m.Shop.Merchant == nil {
		return
	}
	stock := m.Shop.Merchant.Stock
	if m.Shop.Cursor < 0 || m.Shop.Cursor >= len(stock) {
		return
	}
	entry := &stock[m.Shop.Cursor]
	if entry.Sold {
		m.AddMessage("That item is already sold.")
		return
	}
	if m.Player.Gold < entry.Price {
		m.AddMessage("You can't afford that (need %d gold, have %d).", entry.Price, m.Player.Gold)
		return
	}
	if len(m.Player.Inventory) >= constants.MaxInventorySize {
		m.AddMessage("Your inventory is full.")
		return
	}
	item := NewItemByName(entry.Name, m.Rand)
	if item == nil {
		m.AddMessage("The merchant is out of that item.")
		return
	}
	m.Player.Gold -= entry.Price
	entry.Sold = true
	m.Player.Inventory = append(m.Player.Inventory, item)
	m.AddMessage("You buy a %s for %d gold.", entry.Name, entry.Price)
}

func (m *Game) saveCurrentPlayerToParty() {
	if m.Meta == nil || m.Player == nil || m.Player.Class == "" {
		return
	}
	m.Meta.Party[m.Player.Class] = &PartyMember{
		Class:     m.Player.Class,
		Level:     m.Player.Level,
		XP:        m.Player.XP,
		NextXP:    m.Player.NextXP,
		MaxHP:     m.Player.MaxHP,
		MaxMana:   m.Player.MaxMana,
		Equipment: m.Player.Equipment,
	}
}

func (m *Game) recalculateEquipmentBonuses() {
	m.Player.ArmorFlat = 0
	m.Player.MagicResFlat = 0
	for _, item := range m.Player.Equipment {
		if item != nil && item.EquipStats != nil {
			m.Player.ArmorFlat += item.EquipStats.ArmorBonus
			m.Player.MagicResFlat += item.EquipStats.MagicResBonus
		}
	}
}

func (m *Game) switchToClass(target CharacterClass) {
	m.saveCurrentPlayerToParty()

	tmpl, ok := ClassTemplateByName(string(target))
	if !ok {
		m.AddMessage("Unknown class: %s", target)
		return
	}
	profile := ProfileFromClassTemplate(tmpl)

	if pm, exists := m.Meta.Party[target]; exists {
		// Returning character — restore base class stats then overlay saved progression.
		m.Player.Class = profile.Class
		m.Player.STR = profile.BaseSTR
		m.Player.INT = profile.BaseINT
		m.Player.VIT = profile.BaseVIT
		m.Player.DEX = profile.BaseDEX
		m.Player.Growth = profile.Growth
		m.Player.KnownSpells = append([]SpellID(nil), profile.StartingSpells...)
		m.Player.Level = pm.Level
		m.Player.XP = pm.XP
		m.Player.NextXP = pm.NextXP
		m.Player.MaxHP = pm.MaxHP
		m.Player.MaxMana = pm.MaxMana
		m.Player.Inventory = nil
		m.Player.Dead = false
		m.Player.KilledBy = ""
		if pm.Equipment != nil {
			m.Player.Equipment = pm.Equipment
		} else {
			m.Player.Equipment = make(map[EquipSlot]*Item)
		}
		m.recalculateEquipmentBonuses()
	} else {
		// First time playing this class — fresh character with starting items.
		m.Player.ApplyCharacterProfile(profile, m)
	}
	m.Player.HP = m.Player.MaxHP
	m.Player.Mana = m.Player.MaxMana

	if err := SaveMeta(m.Meta); err != nil {
		m.AddMessage("Warning: could not save progress: %v", err)
	}

	m.ClassSwitchPrompt = false
	m.enterOverworld()
	m.AddMessage("%s takes the lead.", target)
}

func (m *Game) handleRunEnd() {
	if m.RunEnded {
		return
	}
	m.RunEnded = true
	result := RunResult{
		Class:          m.Player.Class,
		FloorReached:   m.Floor,
		MonstersKilled: m.MonstersKilled,
		KilledBy:       m.Player.KilledBy,
		EchoEarned:     m.EchosThisRun,
	}
	RecordRun(result, m.Meta)
	m.Meta.EchoShards += m.EchosThisRun
	if err := SaveMeta(m.Meta); err != nil {
		m.AddMessage("Warning: meta-progress could not be saved: %v", err)
	}
	DeleteRunSave()
	// Player returns to the overworld on any key press (handled in input.go).
}

// returnToOverworldAfterDeath saves the player's equipment to their party slot,
// clears the inventory bag (bag is lost on death), then enters the overworld.
func (m *Game) returnToOverworldAfterDeath() {
	m.saveCurrentPlayerToParty()
	m.Player.Inventory = nil
	m.enterOverworld()
}
