package models

import (
	"math/rand/v2"

	"codeberg.org/anaseto/gruid"
	"codeberg.org/anaseto/gruid/paths"
	"codeberg.org/anaseto/gruid/rl"
	"github.com/Momopeach1/cornball-go/game/constants"
	"github.com/Momopeach1/cornball-go/game/utils"
)

const (
	overworldW = 130
	overworldH = 38
)

var (
	overworldSpawnPos   = gruid.Point{X: 21, Y: 17}
	overworldDungeonPos = gruid.Point{X: 105, Y: 28}
)

var overworldSagePos  = gruid.Point{X: 21, Y: 20}
var overworldStashPos = gruid.Point{X: 16, Y: 19}

// Fixed overworld positions for each class's party member NPC.
var overworldPartyPositions = map[CharacterClass]gruid.Point{
	ClassFighter: {X: 17, Y: 12},
	ClassRogue:   {X: 22, Y: 11},
	ClassArcher:  {X: 25, Y: 13},
	ClassWizard:  {X: 19, Y: 15},
	ClassPaladin: {X: 14, Y: 13},
	ClassShaman:  {X: 27, Y: 14},
}

// stoneRadius is the Manhattan distance from the dungeon entrance within which
// Wall tiles render as stone (#) instead of trees (T).
const stoneRadius = 20

// overworldTrees lists Wall tile positions. Tiles within stoneRadius of the
// dungeon entrance will render as rocky outcrops; others as trees.
// The corridor y=[15,20] from x=28 to x=95 is deliberately kept clear as a path.
var overworldTrees = []gruid.Point{
	// Top border
	{X: 10, Y: 0}, {X: 25, Y: 1}, {X: 40, Y: 0}, {X: 58, Y: 1},
	{X: 75, Y: 0}, {X: 90, Y: 1}, {X: 108, Y: 0}, {X: 122, Y: 1},
	// Bottom border
	{X: 8, Y: 37}, {X: 20, Y: 36}, {X: 35, Y: 37}, {X: 52, Y: 36},
	{X: 68, Y: 37}, {X: 83, Y: 36}, {X: 98, Y: 37}, {X: 114, Y: 36},
	// Left border
	{X: 0, Y: 5}, {X: 1, Y: 10}, {X: 0, Y: 16}, {X: 1, Y: 22},
	{X: 0, Y: 28}, {X: 1, Y: 33},
	// Right border
	{X: 128, Y: 4}, {X: 129, Y: 9}, {X: 128, Y: 15}, {X: 129, Y: 21},
	{X: 128, Y: 27}, {X: 129, Y: 32},

	// Left forest framing the camp clearing (x≤12 column)
	{X: 11, Y: 8}, {X: 12, Y: 11}, {X: 10, Y: 14}, {X: 11, Y: 17},
	{X: 9, Y: 20}, {X: 10, Y: 23}, {X: 8, Y: 26},
	// Right of camp
	{X: 29, Y: 8}, {X: 30, Y: 11}, {X: 31, Y: 14}, {X: 29, Y: 17},
	// Above camp
	{X: 15, Y: 6}, {X: 20, Y: 5}, {X: 25, Y: 6},
	// Below camp, flanking path entrance
	{X: 14, Y: 21}, {X: 27, Y: 21},

	// === PATH BORDERS ===
	// Trees above the path corridor (y=13-14), marking the northern edge
	{X: 35, Y: 13}, {X: 50, Y: 13}, {X: 65, Y: 14}, {X: 80, Y: 13}, {X: 92, Y: 14},
	// Trees below the path corridor (y=21-22), marking the southern edge
	{X: 35, Y: 22}, {X: 50, Y: 21}, {X: 65, Y: 22}, {X: 78, Y: 21}, {X: 92, Y: 22},

	// === OFF-PATH FOREST (above path, y<14) ===
	{X: 40, Y: 9}, {X: 45, Y: 11}, {X: 47, Y: 8}, {X: 55, Y: 10},
	{X: 60, Y: 7}, {X: 62, Y: 11}, {X: 70, Y: 9}, {X: 75, Y: 7},
	{X: 82, Y: 10}, {X: 88, Y: 8},

	// === OFF-PATH FOREST (below path, y>21) ===
	{X: 38, Y: 25}, {X: 45, Y: 24}, {X: 52, Y: 27}, {X: 58, Y: 25},
	{X: 65, Y: 28}, {X: 72, Y: 26}, {X: 80, Y: 30}, {X: 85, Y: 25},

	// === ROCKY DUNGEON ZONE (render as # due to stoneRadius) ===
	{X: 94, Y: 19}, {X: 96, Y: 21}, {X: 98, Y: 19},
	{X: 100, Y: 24}, {X: 102, Y: 27}, {X: 101, Y: 30}, {X: 103, Y: 22},
	{X: 95, Y: 31}, {X: 97, Y: 34},
	{X: 108, Y: 21}, {X: 110, Y: 24}, {X: 109, Y: 27}, {X: 111, Y: 19},
	{X: 107, Y: 31}, {X: 109, Y: 33}, {X: 106, Y: 34},
	{X: 114, Y: 24}, {X: 115, Y: 28}, {X: 114, Y: 31},
	{X: 118, Y: 22}, {X: 120, Y: 26}, {X: 119, Y: 30},
}

