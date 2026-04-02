// filepath: game/models/monster.go
package models

import (
	"codeberg.org/anaseto/gruid"
	"codeberg.org/anaseto/gruid/rl"
	"github.com/Momopeach1/cornball-go/game/constants"
	"github.com/Momopeach1/cornball-go/game/utils"
)

type Monster struct {
	Pos         gruid.Point
	LastSeenPos gruid.Point // New: Last position where this monster was visible
	Seen        bool        // New: Whether the monster has been seen by the player
	Type        string      // e.g., "goblin"
	Color       gruid.Color
	Xp          int      // Experience points awarded when defeated
	LootTable   []string // Possible loot drops
	HP          int      // Health
	Atk         int      // Attack power
	Def         int      // Defense
}

// NewMonster creates a monster at provided position
func NewMonster(pos gruid.Point, mapgd rl.Grid) *Monster {
	// For simplicity, we create a goblin with fixed stats
	return &Monster{
		Pos:         pos,
		LastSeenPos: pos,
		Type:        "Goblin",
		HP:          10,
		Atk:         3,
		Def:         1,
		Xp:          2,
		LootTable:   []string{"Gold Coin", "Health Potion"},
	}
}

// Update handles the monster's AI and movement.
func (m *Monster) Update(game *Game) {
	// Simple AI: If close to player, move toward them; else, random move
	if utils.Distance(m.Pos, game.Player.Pos) <= 5 { // Hunt range (adjust as needed)
		m.moveTowardPlayer(game)
	} else {
		m.randomMove(game)
	}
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
	game.AddMessage("The %s attacks you for %d damage! (HP: %d/%d)", m.Type, damage, player.HP, player.MaxHP)
	if player.HP <= 0 {
		game.AddMessage("You have been slain by the %s!", m.Type)
		game.Dead = true
		game.KilledBy = m.Type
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
