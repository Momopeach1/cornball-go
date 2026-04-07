package models

import (
	"codeberg.org/anaseto/gruid"
	"codeberg.org/anaseto/gruid/rl"
	"github.com/Momopeach1/cornball-go/game/constants"
	"github.com/Momopeach1/cornball-go/game/utils"
)

type Player struct {
	Pos       gruid.Point
	Fov       *rl.FOV
	HP        int
	MaxHP     int
	Atk       int
	Def       int
	Level     int
	XP        int
	NextXP    int
	Dead      bool                // whether the player has died
	KilledBy  string              // name of the entity that killed the player
	Inventory []*Item             // bag items (not currently equipped)
	Equipment map[EquipSlot]*Item // worn items, keyed by slot
	Gold      int                 // accumulated gold
}

// NewPlayer creates a new player with default stats.
func NewPlayer(pos gruid.Point, fov *rl.FOV) *Player {
	return &Player{
		Pos:       pos,
		Fov:       fov,
		HP:        20,
		MaxHP:     20,
		Atk:       5,
		Def:       1,
		Level:     1,
		XP:        0,
		NextXP:    10,
		Dead:      false,
		KilledBy:  "",
		Equipment: make(map[EquipSlot]*Item),
	}
}

// Rest recovers HP based on the player's Def stat and advances the monster turn.
// Recovery amount: 1 + Def, capped at MaxHP.
func (p *Player) Rest(game *Game) {
	if p.HP >= p.MaxHP {
		game.AddMessage("You wait for a moment.")
		game.UpdateMonsters()
		return
	}
	recover := 1 + p.Def
	p.HP = min(p.HP+recover, p.MaxHP)
	game.AddMessage("You rest and recover %d HP. (HP: %d/%d)", recover, p.HP, p.MaxHP)
	game.UpdateMonsters()
}

func (p *Player) MovePlayer(to gruid.Point, game *Game) {
	// Check for monster at target position - trigger combat instead of moving
	if mon, exists := game.MonsterPositions[to]; exists {
		p.Attack(mon, game)
		return
	}

	// Shift FOV range to center on new position
	rg := gruid.NewRange(-constants.MaxLOS, -constants.MaxLOS, constants.MaxLOS+1, constants.MaxLOS+1)
	p.Fov.SetRange(rg.Add(to).Intersect(game.Mapgd.Range()))
	p.Pos = to

	// Update explored cells based on new FOV
	for _, fp := range p.Fov.SSCVisionMap(p.Pos, constants.MaxLOS, game.passable, false) {
		if utils.Distance(fp, p.Pos) > constants.MaxLOS {
			continue
		}
		c := game.Mapgd.At(fp)
		if !utils.Explored(c) {
			game.Mapgd.Set(fp, c|constants.Explored)
		}
	}

	if item, ok := game.FloorItems[to]; ok {
		game.AddMessage("There is a %s here. (g to pick up)", item.Name)
	}

	stair := game.stairAt(to)
	if stair == constants.StairsDown || stair == constants.StairsUp {
		game.promptStairTransition(stair, to)
		return
	}

	game.UpdateMonsters()
}

func (p *Player) Attack(mon *Monster, game *Game) {
	damageToMonster := max(0, p.Atk-mon.Def)
	mon.HP -= damageToMonster
	game.AddMessage("%s took %d damage! (HP: %d)", mon.Type, damageToMonster, mon.HP)
	if mon.HP <= 0 {
		p.AwardXP(mon.Xp, game)
		game.dropLoot(mon)
		game.removeMonster(mon)
		return
	}

	// Monster retaliates
	damageToPlayer := max(0, mon.Atk-p.Def)
	p.HP -= damageToPlayer
	game.AddMessage("You took %d damage! (HP: %d)", damageToPlayer, p.HP)
	if p.HP <= 0 {
		game.AddMessage("You have been slain by the %s!", mon.Type)
		p.Dead = true
		p.KilledBy = mon.Type
	}
}

// AwardXP adds experience to the player and triggers level-ups if needed.
func (p *Player) AwardXP(xp int, game *Game) {
	p.XP += xp
	game.AddMessage("You gain %d XP.", xp)
	for p.XP >= p.NextXP {
		p.LevelUp(game)
	}
}

// LevelUp increases player stats and resets XP for the next level.
func (p *Player) LevelUp(game *Game) {
	p.Level++
	p.XP -= p.NextXP
	p.MaxHP += 3
	p.HP = min(p.HP+3, p.MaxHP)
	p.Atk++
	p.Def++
	p.NextXP += 5
	game.AddMessage("Level up! (Lv:%d) +3 MaxHP +1 Atk +1 Def", p.Level)
}

// PickUp takes the item at the player's current tile.
func (p *Player) PickUp(game *Game) {
	item, ok := game.FloorItems[p.Pos]
	if !ok {
		game.AddMessage("There is nothing here to pick up.")
		return
	}
	if item.GoldValue > 0 {
		p.Gold += item.GoldValue
		delete(game.FloorItems, p.Pos)
		game.AddMessage("You pick up %d gold. (Total: %d g)", item.GoldValue, p.Gold)
		game.UpdateMonsters()
		return
	}
	p.Inventory = append(p.Inventory, item)
	delete(game.FloorItems, p.Pos)
	game.AddMessage("You pick up a %s.", item.Name)
	game.UpdateMonsters()
}