func buildOverworldMap() rl.Grid {
	g := rl.NewGrid(overworldW, overworldH)
	sz := g.Size()
	for y := 0; y < sz.Y; y++ {
		for x := 0; x < sz.X; x++ {
			g.Set(gruid.Point{X: x, Y: y}, constants.Ground)
		}
	}
	for _, p := range overworldTrees {
		if g.Contains(p) {
			g.Set(p, constants.Wall)
		}
	}
	g.Set(overworldDungeonPos, constants.DungeonEntrance)
	return g
}

func (m *Game) initializeOverworld() {
	if m.Rand == nil {
		m.Rand = rand.New(rand.NewPCG(rand.Uint64(), rand.Uint64()))
	}

	if m.OverworldMapgd.Size() == (gruid.Point{}) {
		m.OverworldMapgd = buildOverworldMap()
	}

	m.Mapgd = m.OverworldMapgd
	m.Pr = paths.NewPathRange(m.Mapgd.Range())

	m.Monsters = nil
	m.MonsterPositions = make(map[gruid.Point]*Monster)
	m.FloorItems = make(map[gruid.Point]*Item)

	m.initializeOverworldNPCs()
	m.NPCs = m.OverworldNPCs
	m.NPCPositions = m.OverworldNPCPositions

	spawn := overworldSpawnPos
	if m.Meta != nil && m.Meta.InOverworld && m.Mapgd.Contains(m.Meta.OverworldPlayerPos) {
		spawn = m.Meta.OverworldPlayerPos
	}

	fov := rl.NewFOV(m.Mapgd.Range())
	m.Fov = fov
	if m.Player == nil {
		m.Player = NewPlayer(spawn, fov)
	} else {
		m.Player.Fov = fov
		m.Player.Dead = false
		m.Player.KilledBy = ""
		m.Player.Pos = spawn
		m.Player.HP = m.Player.MaxHP
		if m.Player.MaxMana > 0 {
			m.Player.Mana = m.Player.MaxMana
		}
	}

	m.updateCamera()
}

