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

func (m *Game) initializeFloor(preservePlayer bool) {
	// Reset all mutable state so re-initialization is safe and idempotent.
	m.Path = nil
	m.Move = AutoMove{}
	m.PromptTransition = false
	m.PromptDelta = 0
	if m.Floor == 0 {
		m.Floor = 1
	}
	if m.FloorCache == nil {
		m.FloorCache = make(map[int]*FloorState)
	}
	if m.Rand == nil {
		m.Rand = rand.New(rand.NewPCG(rand.Uint64(), rand.Uint64()))
	}
	oldPlayer := m.Player

	if state, ok := m.FloorCache[m.Floor]; ok {
		m.Mapgd = state.Mapgd
		m.Monsters = state.Monsters
		m.MonsterPositions = state.MonsterPositions
		m.FloorItems = state.FloorItems
		m.NPCs = state.NPCs
		m.NPCPositions = state.NPCPositions
		m.Pr = paths.NewPathRange(m.Mapgd.Range())

		fov := rl.NewFOV(gruid.NewRange(-constants.MaxLOS, -constants.MaxLOS, constants.MaxLOS+1, constants.MaxLOS+1))
		m.Fov = fov
		if preservePlayer && oldPlayer != nil {
			oldPlayer.Fov = fov
			oldPlayer.Dead = false
			oldPlayer.KilledBy = ""
			m.Player = oldPlayer
		} else {
			spawn := utils.FindRandomWalkablePosition(m.Mapgd, m.Rand)
			m.Player = NewPlayer(spawn, fov)
		}

		var spawn gruid.Point
		if m.UseEntryPos && m.Mapgd.Contains(m.EntryPos) {
			spawn = m.EntryPos
		} else {
			var found bool
			spawn, found = m.findStairPosition(m.EntryStair)
			if !found {
				spawn = utils.FindRandomWalkablePosition(m.Mapgd, m.Rand)
			}
		}
		m.placePlayer(spawn)
		m.updateCamera()
		m.EntryStair = constants.Ground
		m.UseEntryPos = false
		return
	}

	sz := m.Grid.Size()
	fmt.Printf("Grid size: %dx%d\n", sz.X, sz.Y)
	// Map extends past the visible screen area.
	m.Mapgd = rl.NewGrid(constants.MapWidth, constants.MapHeight)
	m.Pr = paths.NewPathRange(m.Mapgd.Range())
	wlk := NewWalker(m.Rand)
	mgen := rl.MapGen{Rand: m.Rand, Grid: m.Mapgd}
	m.MonsterPositions = make(map[gruid.Point]*Monster)
	m.Monsters = nil
	m.FloorItems = make(map[gruid.Point]*Item)
	m.NPCs = nil
	m.NPCPositions = make(map[gruid.Point]*NPC)
	if m.Rand.Float64() > 0.5 {
		mgen.RandomWalkCave(wlk, constants.Ground, 0.5, 1)
	} else {
		rules := []rl.CellularAutomataRule{
			{WCutoff1: 5, WCutoff2: 2, Reps: 4, WallsOutOfRange: true},
			{WCutoff1: 5, WCutoff2: 25, Reps: 3, WallsOutOfRange: true},
		}
		mgen.CellularAutomataCave(constants.Wall, constants.Ground, 0.40, rules)
	}

	spawn := utils.FindRandomWalkablePosition(m.Mapgd, m.Rand)
	fov := rl.NewFOV(gruid.NewRange(-constants.MaxLOS, -constants.MaxLOS, constants.MaxLOS+1, constants.MaxLOS+1))
	m.Fov = fov
	if preservePlayer && oldPlayer != nil {
		oldPlayer.Fov = fov
		oldPlayer.Dead = false
		oldPlayer.KilledBy = ""
		m.Player = oldPlayer
	} else {
		m.Player = NewPlayer(spawn, fov)
	}
	m.placePlayer(spawn)

	// Place the entry stair at spawn when coming from another floor.
	if m.EntryStair == constants.StairsDown || m.EntryStair == constants.StairsUp {
		m.Mapgd.Set(spawn, m.EntryStair)
	}

	// Place one up stair on floors deeper than 1 (unless spawn already has one).
	if m.Floor > 1 && m.EntryStair != constants.StairsUp {
		up := utils.FindRandomWalkablePosition(m.Mapgd, m.Rand)
		for up == spawn || utils.Cell(m.Mapgd.At(up)) == constants.StairsDown {
			up = utils.FindRandomWalkablePosition(m.Mapgd, m.Rand)
		}
		m.Mapgd.Set(up, constants.StairsUp)
	}

	// Place multiple down stairs per floor (more entrances to deeper floors).
	downCount := 3
	placedDown := 0
	if m.EntryStair == constants.StairsDown {
		placedDown = 1 // spawn tile already holds a down stair when arriving from below
	}
	for placedDown < downCount {
		dp := utils.FindRandomWalkablePosition(m.Mapgd, m.Rand)
		cell := utils.Cell(m.Mapgd.At(dp))
		if dp == spawn || cell == constants.StairsDown || cell == constants.StairsUp {
			continue
		}
		m.Mapgd.Set(dp, constants.StairsDown)
		placedDown++
	}

	// Add some monsters.
	for range constants.BaseMonsterCount {
		mp := utils.FindRandomWalkablePosition(m.Mapgd, m.Rand)
		for mp == m.Player.Pos || utils.Cell(m.Mapgd.At(mp)) == constants.StairsDown || utils.Cell(m.Mapgd.At(mp)) == constants.StairsUp {
			mp = utils.FindRandomWalkablePosition(m.Mapgd, m.Rand)
		}
		m.Monsters = append(m.Monsters, NewMonsterForFloor(mp, m.Floor, m.Rand))
		m.MonsterPositions[mp] = m.Monsters[len(m.Monsters)-1]
	}

	if m.Meta != nil {
		m.spawnMentors()
	}
	if m.Floor%3 == 0 {
		m.spawnMerchant()
	}
	m.cacheCurrentFloor()
	m.updateCamera()
	m.EntryStair = constants.Ground
	m.UseEntryPos = false
}

