package game

import (
	"math/rand"

	"codeberg.org/anaseto/gruid"
)

// Monster represents an enemy in the game
type Monster struct {
	*Entity
	AI AIBehavior
}

// AIBehavior defines how a monster behaves
type AIBehavior int

const (
	AIWander AIBehavior = iota
	AIHunt
)

// MonsterType defines different monster types
type MonsterType int

const (
	MonsterGoblin MonsterType = iota
	MonsterOrc
	MonsterDragon
)

var monsterStats = map[MonsterType]struct {
	rune    rune
	hp      int
	attack  int
	defense int
}{
	MonsterGoblin: {rune: 'g', hp: 10, attack: 3, defense: 0},
	MonsterOrc:    {rune: 'o', hp: 25, attack: 8, defense: 1},
	MonsterDragon: {rune: 'D', hp: 80, attack: 15, defense: 3},
}

// NewMonster creates a new monster
func NewMonster(id int, monsterType MonsterType, pos gruid.Point) *Monster {
	stats := monsterStats[monsterType]
	entity := NewEntity(id, EntityMonster, pos, stats.rune, stats.hp, stats.attack, stats.defense)
	return &Monster{
		Entity: entity,
		AI:     AIWander,
	}
}

// Update handles monster AI each turn
func (m *Monster) Update(playerPos gruid.Point) gruid.Point {
	// Simple AI: if player is close, hunt; otherwise wander
	distance := manhattanDistance(m.Position, playerPos)

	if distance < 8 {
		m.AI = AIHunt
		return m.moveToward(playerPos)
	}

	m.AI = AIWander
	return m.moveRandom()
}

// moveToward moves the monster toward a target
func (m *Monster) moveToward(target gruid.Point) gruid.Point {
	newPos := m.Position

	if m.Position.X < target.X {
		newPos.X++
	} else if m.Position.X > target.X {
		newPos.X--
	}

	if m.Position.Y < target.Y {
		newPos.Y++
	} else if m.Position.Y > target.Y {
		newPos.Y--
	}

	m.Position = newPos
	return newPos
}

// moveRandom moves the monster in a random direction
func (m *Monster) moveRandom() gruid.Point {
	directions := []gruid.Point{
		{X: 0, Y: -1}, // up
		{X: 0, Y: 1},  // down
		{X: -1, Y: 0}, // left
		{X: 1, Y: 0},  // right
	}

	dir := directions[rand.Intn(len(directions))]
	m.Position.X += dir.X
	m.Position.Y += dir.Y

	return m.Position
}

// manhattanDistance calculates the Manhattan distance between two points
func manhattanDistance(a, b gruid.Point) int {
	dx := a.X - b.X
	dy := a.Y - b.Y
	if dx < 0 {
		dx = -dx
	}
	if dy < 0 {
		dy = -dy
	}
	return dx + dy
}
