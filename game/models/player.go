package models

import (
	"fmt"

	"codeberg.org/anaseto/gruid"
	"codeberg.org/anaseto/gruid/rl"
	"github.com/Momopeach1/cornball-go/game/constants"
	"github.com/Momopeach1/cornball-go/game/utils"
)

type Player struct {
	Pos          gruid.Point
	Fov          *rl.FOV
	Class        CharacterClass
	HP           int
	MaxHP        int
	STR          int
	INT          int
	VIT          int
	DEX          int
	ArmorFlat    int // sum of ArmorBonus from equipped items
	MagicResFlat int // sum of MagicResBonus from equipped items
	Mana         int
	MaxMana      int
	KnownSpells  []SpellID
	Growth       GrowthProfile
	Level        int
	XP           int
	NextXP       int
	Dead         bool   // whether the player has died
	KilledBy     string // name of the entity that killed the player
	Inventory    []*Item
	Equipment    map[EquipSlot]*Item
	Gold         int
}

// NewPlayer creates a new player with sensible defaults (overridden by ApplyCharacterProfile).
func NewPlayer(pos gruid.Point, fov *rl.FOV) *Player {
	return &Player{
		Pos:       pos,
		Fov:       fov,
		HP:        22,
		MaxHP:     22,
		STR:       5,
		INT:       1,
		VIT:       4,
		DEX:       3,
		Mana:      0,
		MaxMana:   0,
		Level:     1,
		XP:        0,
		NextXP:    10,
		Dead:      false,
		KilledBy:  "",
		Equipment: make(map[EquipSlot]*Item),
	}
}

// PhysAtk returns physical melee attack power (scales with STR).
func (p *Player) PhysAtk() int { return p.STR }

// MagicAtk returns magical attack power (scales with INT).
func (p *Player) MagicAtk() int { return p.INT }

// RangedAtk returns physical ranged attack power (scales with DEX).
func (p *Player) RangedAtk() int { return p.DEX }

// PhysArmor returns total physical damage reduction.
func (p *Player) PhysArmor() int { return p.ArmorFlat + p.STR/4 }

// MagicRes returns total magic damage reduction.
func (p *Player) MagicRes() int { return p.MagicResFlat + p.INT/4 }

// CritChance returns the player's critical hit chance as a percentage (0-100).
func (p *Player) CritChance() int { return p.DEX / 20 }

// equippedDmgType returns the DmgType of the current MainHand weapon, defaulting to DmgPhys.
func (p *Player) equippedDmgType() DmgType {
	mh, ok := p.Equipment[SlotMainHand]
	if !ok || mh.EquipStats == nil {
		return DmgPhys
	}
	return mh.EquipStats.DmgType
}

