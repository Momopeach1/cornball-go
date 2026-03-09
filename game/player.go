package game

import "codeberg.org/anaseto/gruid"

// Player represents the player character
type Player struct {
	*Entity
	Inventory  []Item
	Level      int
	Experience int
}

// Item represents an inventory item
type Item struct {
	Name     string
	Rune     rune
	Quantity int
}

// NewPlayer creates a new player
func NewPlayer(id int, pos gruid.Point) *Player {
	return &Player{
		Entity:     NewEntity(id, EntityPlayer, pos, '@', 100, 10, 2),
		Inventory:  make([]Item, 0),
		Level:      1,
		Experience: 0,
	}
}

// CalculateAttack performs an attack action
func (p *Player) CalculateAttack() int {
	// Basic attack damage with some variance
	baseDamage := p.AttackPow + (p.AttackPow / 4)
	return baseDamage
}

// GainExperience adds experience to the player
func (p *Player) GainExperience(amount int) {
	p.Experience += amount
	// Level up every 100 XP
	if p.Experience >= p.Level*100 {
		p.LevelUp()
	}
}

// LevelUp increases player level and stats
func (p *Player) LevelUp() {
	p.Level++
	p.MaxHP += 20
	p.HP = p.MaxHP
	p.AttackPow += 3
	p.DefensePw += 1
}