// inventoryEntry pairs an item with whether it is currently equipped.
// The combined list (equipped first, then bag) is the canonical display/action order.
type inventoryEntry struct {
	item     *Item
	equipped bool
}

// inventoryEntries returns equipped items (in Weapon→Armor→Ring order) then bag items.
func (p *Player) inventoryEntries() []inventoryEntry {
	var entries []inventoryEntry
	for _, slot := range []EquipSlot{SlotWeapon, SlotArmor, SlotRing} {
		if item, ok := p.Equipment[slot]; ok {
			entries = append(entries, inventoryEntry{item: item, equipped: true})
		}
	}
	for _, item := range p.Inventory {
		entries = append(entries, inventoryEntry{item: item, equipped: false})
	}
	return entries
}

// UseItem dispatches the action for entry idx in the combined inventory list.
func (p *Player) UseItem(idx int, game *Game) {
	entries := p.inventoryEntries()
	if idx < 0 || idx >= len(entries) {
		return
	}
	e := entries[idx]
	if e.equipped {
		p.unequip(e.item.EquipStats.Slot, game)
		return
	}
	// Find the bag index for this item pointer.
	invIdx := -1
	for i, it := range p.Inventory {
		if it == e.item {
			invIdx = i
			break
		}
	}
	if invIdx < 0 {
		return
	}
	if e.item.EquipStats != nil {
		p.equip(e.item, invIdx, game)
		return
	}
	if e.item.UseEffect != nil {
		p.consume(e.item, invIdx, game)
		return
	}
	if e.item.QuestData != nil {
		game.AddMessage("The %s is a quest item and cannot be used that way.", e.item.Name)
	}
}

// equip moves item from inventory slot invIdx into its equipment slot.
// The old occupant (if any) is returned to the bag.
func (p *Player) equip(item *Item, invIdx int, game *Game) {
	slot := item.EquipStats.Slot
	if old, worn := p.Equipment[slot]; worn {
		p.Atk -= old.EquipStats.AtkBonus
		p.Def -= old.EquipStats.DefBonus
		p.MaxHP -= old.EquipStats.MaxHPBonus
		p.HP = min(p.HP, p.MaxHP)
		p.Inventory = append(p.Inventory, old)
		game.AddMessage("You unequip the %s.", old.Name)
	}
	p.Equipment[slot] = item
	p.Atk += item.EquipStats.AtkBonus
	p.Def += item.EquipStats.DefBonus
	p.MaxHP += item.EquipStats.MaxHPBonus
	p.HP = min(p.HP+item.EquipStats.MaxHPBonus, p.MaxHP)
	p.Inventory = append(p.Inventory[:invIdx], p.Inventory[invIdx+1:]...)
	game.AddMessage("You equip the %s. (%s)", item.Name, item.Description())
	game.ShowInventory = false
	game.UpdateMonsters()
}

// unequip removes the item in slot and places it back in the bag.
func (p *Player) unequip(slot EquipSlot, game *Game) {
	item, ok := p.Equipment[slot]
	if !ok {
		return
	}
	delete(p.Equipment, slot)
	p.Atk -= item.EquipStats.AtkBonus
	p.Def -= item.EquipStats.DefBonus
	p.MaxHP -= item.EquipStats.MaxHPBonus
	p.HP = min(p.HP, p.MaxHP)
	p.Inventory = append(p.Inventory, item)
	game.AddMessage("You unequip the %s.", item.Name)
	game.UpdateMonsters()
}

// consume activates a UseEffect item and removes it from the bag.
func (p *Player) consume(item *Item, invIdx int, game *Game) {
	u := item.UseEffect
	// Guard: don't waste a pure-heal item when already at full HP.
	pureHeal := u.HealHP > 0 && u.AtkBonus == 0 && u.DefBonus == 0 && u.MaxHPBonus == 0 && !u.Teleport
	if pureHeal && p.HP >= p.MaxHP {
		game.AddMessage("You are already at full HP.")
		return
	}
	verb := "use"
	switch item.Glyph {
	case '!':
		verb = "drink"
	case '?':
		verb = "read"
	}
	if u.HealHP > 0 && p.HP < p.MaxHP {
		healed := min(u.HealHP, p.MaxHP-p.HP)
		p.HP += healed
		game.AddMessage("You %s the %s and recover %d HP. (HP: %d/%d)", verb, item.Name, healed, p.HP, p.MaxHP)
	}
	if u.AtkBonus > 0 {
		p.Atk += u.AtkBonus
		game.AddMessage("You %s the %s. Atk +%d!", verb, item.Name, u.AtkBonus)
	}
	if u.DefBonus > 0 {
		p.Def += u.DefBonus
		game.AddMessage("You %s the %s. Def +%d!", verb, item.Name, u.DefBonus)
	}
	if u.MaxHPBonus > 0 {
		p.MaxHP += u.MaxHPBonus
		p.HP += u.MaxHPBonus
		game.AddMessage("You %s the %s. Max HP +%d!", verb, item.Name, u.MaxHPBonus)
	}
	if u.Teleport {
		game.teleportPlayer()
		game.AddMessage("You %s the %s and vanish in a flash!", verb, item.Name)
	}
	p.Inventory = append(p.Inventory[:invIdx], p.Inventory[invIdx+1:]...)
	game.ShowInventory = false
	game.UpdateMonsters()
}
