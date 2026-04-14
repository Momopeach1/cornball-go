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

// ApplyCharacterProfile sets the player's initial stats and loadout from a
// character profile selected during character creation.
func (p *Player) ApplyCharacterProfile(profile CharacterProfile, game *Game) {
	profile = profile.ClampToGameLimits()

	p.MaxHP = profile.BaseHP
	p.HP = profile.BaseHP
	p.Atk = profile.BaseAtk
	p.Def = profile.BaseDef
	p.Level = 1
	p.XP = 0
	p.NextXP = 10
	p.Gold = 0
	p.Dead = false
	p.KilledBy = ""
	p.Equipment = make(map[EquipSlot]*Item)
	p.Inventory = nil

	for _, name := range profile.StartingItems {
		if len(p.Inventory) >= constants.MaxInventorySize {
			break
		}
		item := NewItemByName(name, game.Rand)
		if item != nil {
			p.Inventory = append(p.Inventory, item)
		}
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
		game.UpdateMonsters()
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

	game.UpdateMonsters()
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
	if len(p.Inventory) >= constants.MaxInventorySize {
		game.AddMessage("Your bag is full! (%d/%d)", len(p.Inventory), constants.MaxInventorySize)
		return
	}
	p.Inventory = append(p.Inventory, item)
	delete(game.FloorItems, p.Pos)
	game.AddMessage("You pick up a %s. (%d/%d)", item.Name, len(p.Inventory), constants.MaxInventorySize)
	game.UpdateMonsters()
}

// equipSlotOrder is the canonical order equipment slots are shown/navigated in the inventory UI.
var equipSlotOrder = []EquipSlot{
	SlotHelmet, SlotAmulet, SlotCape,
	SlotChest, SlotLegs, SlotBoots, SlotBracelet, SlotRing,
	SlotMainHand, SlotOffHand, SlotAmmo,
}

// isTwoHandedBlocked returns true when the current MainHand item is a two-handed weapon,
// which prevents anything from being equipped in SlotOffHand.
func (p *Player) isTwoHandedBlocked() bool {
	if mh, ok := p.Equipment[SlotMainHand]; ok {
		return mh.EquipStats != nil && mh.EquipStats.TwoHanded
	}
	return false
}

// unequipStats reverses the stat bonuses of the item in the given slot, removes it from
// the Equipment map, and returns the item pointer. Returns nil if the slot was empty.
// Does NOT add the item to the bag — callers are responsible for that.
func (p *Player) unequipStats(slot EquipSlot) *Item {
	item, ok := p.Equipment[slot]
	if !ok {
		return nil
	}
	delete(p.Equipment, slot)
	p.Atk -= item.EquipStats.AtkBonus
	p.Def -= item.EquipStats.DefBonus
	p.MaxHP -= item.EquipStats.MaxHPBonus
	p.HP = min(p.HP, p.MaxHP)
	return item
}

// UseItemCursor dispatches the action for the given cursor position in the inventory modal.
// Cursor 0..10 map to equipment slots; cursor 11+ map to bag items.
func (p *Player) UseItemCursor(cursor int, game *Game) {
	if cursor < len(equipSlotOrder) {
		slot := equipSlotOrder[cursor]
		if _, ok := p.Equipment[slot]; ok {
			p.unequip(slot, game)
		}
		return
	}
	invIdx := cursor - len(equipSlotOrder)
	if invIdx < 0 || invIdx >= len(p.Inventory) {
		return
	}
	item := p.Inventory[invIdx]
	if item.EquipStats != nil {
		p.equip(item, invIdx, game)
		return
	}
	if item.UseEffect != nil {
		p.consume(item, invIdx, game)
		return
	}
	if item.QuestData != nil {
		game.AddMessage("The %s is a quest item and cannot be used that way.", item.Name)
	}
}

// equip moves item from inventory slot invIdx into its equipment slot.
// The previous occupant (if any) is swapped back to the bag (net-zero bag change).
func (p *Player) equip(item *Item, invIdx int, game *Game) {
	slot := item.EquipStats.Slot

	// Prevent equipping to OffHand when a 2H weapon occupies MainHand.
	if slot == SlotOffHand && p.isTwoHandedBlocked() {
		game.AddMessage("Your %s requires both hands!", p.Equipment[SlotMainHand].Name)
		return
	}

	// Equipping a 2H weapon to MainHand evicts OffHand first (needs one free bag slot).
	if slot == SlotMainHand && item.EquipStats.TwoHanded {
		if _, hasOH := p.Equipment[SlotOffHand]; hasOH {
			if len(p.Inventory) >= constants.MaxInventorySize {
				game.AddMessage("Your bag is full! Make room before equipping a two-handed weapon.")
				return
			}
			old := p.unequipStats(SlotOffHand)
			p.Inventory = append(p.Inventory, old)
			game.AddMessage("You unequip the %s to free both hands.", old.Name)
		}
	}

	// Evict the current occupant of the target slot back to the bag.
	// This is a swap (net-zero), so no capacity check is needed.
	if old := p.unequipStats(slot); old != nil {
		p.Inventory = append(p.Inventory, old)
		game.AddMessage("You unequip the %s.", old.Name)
	}

	// Equip the new item.
	p.Equipment[slot] = item
	p.Atk += item.EquipStats.AtkBonus
	p.Def += item.EquipStats.DefBonus
	p.MaxHP += item.EquipStats.MaxHPBonus
	p.HP = min(p.HP+item.EquipStats.MaxHPBonus, p.MaxHP)
	p.Inventory = append(p.Inventory[:invIdx], p.Inventory[invIdx+1:]...)
	game.AddMessage("You equip the %s. (%s)", item.Name, item.Description())
	game.UpdateMonsters()
}

// unequip removes the item in slot and places it back in the bag.
func (p *Player) unequip(slot EquipSlot, game *Game) {
	item, ok := p.Equipment[slot]
	if !ok {
		return
	}
	if len(p.Inventory) >= constants.MaxInventorySize {
		game.AddMessage("Your bag is full! Can't unequip %s.", item.Name)
		return
	}
	item = p.unequipStats(slot)
	p.Inventory = append(p.Inventory, item)
	game.AddMessage("You unequip the %s.", item.Name)
	game.UpdateMonsters()
}

// DropItem places the item at the cursor onto the floor at the player's position.
// Works for both equipment slots (unequips first) and bag items.
func (p *Player) DropItem(cursor int, game *Game) {
	if _, occupied := game.FloorItems[p.Pos]; occupied {
		game.AddMessage("There is already an item here.")
		return
	}
	if cursor < len(equipSlotOrder) {
		slot := equipSlotOrder[cursor]
		item, ok := p.Equipment[slot]
		if !ok {
			return
		}
		item = p.unequipStats(slot)
		game.FloorItems[p.Pos] = item
		game.AddMessage("You drop the %s.", item.Name)
	} else {
		invIdx := cursor - len(equipSlotOrder)
		if invIdx < 0 || invIdx >= len(p.Inventory) {
			return
		}
		item := p.Inventory[invIdx]
		if item.QuestData != nil && !item.QuestData.Droppable {
			game.AddMessage("You cannot drop the %s.", item.Name)
			return
		}
		p.Inventory = append(p.Inventory[:invIdx], p.Inventory[invIdx+1:]...)
		game.FloorItems[p.Pos] = item
		game.AddMessage("You drop the %s.", item.Name)
	}
	total := len(equipSlotOrder) + len(p.Inventory)
	if game.InvCursor >= total && total > 0 {
		game.InvCursor = total - 1
	}
	game.UpdateMonsters()
}

// DestroyItem permanently removes the item at the cursor from the game.
// Works for both equipment slots (unequips first, no bag drop) and bag items.
func (p *Player) DestroyItem(cursor int, game *Game) {
	if cursor < len(equipSlotOrder) {
		slot := equipSlotOrder[cursor]
		item, ok := p.Equipment[slot]
		if !ok {
			return
		}
		if item.QuestData != nil && !item.QuestData.Droppable {
			game.AddMessage("The %s cannot be destroyed.", item.Name)
			return
		}
		p.unequipStats(slot)
		game.AddMessage("You destroy the %s.", item.Name)
	} else {
		invIdx := cursor - len(equipSlotOrder)
		if invIdx < 0 || invIdx >= len(p.Inventory) {
			return
		}
		item := p.Inventory[invIdx]
		if item.QuestData != nil && !item.QuestData.Droppable {
			game.AddMessage("The %s cannot be destroyed.", item.Name)
			return
		}
		p.Inventory = append(p.Inventory[:invIdx], p.Inventory[invIdx+1:]...)
		game.AddMessage("You destroy the %s.", item.Name)
	}
	total := len(equipSlotOrder) + len(p.Inventory)
	if game.InvCursor >= total && total > 0 {
		game.InvCursor = total - 1
	}
	game.UpdateMonsters()
}

// DebugFillInventory replaces the bag with a curated test loadout so item,
// equipment, and ranged interactions can be tested quickly.
func (p *Player) DebugFillInventory(game *Game) {
	loadout := []string{
		"Dagger", "Iron Sword", "Steel Sword", "Battle Axe",
		"Shortbow", "Longbow", "Wand of Sparks",
		"Arrow Bundle", "Barbed Arrows",
		"Iron Shield", "Tower Shield",
		"Leather Cap", "Iron Helmet",
		"Leather Armor", "Chain Mail", "Plate Armor",
		"Leather Leggings", "Leather Boots", "Leather Cape",
		"Silver Amulet", "Silver Bracelet", "Ring of Vitality", "Ring of Power",
		"Health Potion", "Greater Health Potion",
		"Potion of Strength", "Potion of Fortitude",
		"Scroll of Teleport", "Scroll of Protection",
	}

	p.Inventory = nil
	for _, name := range loadout {
		if len(p.Inventory) >= constants.MaxInventorySize {
			break
		}
		item := NewItemByName(name, game.Rand)
		if item != nil {
			p.Inventory = append(p.Inventory, item)
		}
	}
	game.AddMessage("Debug loadout injected: %d items.", len(p.Inventory))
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
	game.UpdateMonsters()
}