// ApplyCharacterProfile sets the player's initial stats and loadout from a
// character profile selected during character creation.
func (p *Player) ApplyCharacterProfile(profile CharacterProfile, game *Game) {

	p.Class = profile.Class
	p.STR = profile.BaseSTR
	p.INT = profile.BaseINT
	p.VIT = profile.BaseVIT
	p.DEX = profile.BaseDEX
	p.MaxHP = 10 + profile.BaseVIT*3
	p.HP = p.MaxHP
	p.MaxMana = profile.BaseMana
	p.Mana = profile.BaseMana
	p.KnownSpells = append([]SpellID(nil), profile.StartingSpells...)
	p.Growth = profile.Growth
	p.ArmorFlat = 0
	p.MagicResFlat = 0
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

// Rest recovers HP based on the player's VIT stat and advances the monster turn.
// Recovery amount: 1 + VIT/3, capped at MaxHP. Also restores 1 + INT/3 mana.
func (p *Player) Rest(game *Game) {
	if p.HP >= p.MaxHP && (p.MaxMana == 0 || p.Mana >= p.MaxMana) {
		game.AddMessage("You wait for a moment.")
		game.UpdateMonsters()
		return
	}
	recover := 1 + p.VIT/3
	p.HP = min(p.HP+recover, p.MaxHP)
	msg := fmt.Sprintf("You rest and recover %d HP.", recover)
	if p.MaxMana > 0 && p.Mana < p.MaxMana {
		manaRecover := 1 + p.INT/3
		p.Mana = min(p.Mana+manaRecover, p.MaxMana)
		msg += fmt.Sprintf(" (%d/%d HP, %d/%d MP)", p.HP, p.MaxHP, p.Mana, p.MaxMana)
	} else {
		msg += fmt.Sprintf(" (HP: %d/%d)", p.HP, p.MaxHP)
	}
	game.AddMessage("%s", msg)
	game.UpdateMonsters()
}

// KnowsSpell returns true if the player has the given spell in their known list.
func (p *Player) KnowsSpell(id SpellID) bool {
	for _, s := range p.KnownSpells {
		if s == id {
			return true
		}
	}
	return false
}

// CastSpell fires the selected spell at the TargetCursor position.
// Returns true if the cast succeeded (turn should advance).
func (p *Player) CastSpell(id SpellID, game *Game) bool {
	def, ok := SpellRegistry[id]
	if !ok {
		game.AddMessage("Unknown spell.")
		return false
	}
	if p.Mana < def.ManaCost {
		game.AddMessage("Not enough mana to cast %s! (%d/%d MP)", def.Name, p.Mana, def.ManaCost)
		game.Target.Active = false
		return false
	}

	to := game.Target.Cursor
	if to == p.Pos {
		game.AddMessage("You lower your focus.")
		game.Target.Active = false
		return false
	}
	if !game.Mapgd.Contains(to) {
		game.AddMessage("That target is out of bounds.")
		return false
	}
	if !game.Fov.Visible(to) || utils.Distance(to, p.Pos) > constants.MaxLOS {
		game.AddMessage("You cannot target what you cannot see.")
		return false
	}
	if utils.Distance(to, p.Pos) > def.MaxRange {
		game.AddMessage("%s is out of range. (max %d)", def.Name, def.MaxRange)
		return false
	}
	if !game.lineClear(p.Pos, to) {
		game.AddMessage("Your spell is blocked by terrain.")
		return false
	}

	mon, exists := game.MonsterPositions[to]
	if !exists {
		// Spend mana even on a miss-aimed cast.
		p.Mana -= def.ManaCost
		game.AddMessage("Your %s fizzles into the darkness.", def.Name)
		game.Target.Active = false
		game.UpdateMonsters()
		return true
	}

	p.Mana -= def.ManaCost
	dmg := rangedDamageMagic(def.BaseDamage, p.INT, mon.MagicRes)
	mon.HP -= dmg
	game.AddMessage("Your %s hits the %s for %d damage! (HP: %d, MP: %d/%d)",
		def.Name, mon.Type, dmg, mon.HP, p.Mana, p.MaxMana)
	game.Target.Active = false
	if mon.HP <= 0 {
		p.AwardXP(mon.Xp, game)
		game.dropLoot(mon)
		game.awardChampionShards(mon)
		game.removeMonster(mon)
		game.UpdateMonsters()
		return true
	}
	game.UpdateMonsters()
	return true
}

func (p *Player) MovePlayer(to gruid.Point, game *Game) {
	// Check for monster at target position - trigger combat instead of moving
	if mon, exists := game.MonsterPositions[to]; exists {
		p.Attack(mon, game)
		return
	}
	// Check for NPC - trigger dialogue instead of moving
	if npc, exists := game.NPCPositions[to]; exists {
		game.interactNPC(npc)
		return
	}

	p.Pos = to

	if game.Mode == GameModeOverworld {
		// No fog of war in overworld; check for dungeon entrance.
		if game.stairAt(to) == constants.DungeonEntrance {
			game.PromptEnterDungeon = true
		}
		return
	}

	// Update FOV and explored cells (dungeon only).
	rg := gruid.NewRange(-constants.MaxLOS, -constants.MaxLOS, constants.MaxLOS+1, constants.MaxLOS+1)
	p.Fov.SetRange(rg.Add(to).Intersect(game.Mapgd.Range()))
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
	var damageToMonster int
	switch p.equippedDmgType() {
	case DmgMagic:
		damageToMonster = max(0, p.MagicAtk()-mon.MagicRes)
	default: // DmgPhys, DmgRanged, or unarmed — all fall back to physical
		damageToMonster = max(0, p.PhysAtk()-mon.PhysArmor)
	}
	mon.HP -= damageToMonster
	game.AddMessage("%s took %d damage! (HP: %d)", mon.Type, damageToMonster, mon.HP)
	if mon.HP <= 0 {
		p.AwardXP(mon.Xp, game)
		game.dropLoot(mon)
		game.awardChampionShards(mon)
		game.removeMonster(mon)
		game.UpdateMonsters()
		return
	}

	// Monster retaliates
	damageToPlayer := max(0, mon.PhysAtk-p.PhysArmor())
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
	p.NextXP += 5
	g := p.Growth
	p.STR += g.STRPerLevel
	p.INT += g.INTPerLevel
	p.VIT += g.VITPerLevel
	p.DEX += g.DEXPerLevel
	p.MaxMana += g.ManaPerLevel
	hpGain := g.VITPerLevel * 3
	if hpGain == 0 {
		hpGain = 1 // guarantee at least 1 HP per level
	}
	p.MaxHP += hpGain
	p.HP = min(p.HP+hpGain, p.MaxHP)
	game.AddMessage("Level up! (Lv:%d) HP+%d STR+%d INT+%d VIT+%d DEX+%d",
		p.Level, hpGain, g.STRPerLevel, g.INTPerLevel, g.VITPerLevel, g.DEXPerLevel)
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
	e := item.EquipStats
	p.STR -= e.STRBonus
	p.INT -= e.INTBonus
	p.VIT -= e.VITBonus
	p.DEX -= e.DEXBonus
	p.ArmorFlat -= e.ArmorBonus
	p.MagicResFlat -= e.MagicResBonus
	hpLoss := e.MaxHPBonus + e.VITBonus*3
	p.MaxHP -= hpLoss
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
	e := item.EquipStats
	p.STR += e.STRBonus
	p.INT += e.INTBonus
	p.VIT += e.VITBonus
	p.DEX += e.DEXBonus
	p.ArmorFlat += e.ArmorBonus
	p.MagicResFlat += e.MagicResBonus
	hpGain := e.MaxHPBonus + e.VITBonus*3
	p.MaxHP += hpGain
	p.HP = min(p.HP+hpGain, p.MaxHP)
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
	if game.Inv.Cursor >= total && total > 0 {
		game.Inv.Cursor = total - 1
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
	if game.Inv.Cursor >= total && total > 0 {
		game.Inv.Cursor = total - 1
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
	pureHeal := u.HealHP > 0 && u.STRBonus == 0 && u.INTBonus == 0 && u.VITBonus == 0 && u.DEXBonus == 0 && u.MaxHPBonus == 0 && !u.Teleport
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
	if u.STRBonus > 0 {
		p.STR += u.STRBonus
		game.AddMessage("You %s the %s. STR +%d!", verb, item.Name, u.STRBonus)
	}
	if u.INTBonus > 0 {
		p.INT += u.INTBonus
		game.AddMessage("You %s the %s. INT +%d!", verb, item.Name, u.INTBonus)
	}
	if u.VITBonus > 0 {
		p.VIT += u.VITBonus
		hpGain := u.VITBonus * 3
		p.MaxHP += hpGain
		p.HP = min(p.HP+hpGain, p.MaxHP)
		game.AddMessage("You %s the %s. VIT +%d! (MaxHP +%d)", verb, item.Name, u.VITBonus, hpGain)
	}
	if u.DEXBonus > 0 {
		p.DEX += u.DEXBonus
		game.AddMessage("You %s the %s. DEX +%d!", verb, item.Name, u.DEXBonus)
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
