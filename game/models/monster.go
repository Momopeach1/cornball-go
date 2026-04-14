// filepath: game/models/monster.go
package models

import (
	"math/rand/v2"

	"codeberg.org/anaseto/gruid"
	"github.com/Momopeach1/cornball-go/game/constants"
	"github.com/Momopeach1/cornball-go/game/utils"
)

// MonsterDef defines the template for a monster type.
type MonsterDef struct {
	Name      string
	Glyph     rune
	Color     gruid.Color
	HP        int
	Atk       int
	Def       int
	Xp        int
	Ranged    *RangedStats
	LootTable []string
}

// Predefined monster types with scaling difficulty.
var (
	GoblinDef = MonsterDef{
		Name:      "Goblin",
		Glyph:     'g',
		Color:     constants.ColorLOS,
		HP:        10,
		Atk:       3,
		Def:       1,
		Xp:        2,
		LootTable: []string{"Gold Coin", "Health Potion", "Dagger", "Arrow Bundle"},
	}
	OrcDef = MonsterDef{
		Name:      "Orc",
		Glyph:     'O',
		Color:     constants.ColorPlayer,
		HP:        15,
		Atk:       5,
		Def:       2,
		Xp:        5,
		LootTable: []string{"Gold Pile", "Health Potion", "Iron Sword", "Leather Armor", "Scroll of Teleport", "Potion of Strength", "Shortbow", "Arrow Bundle"},
	}
	TrollDef = MonsterDef{
		Name:      "Troll",
		Glyph:     'T',
		Color:     constants.ColorLOS,
		HP:        25,
		Atk:       7,
		Def:       3,
		Xp:        10,
		LootTable: []string{"Gold Pile", "Greater Health Potion", "Chain Mail", "Scroll of Protection", "Potion of Fortitude", "Ring of Vitality", "Longbow", "Wand of Sparks", "Arrow Bundle"},
	}
	GoblinArcherDef = MonsterDef{
		Name:  "Goblin Archer",
		Glyph: 'a',
		Color: constants.ColorRanged,
		HP:    8,
		Atk:   3,
		Def:   1,
		Xp:    4,
		Ranged: &RangedStats{
			MaxRange:       7,
			ProjectileKind: ProjectileArrow,
			AmmoSource:     AmmoInfinite,
			BaseRangedAtk:  2,
		},
		LootTable: []string{"Gold Coin", "Arrow Bundle", "Barbed Arrows", "Shortbow", "Health Potion"},
	}
	OrcShamanDef = MonsterDef{
		Name:  "Orc Shaman",
		Glyph: 'S',
		Color: constants.ColorRanged,
		HP:    14,
		Atk:   4,
		Def:   2,
		Xp:    8,
		Ranged: &RangedStats{
			MaxRange:       8,
			ProjectileKind: ProjectileSpell,
			AmmoSource:     AmmoInfinite,
			BaseRangedAtk:  3,
		},
		LootTable: []string{"Gold Pile", "Wand of Sparks", "Potion of Fortitude", "Scroll of Protection", "Barbed Arrows"},
	}
)

type Monster struct {
	Pos         gruid.Point
	LastSeenPos gruid.Point // New: Last position where this monster was visible
	Seen        bool        // New: Whether the monster has been seen by the player
	Type        string      // e.g., "goblin"
	Glyph       rune
	Color       gruid.Color
	Xp          int      // Experience points awarded when defeated
	LootTable   []string // Possible loot drops
	HP          int      // Health
	Atk         int      // Attack power
	Def         int      // Defense
	Ranged      *RangedStats
}

// NewMonster creates a monster from a MonsterDef at a given position.
func NewMonster(pos gruid.Point, def MonsterDef) *Monster {
	var rs *RangedStats
	if def.Ranged != nil {
		clone := *def.Ranged
		rs = &clone
	}
	return &Monster{
		Pos:         pos,
		LastSeenPos: pos,
		Type:        def.Name,
		Glyph:       def.Glyph,
		Color:       def.Color,
		HP:          def.HP,
		Atk:         def.Atk,
		Def:         def.Def,
		Xp:          def.Xp,
		LootTable:   def.LootTable,
		Ranged:      rs,
	}
}

// NewGoblin creates a Goblin at the given position.
func NewGoblin(pos gruid.Point) *Monster {
	return NewMonster(pos, GoblinDef)
}

// NewOrc creates an Orc at the given position.
func NewOrc(pos gruid.Point) *Monster {
	return NewMonster(pos, OrcDef)
}

// NewGoblinArcher creates a Goblin Archer at the given position.
func NewGoblinArcher(pos gruid.Point) *Monster {
	return NewMonster(pos, GoblinArcherDef)
}

// NewOrcShaman creates an Orc Shaman at the given position.
func NewOrcShaman(pos gruid.Point) *Monster {
	return NewMonster(pos, OrcShamanDef)
}

// NewTroll creates a Troll at the given position.
func NewTroll(pos gruid.Point) *Monster {
	return NewMonster(pos, TrollDef)
}

// NewMonsterForFloor creates a random monster appropriate for the given floor depth.
// Deeper floors spawn harder monsters.
func NewMonsterForFloor(pos gruid.Point, floor int, rand *rand.Rand) *Monster {
	switch {
	case floor <= 2:
		// Floors 1-2: Goblins with occasional Goblin Archers
		if rand.Float64() < 0.2 {
			return NewGoblinArcher(pos)
		}
		return NewGoblin(pos)
	case floor <= 4:
		// Floors 3-4: Goblins, Goblin Archers, and Orcs
		roll := rand.Float64()
		if roll < 0.45 {
			return NewOrc(pos)
		} else if roll < 0.65 {
			return NewGoblinArcher(pos)
		}
		return NewGoblin(pos)
	default:
		// Floors 5+: include dedicated ranged casters/archers alongside melee types
		roll := rand.Float64()
		if roll < 0.25 {
			return NewTroll(pos)
		} else if roll < 0.5 {
			return NewOrc(pos)
		} else if roll < 0.7 {
			return NewGoblinArcher(pos)
		} else if roll < 0.85 {
			return NewOrcShaman(pos)
		}
		return NewGoblin(pos)
	}
}

