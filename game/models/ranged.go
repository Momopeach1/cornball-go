package models

import (
	"math/rand/v2"

	"codeberg.org/anaseto/gruid"
	"github.com/Momopeach1/cornball-go/game/constants"
	"github.com/Momopeach1/cornball-go/game/utils"
)

// bresenhamLine returns every point on the integer line from |from| (exclusive)
// to |to| (inclusive).
func bresenhamLine(from, to gruid.Point) []gruid.Point {
	var pts []gruid.Point
	dx := absInt(to.X - from.X)
	dy := absInt(to.Y - from.Y)
	sx, sy := 1, 1
	if from.X > to.X {
		sx = -1
	}
	if from.Y > to.Y {
		sy = -1
	}
	err := dx - dy
	x, y := from.X, from.Y
	for {
		if x == to.X && y == to.Y {
			pts = append(pts, gruid.Point{X: x, Y: y})
			break
		}
		e2 := 2 * err
		if e2 > -dy {
			err -= dy
			x += sx
		}
		if e2 < dx {
			err += dx
			y += sy
		}
		pts = append(pts, gruid.Point{X: x, Y: y})
	}
	return pts
}

func absInt(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

func clampInt(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func rangedHitChance(attackerPower, baseRangedAtk, targetDefense, dist int) int {
	base := 78
	hit := base + attackerPower*2 + baseRangedAtk*2 - targetDefense*4 - dist*3
	return clampInt(hit, 35, 95)
}

// rangedDamagePhys resolves a physical ranged hit (arrows/bolts).
func rangedDamagePhys(baseRangedAtk, attackerDEX, ammoBonus, targetPhysArmor int) int {
	return max(0, baseRangedAtk+attackerDEX/2+ammoBonus-targetPhysArmor)
}

// rangedDamageMagic resolves a magical ranged hit (spells).
func rangedDamageMagic(baseRangedAtk, attackerINT, targetMagicRes int) int {
	return max(0, baseRangedAtk+attackerINT/2-targetMagicRes)
}

// lineClear returns true when every tile between |from| and |to| (excluding
// |to| itself, which may hold the target monster) is not a wall.
func (m *Game) lineClear(from, to gruid.Point) bool {
	for _, p := range bresenhamLine(from, to) {
		if p == to {
			continue
		}
		if utils.Cell(m.Mapgd.At(p)) == constants.Wall {
			return false
		}
	}
	return true
}

// transparent reports whether a cell allows line of sight through it.
func (m *Game) transparent(p gruid.Point) bool {
	return utils.Cell(m.Mapgd.At(p)) != constants.Wall
}

// visibleMonsters returns all monsters currently within the player's FOV and
// MaxLOS range, sorted nearest-first.
func (m *Game) visibleMonsters() []*Monster {
	var out []*Monster
	for _, mon := range m.Monsters {
		if m.Fov.Visible(mon.Pos) && utils.Distance(mon.Pos, m.Player.Pos) <= constants.MaxLOS {
			out = append(out, mon)
		}
	}
	// insertion sort by distance (list is typically small)
	for i := 1; i < len(out); i++ {
		for j := i; j > 0 && utils.Distance(out[j].Pos, m.Player.Pos) < utils.Distance(out[j-1].Pos, m.Player.Pos); j-- {
			out[j], out[j-1] = out[j-1], out[j]
		}
	}
	return out
}

// nearestMonster returns the nearest visible monster, or nil if there are none.
func (m *Game) nearestMonster() *Monster {
	vis := m.visibleMonsters()
	if len(vis) == 0 {
		return nil
	}
	return vis[0]
}

// EnterTargetMode activates targeting mode, auto-snapping the cursor to the
// nearest visible enemy (or the player's tile if none are visible).
func (m *Game) EnterTargetMode() {
	if nearest := m.nearestMonster(); nearest != nil {
		m.Target.Cursor = nearest.Pos
	} else {
		m.Target.Cursor = m.Player.Pos
	}
	m.Target.Active = true
	m.AddMessage("Targeting - hjkl/arrows: move  Tab: cycle  Enter: fire  Esc: cancel")
}

// CycleTarget advances the target cursor through visible monsters in
// nearest-first order, wrapping around.
func (m *Game) CycleTarget() {
	vis := m.visibleMonsters()
	if len(vis) == 0 {
		return
	}
	for i, mon := range vis {
		if mon.Pos == m.Target.Cursor {
			m.Target.Cursor = vis[(i+1)%len(vis)].Pos
			return
		}
	}
	// cursor was not on a monster — snap to nearest
	m.Target.Cursor = vis[0].Pos
}

// rangedWeapon returns the ranged weapon in the player's MainHand slot, if any.
func (p *Player) rangedWeapon() (*Item, bool) {
	mh, ok := p.Equipment[SlotMainHand]
	if !ok || mh.EquipStats == nil || mh.RangedStats == nil {
		return nil, false
	}
	return mh, true
}

func (p *Player) consumeShotResource(game *Game, weapon *Item) bool {
	r := weapon.RangedStats
	switch r.AmmoSource {
	case AmmoInfinite:
		return true
	case AmmoFromCharges:
		if r.Charges <= 0 {
			game.AddMessage("Your %s has no charges left.", weapon.Name)
			return false
		}
		r.Charges--
		if r.Charges == 0 {
			game.AddMessage("Your %s is out of charges.", weapon.Name)
		}
		return true
	case AmmoFromSlot:
		ammo, ok := p.Equipment[SlotAmmo]
		if !ok || ammo.AmmoStats == nil {
			game.AddMessage("You need compatible ammo equipped in the Ammo slot.")
			return false
		}
		if ammo.AmmoStats.ProjectileKind != r.ProjectileKind {
			game.AddMessage("Your equipped ammo is incompatible with %s.", weapon.Name)
			return false
		}
		if ammo.AmmoStats.Quantity <= 0 {
			game.AddMessage("You are out of ammo.")
			return false
		}
		ammo.AmmoStats.Quantity--
		if ammo.AmmoStats.Quantity == 0 {
			_ = p.unequipStats(SlotAmmo)
			game.AddMessage("You used your last %s.", ammo.Name)
		}
		return true
	}
	return false
}

func (p *Player) rangedHitChance(mon *Monster, dist int, weapon *Item) int {
	r := weapon.RangedStats
	if r.ProjectileKind == ProjectileSpell {
		return rangedHitChance(p.INT, r.BaseRangedAtk, mon.MagicRes, dist)
	}
	return rangedHitChance(p.DEX, r.BaseRangedAtk, mon.PhysArmor, dist)
}

func (p *Player) rangedDamage(mon *Monster, weapon *Item) int {
	r := weapon.RangedStats
	if r.ProjectileKind == ProjectileSpell {
		return rangedDamageMagic(r.BaseRangedAtk, p.INT, mon.MagicRes)
	}
	ammoBonus := 0
	if r.AmmoSource == AmmoFromSlot {
		if ammo, ok := p.Equipment[SlotAmmo]; ok && ammo.AmmoStats != nil && ammo.AmmoStats.ProjectileKind == r.ProjectileKind {
			ammoBonus = ammo.AmmoStats.DamageBonus
		}
	}
	return rangedDamagePhys(r.BaseRangedAtk, p.DEX, ammoBonus, mon.PhysArmor)
}

func (g *Game) rollPercent() int {
	if g.Rand != nil {
		return int(g.Rand.IntN(100))
	}
	return rand.IntN(100)
}

// FireRanged resolves a ranged attack at the current TargetCursor.
// Damage routes through rangedDamagePhys or rangedDamageMagic based on ProjectileKind.
func (p *Player) FireRanged(game *Game) {
	to := game.Target.Cursor
	weapon, ok := p.rangedWeapon()
	if !ok {
		game.AddMessage("You have no ranged weapon equipped.")
		game.Target.Active = false
		return
	}
	r := weapon.RangedStats

	if to == p.Pos {
		game.AddMessage("You lower your bow.")
		game.Target.Active = false
		return
	}
	if !game.Mapgd.Contains(to) {
		game.AddMessage("That target is out of bounds.")
		return
	}
	dist := utils.Distance(to, p.Pos)
	if !game.Fov.Visible(to) || dist > constants.MaxLOS {
		game.AddMessage("You cannot target what you cannot see.")
		return
	}
	if dist > r.MaxRange {
		game.AddMessage("Target is out of range for your %s.", weapon.Name)
		return
	}

	if !game.lineClear(p.Pos, to) {
		game.AddMessage("Your shot is blocked by the terrain.")
		return
	}
	if !p.consumeShotResource(game, weapon) {
		return
	}

	game.Target.Active = false

	mon, exists := game.MonsterPositions[to]
	if !exists {
		game.AddMessage("Your arrow flies into the darkness.")
		game.UpdateMonsters()
		return
	}

	hitChance := p.rangedHitChance(mon, dist, weapon)
	if game.rollPercent() >= hitChance {
		game.AddMessage("Your shot misses the %s. (%d%% hit)", mon.Type, hitChance)
		game.UpdateMonsters()
		return
	}

	dmg := p.rangedDamage(mon, weapon)
	mon.HP -= dmg
	game.AddMessage("You fire your %s at the %s for %d damage! (HP: %d)", weapon.Name, mon.Type, dmg, mon.HP)
	if mon.HP <= 0 {
		p.AwardXP(mon.Xp, game)
		game.dropLoot(mon)
		game.removeMonster(mon)
		game.UpdateMonsters()
		return
	}
	game.UpdateMonsters()
}