func (m *Game) spawnMentors() {
	type mentorRule struct {
		npcType  NPCType
		class    CharacterClass
		minFloor int
		maxFloor int
	}
	rules := []mentorRule{
		{NPCMentorPaladin, ClassPaladin, 4, 6},
		{NPCMentorShaman, ClassShaman, 7, 9},
	}
	for _, r := range rules {
		if m.Floor < r.minFloor || m.Floor > r.maxFloor {
			continue
		}
		if m.Meta.HasClass(r.class) {
			continue
		}
		pos := utils.FindRandomWalkablePosition(m.Mapgd, m.Rand)
		for pos == m.Player.Pos {
			pos = utils.FindRandomWalkablePosition(m.Mapgd, m.Rand)
		}
		npc := newMentor(pos, r.npcType)
		m.NPCs = append(m.NPCs, npc)
		m.NPCPositions[pos] = npc
	}
}

func (m *Game) spawnMerchant() {
	pos := utils.FindRandomWalkablePosition(m.Mapgd, m.Rand)
	for pos == m.Player.Pos {
		pos = utils.FindRandomWalkablePosition(m.Mapgd, m.Rand)
	}
	stock := generateMerchantStock(m.Floor, m.Rand)
	npc := &NPC{
		Pos:   pos,
		Type:  NPCMerchant,
		Glyph: '$',
		Name:  "Merchant",
		Stock: stock,
	}
	m.NPCs = append(m.NPCs, npc)
	m.NPCPositions[pos] = npc
}

func (m *Game) stairAt(p gruid.Point) rl.Cell {
	if !m.Mapgd.Contains(p) {
		return constants.Ground
	}
	return utils.Cell(m.Mapgd.At(p))
}

func (m *Game) descendFloor(from gruid.Point) {
	m.changeFloorViaStair(from, 1)
}

func (m *Game) ascendFloor(from gruid.Point) {
	if m.Floor <= 1 {
		m.PromptTransition = false
		m.PromptDelta = 0
		m.PromptStairPos = gruid.Point{}
		m.AddMessage("There is no floor above.")
		return
	}
	m.changeFloorViaStair(from, -1)
}