// Update handles the monster's AI and movement.
func (m *Monster) Update(game *Game) {
	if m.tryRangedAttack(game) {
		return
	}

	// Simple AI: If close to player, move toward them; else, random move
	if utils.Distance(m.Pos, game.Player.Pos) <= 5 { // Hunt range (adjust as needed)
		m.moveTowardPlayer(game)
	} else {
		m.randomMove(game)
	}
}

func (m *Monster) canRangedAttack(game *Game) (int, bool) {
	if m.Ranged == nil {
		return 0, false
	}
	dist := utils.Distance(m.Pos, game.Player.Pos)
	if dist == 0 || dist > m.Ranged.MaxRange {
		return 0, false
	}
	if !game.lineClear(m.Pos, game.Player.Pos) {
		return 0, false
	}
	return dist, true
}

func (m *Monster) tryRangedAttack(game *Game) bool {
	dist, ok := m.canRangedAttack(game)
	if !ok {
		return false
	}
	hitChance := rangedHitChance(m.Atk, m.Ranged.BaseRangedAtk, game.Player.Def, dist)
	if game.rollPercent() >= hitChance {
		game.AddMessage("The %s's ranged attack misses you. (%d%% hit)", m.Type, hitChance)
		return true
	}
	dmg := rangedDamage(m.Ranged.BaseRangedAtk, m.Atk, 0, game.Player.Def)
	game.Player.HP -= dmg
	game.AddMessage("The %s hits you at range for %d damage!", m.Type, dmg)
	if game.Player.HP <= 0 {
		game.AddMessage("You have been slain by the %s!", m.Type)
		game.Player.Dead = true
		game.Player.KilledBy = m.Type
	}
	return true
}

// moveTowardPlayer moves the monster one step toward the player using pathfinding.
func (m *Monster) moveTowardPlayer(game *Game) {
	// Custom passable for monsters: allows moving into player's position for pathfinding
	monsterPassable := func(p gruid.Point) bool {
		unit := utils.Cell(game.Mapgd.At(p))
		if unit == constants.Wall {
			return false
		}
		_, occupied := game.MonsterPositions[p]
		if occupied {
			return false
		}
		// Allow player's position for monster pathfinding (but not for actual movement checks)
		return true // Player pos is passable here
	}

	path := game.Pr.JPSPath(nil, m.Pos, game.Player.Pos, monsterPassable, false)
	if len(path) > 1 {
		newPos := path[1] // Next step in path
		if newPos == game.Player.Pos {
			m.Attack(game.Player, game)
		} else if game.Mapgd.Contains(newPos) && game.passable(newPos) {
			game.updateMonsterPosition(m, newPos)
		}
	}
}

// Attack deals damage from this monster to the player.
func (m *Monster) Attack(player *Player, game *Game) {
	damage := max(0, m.Atk-player.Def)
	player.HP -= damage
	game.AddMessage("The %s attacks you for %d damage!", m.Type, damage)
	if player.HP <= 0 {
		game.AddMessage("You have been slain by the %s!", m.Type)
		player.Dead = true
		player.KilledBy = m.Type
	}
}

// randomMove moves the monster to a random adjacent passable position.
func (m *Monster) randomMove(game *Game) {
	directions := []gruid.Point{
		{X: 0, Y: 1},
		{X: 0, Y: -1},
		{X: 1, Y: 0},
		{X: -1, Y: 0},
	} // Up, down, right, left
	game.Rand.Shuffle(len(directions), func(i, j int) {
		directions[i], directions[j] = directions[j], directions[i]
	})
	for _, dir := range directions {
		newPos := m.Pos.Add(dir)
		if game.Mapgd.Contains(newPos) && game.passable(newPos) {
			game.updateMonsterPosition(m, newPos) // Update position via Game
			break
		}
	}
}

// UpdateMonsters handles monster actions by delegating to each monster.
func (m *Game) UpdateMonsters() {
	if m.Player.Dead {
		return
	}
	for _, mon := range m.Monsters {
		if m.Player.Dead {
			break
		}
		mon.Update(m)
		if m.Player.Dead {
			break
		}
	}
}

func (m *Game) updateMonsterPosition(mon *Monster, newPos gruid.Point) {
	delete(m.MonsterPositions, mon.Pos)
	mon.Pos = newPos
	m.MonsterPositions[newPos] = mon
}

func (g *Game) removeMonster(mon *Monster) {
	delete(g.MonsterPositions, mon.Pos)
	for i, m := range g.Monsters {
		if m == mon {
			g.Monsters = append(g.Monsters[:i], g.Monsters[i+1:]...)
			break
		}
	}
	g.MonstersKilled++
}

// dropLoot randomly drops one item from the monster's loot table onto the floor.
func (g *Game) dropLoot(mon *Monster) {
	if len(mon.LootTable) == 0 || g.Rand.Float64() >= 0.5 {
		return
	}
	// Don't stack: skip if something is already on this tile.
	if _, exists := g.FloorItems[mon.Pos]; exists {
		return
	}
	name := mon.LootTable[g.Rand.IntN(len(mon.LootTable))]
	item := NewItemByName(name, g.Rand)
	if item == nil {
		return
	}
	g.FloorItems[mon.Pos] = item
	g.AddMessage("The %s dropped a %s.", mon.Type, item.Name)
}
