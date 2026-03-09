package game

import "codeberg.org/anaseto/gruid"

// EntityType represents the type of entity
type EntityType int

const (
	EntityPlayer EntityType = iota
	EntityMonster
	EntityItem
)

// Entity represents a game entity (player, monster, item)
type Entity struct {
	ID        int
	Type      EntityType
	Position  gruid.Point
	Rune      rune
	Color     gruid.Color
	HP        int
	MaxHP     int
	AttackPow int
	DefensePw int
}

// NewEntity creates a new entity
func NewEntity(id int, entityType EntityType, pos gruid.Point, rune rune, hp int, attack int, defense int) *Entity {
	return &Entity{
		ID:        id,
		Type:      entityType,
		Position:  pos,
		Rune:      rune,
		Color:     gruid.ColorDefault,
		HP:        hp,
		MaxHP:     hp,
		AttackPow: attack,
		DefensePw: defense,
	}
}

// Move moves the entity to a new position
func (e *Entity) Move(pos gruid.Point) {
	e.Position = pos
}

// TakeDamage reduces HP
func (e *Entity) TakeDamage(damage int) int {
	actualDamage := max(1, damage-e.DefensePw)
	e.HP -= actualDamage
	return actualDamage
}

// IsAlive checks if entity is alive
func (e *Entity) IsAlive() bool {
	return e.HP > 0
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}