func (m *Game) changeFloorViaStair(from gruid.Point, delta int) {
	m.stopAuto()
	m.PromptTransition = false
	m.PromptDelta = 0
	m.PromptStairPos = gruid.Point{}
	m.cacheCurrentFloor()

	source := StairEndpoint{Floor: m.Floor, Pos: from}
	if m.StairLinks == nil {
		m.StairLinks = make(map[StairEndpoint]StairEndpoint)
	}

	if dest, ok := m.StairLinks[source]; ok {
		m.Floor = dest.Floor
		if delta > 0 {
			m.EntryStair = constants.StairsUp
			m.AddMessage("You descend to floor %d.", m.Floor)
		} else {
			m.EntryStair = constants.StairsDown
			m.AddMessage("You ascend to floor %d.", m.Floor)
		}
		m.EntryPos = dest.Pos
		m.UseEntryPos = true
		m.initializeFloor(true)
		return
	}

	m.Floor += delta
	if delta > 0 {
		m.EntryStair = constants.StairsUp
		m.AddMessage("You descend to floor %d.", m.Floor)
	} else {
		m.EntryStair = constants.StairsDown
		m.AddMessage("You ascend to floor %d.", m.Floor)
	}
	m.EntryPos = gruid.Point{}
	m.UseEntryPos = false
	m.initializeFloor(true)

	dest := StairEndpoint{Floor: m.Floor, Pos: m.Player.Pos}
	m.StairLinks[source] = dest
	m.StairLinks[dest] = source
}

func (m *Game) promptStairTransition(stair rl.Cell, pos gruid.Point) {
	switch stair {
	case constants.StairsDown:
		m.PromptTransition = true
		m.PromptDelta = 1
		m.PromptStairPos = pos
		m.stopAuto()
	case constants.StairsUp:
		if m.Floor <= 1 {
			return
		}
		m.PromptTransition = true
		m.PromptDelta = -1
		m.PromptStairPos = pos
		m.stopAuto()
	}
}

func (m *Game) cacheCurrentFloor() {
	if m.FloorCache == nil {
		m.FloorCache = make(map[int]*FloorState)
	}
	m.FloorCache[m.Floor] = &FloorState{
		Mapgd:            m.Mapgd,
		Monsters:         m.Monsters,
		MonsterPositions: m.MonsterPositions,
		FloorItems:       m.FloorItems,
		NPCs:             m.NPCs,
		NPCPositions:     m.NPCPositions,
	}
}

func (m *Game) findStairPosition(stair rl.Cell) (gruid.Point, bool) {
	if stair != constants.StairsDown && stair != constants.StairsUp {
		return gruid.Point{}, false
	}
	sz := m.Mapgd.Size()
	var candidates []gruid.Point
	for y := 0; y < sz.Y; y++ {
		for x := 0; x < sz.X; x++ {
			p := gruid.Point{X: x, Y: y}
			if utils.Cell(m.Mapgd.At(p)) == stair {
				candidates = append(candidates, p)
			}
		}
	}
	if len(candidates) == 0 {
		return gruid.Point{}, false
	}
	return candidates[m.Rand.IntN(len(candidates))], true
}

func (m *Game) placePlayer(p gruid.Point) {
	rg := gruid.NewRange(-constants.MaxLOS, -constants.MaxLOS, constants.MaxLOS+1, constants.MaxLOS+1)
	m.Player.Fov.SetRange(rg.Add(p).Intersect(m.Mapgd.Range()))
	m.Player.Pos = p
	for _, fp := range m.Player.Fov.SSCVisionMap(m.Player.Pos, constants.MaxLOS, m.passable, false) {
		if utils.Distance(fp, m.Player.Pos) > constants.MaxLOS {
			continue
		}
		c := m.Mapgd.At(fp)
		if !utils.Explored(c) {
			m.Mapgd.Set(fp, c|constants.Explored)
		}
	}
}

// teleportPlayer moves the player to a random walkable tile, updates FOV and camera.
func (m *Game) teleportPlayer() {
	p := m.Player
	newPos := utils.FindRandomWalkablePosition(m.Mapgd, m.Rand)
	for _, occupied := m.MonsterPositions[newPos]; occupied; _, occupied = m.MonsterPositions[newPos] {
		newPos = utils.FindRandomWalkablePosition(m.Mapgd, m.Rand)
	}
	rg := gruid.NewRange(-constants.MaxLOS, -constants.MaxLOS, constants.MaxLOS+1, constants.MaxLOS+1)
	p.Fov.SetRange(rg.Add(newPos).Intersect(m.Mapgd.Range()))
	p.Pos = newPos
	for _, fp := range p.Fov.SSCVisionMap(p.Pos, constants.MaxLOS, m.passable, false) {
		if utils.Distance(fp, p.Pos) > constants.MaxLOS {
			continue
		}
		c := m.Mapgd.At(fp)
		if !utils.Explored(c) {
			m.Mapgd.Set(fp, c|constants.Explored)
		}
	}
	m.updateCamera()
}