// initializeOverworldNPCs builds the NPC list from current meta state,
// placing a party member @ for every unlocked class except the active one.
func (m *Game) initializeOverworldNPCs() {
	m.OverworldNPCs = nil
	m.OverworldNPCPositions = make(map[gruid.Point]*NPC)

	if m.Meta == nil || m.Player == nil {
		return
	}

	activeClass := m.Player.Class
	for _, class := range m.Meta.UnlockedClasses {
		if class == activeClass {
			continue
		}
		pos, ok := overworldPartyPositions[class]
		if !ok {
			continue
		}
		npc := &NPC{
			Pos:   pos,
			Type:  NPCPartyMember,
			Class: class,
			Glyph: '@',
			Name:  string(class),
		}
		m.OverworldNPCs = append(m.OverworldNPCs, npc)
		m.OverworldNPCPositions[pos] = npc
	}

	sage := &NPC{
		Pos:   overworldSagePos,
		Type:  NPCSage,
		Glyph: 'S',
		Name:  "Sage",
	}
	m.OverworldNPCs = append(m.OverworldNPCs, sage)
	m.OverworldNPCPositions[overworldSagePos] = sage

	stash := &NPC{
		Pos:   overworldStashPos,
		Type:  NPCStash,
		Glyph: '[',
		Name:  "Stash",
	}
	m.OverworldNPCs = append(m.OverworldNPCs, stash)
	m.OverworldNPCPositions[overworldStashPos] = stash
}

func (m *Game) enterOverworld() {
	m.stopAuto()
	m.Path = nil
	m.Inv.Open = false
	m.Target.Active = false
	m.Target.SpellMenuOpen = false
	m.CharScreen = false
	m.Shop.Open = false
	m.Pause.Open = false
	m.PromptTransition = false
	m.PromptEnterDungeon = false
	m.ClassSwitchPrompt = false
	m.DirtyRun = false

	m.initializeOverworld()
	m.Mode = GameModeOverworld

	if m.Meta != nil {
		m.Meta.InOverworld = true
		m.Meta.OverworldPlayerPos = m.Player.Pos
		if !m.Meta.HasSeenOverworldTip {
			m.Meta.HasSeenOverworldTip = true
			m.AddMessage("You have arrived at the dungeon camp.")
			m.AddMessage("Walk east to the [ > ] entrance to start a run.")
			m.AddMessage("Approach [ @ ] party members to switch hero, [ S ] Sage for upgrades.")
			m.AddMessage("[i] inventory  [c] character  [Esc] menu")
		}
		SaveMeta(m.Meta)
	}
}

func (m *Game) startDungeonRun() {
	if m.Meta != nil {
		m.Meta.InOverworld = false
		m.Meta.OverworldPlayerPos = m.Player.Pos
		SaveMeta(m.Meta)
	}

	m.MonstersKilled = 0
	m.EchosThisRun = 0
	m.RunEnded = false
	m.Floor = 1
	m.FloorCache = make(map[int]*FloorState)
	m.StairLinks = make(map[StairEndpoint]StairEndpoint)
	m.EntryStair = constants.Ground
	m.EntryPos = gruid.Point{}
	m.UseEntryPos = false
	m.PromptTransition = false
	m.PromptEnterDungeon = false
	m.PromptDelta = 0
	m.PromptStairPos = gruid.Point{}
	m.Inv = InventoryUI{}
	m.Pause = PauseUI{}
	m.Target = TargetUI{}
	m.CharScreen = false
	m.Shop = ShopUI{}
	m.ClassSwitchPrompt = false
	m.DirtyRun = false
	m.LogPanel = NewLogPanel()

	if m.Player != nil {
		m.Player.HP = m.Player.MaxHP
		m.Player.Dead = false
		m.Player.KilledBy = ""
		if m.Player.MaxMana > 0 {
			m.Player.Mana = m.Player.MaxMana
		}
	}

	m.Mode = GameModePlaying
	m.initializeFloor(true)
	m.applyMetaUpgrades()
	m.AddMessage("You descend into the dungeon...")
}

// isStoneZone reports whether a map point should render as rocky stone
// rather than a forest tree (based on proximity to the dungeon entrance).
func isStoneZone(p gruid.Point) bool {
	return utils.Distance(p, overworldDungeonPos) <= stoneRadius
}
