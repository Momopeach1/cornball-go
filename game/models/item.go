package models

import (
	"fmt"
	"math/rand/v2"
	"strings"

	"codeberg.org/anaseto/gruid"
	"github.com/Momopeach1/cornball-go/game/constants"
)

// Category is a broad grouping used for display and sorting.
// It does not gate behaviour — capability is determined by the component fields.
type Category int

const (
	CategoryConsumable Category = iota // potions, scrolls, food
	CategoryEquipment                  // weapons, armor, rings
	CategoryQuest                      // story/key items that should not be destroyed
	CategoryGold                       // currency; auto-collected on pickup
)

// EquipSlot identifies where a piece of equipment is worn.
type EquipSlot int

const (
	SlotNone EquipSlot = iota
	SlotWeapon
	SlotArmor
	SlotRing
)

func (s EquipSlot) String() string {
	switch s {
	case SlotWeapon:
		return "Weapon"
	case SlotArmor:
		return "Armor"
	case SlotRing:
		return "Ring"
	}
	return ""
}

// UseEffect describes what happens when a consumable item is activated.
// Zero values mean "no effect". Multiple fields can be combined in one item.
type UseEffect struct {
	HealHP     int  // flat HP recovery
	AtkBonus   int  // permanent Atk increase
	DefBonus   int  // permanent Def increase
	MaxHPBonus int  // permanent MaxHP increase
	Teleport   bool // blink player to a random walkable tile
}

// EquipStats holds the passive bonuses granted while the item is worn.
type EquipStats struct {
	Slot       EquipSlot
	AtkBonus   int
	DefBonus   int
	MaxHPBonus int
}

// QuestData marks an item as a story/key item.
type QuestData struct {
	QuestID   string
	Droppable bool // false = cannot be dropped or destroyed
}

// Item represents any object that can exist in the world or in inventory.
// Capability is additive: the component fields (UseEffect, EquipStats, QuestData)
// are all independently optional; nil means the item lacks that capability.
type Item struct {
	Name       string
	Category   Category
	Glyph      rune
	Color      gruid.Color
	GoldValue  int         // > 0 for currency items, auto-collected on pickup
	UseEffect  *UseEffect  // non-nil if the item can be activated
	EquipStats *EquipStats // non-nil if the item can be worn in a slot
	QuestData  *QuestData  // non-nil for quest / key items
}

// Description returns a short one-line summary of the item's effects.
func (it *Item) Description() string {
	if it.GoldValue > 0 {
		return fmt.Sprintf("%d gold", it.GoldValue)
	}
	if it.EquipStats != nil {
		e := it.EquipStats
		desc := e.Slot.String()
		if e.AtkBonus != 0 {
			desc += fmt.Sprintf(" Atk%+d", e.AtkBonus)
		}
		if e.DefBonus != 0 {
			desc += fmt.Sprintf(" Def%+d", e.DefBonus)
		}
		if e.MaxHPBonus != 0 {
			desc += fmt.Sprintf(" HP%+d", e.MaxHPBonus)
		}
		return desc
	}
	if it.UseEffect != nil {
		u := it.UseEffect
		if u.Teleport {
			return "teleports you"
		}
		var parts []string
		if u.HealHP > 0 {
			parts = append(parts, fmt.Sprintf("heals %d HP", u.HealHP))
		}
		if u.AtkBonus > 0 {
			parts = append(parts, fmt.Sprintf("Atk+%d", u.AtkBonus))
		}
		if u.DefBonus > 0 {
			parts = append(parts, fmt.Sprintf("Def+%d", u.DefBonus))
		}
		if u.MaxHPBonus > 0 {
			parts = append(parts, fmt.Sprintf("MaxHP+%d", u.MaxHPBonus))
		}
		if len(parts) == 0 {
			return "use"
		}
		return strings.Join(parts, ", ")
	}
	if it.QuestData != nil {
		return "quest item"
	}
	return ""
}

// NewItemByName creates an Item from a loot-table name string.
// Returns nil for unrecognised names.
func NewItemByName(name string, r *rand.Rand) *Item {
	switch name {

	// ── Gold ─────────────────────────────────────────────────────────────
	case "Gold Coin":
		return &Item{
			Name:      "Gold Coin",
			Category:  CategoryGold,
			Glyph:     '$',
			Color:     constants.ColorLOS,
			GoldValue: 1 + r.IntN(5),
		}
	case "Gold Pile":
		return &Item{
			Name:      "Gold Pile",
			Category:  CategoryGold,
			Glyph:     '$',
			Color:     constants.ColorLOS,
			GoldValue: 5 + r.IntN(15),
		}

	// ── Potions ──────────────────────────────────────────────────────────
	case "Health Potion":
		return &Item{
			Name:      "Health Potion",
			Category:  CategoryConsumable,
			Glyph:     '!',
			Color:     constants.ColorPlayer,
			UseEffect: &UseEffect{HealHP: 10},
		}
	case "Greater Health Potion":
		return &Item{
			Name:      "Greater Health Potion",
			Category:  CategoryConsumable,
			Glyph:     '!',
			Color:     constants.ColorPlayer,
			UseEffect: &UseEffect{HealHP: 25},
		}
	case "Potion of Strength":
		return &Item{
			Name:      "Potion of Strength",
			Category:  CategoryConsumable,
			Glyph:     '!',
			Color:     constants.ColorLOS,
			UseEffect: &UseEffect{AtkBonus: 1},
		}
	case "Potion of Fortitude":
		return &Item{
			Name:      "Potion of Fortitude",
			Category:  CategoryConsumable,
			Glyph:     '!',
			Color:     constants.ColorLOS,
			UseEffect: &UseEffect{MaxHPBonus: 5},
		}

	// ── Scrolls ──────────────────────────────────────────────────────────
	case "Scroll of Teleport":
		return &Item{
			Name:      "Scroll of Teleport",
			Category:  CategoryConsumable,
			Glyph:     '?',
			Color:     constants.ColorLOS,
			UseEffect: &UseEffect{Teleport: true},
		}
	case "Scroll of Protection":
		return &Item{
			Name:      "Scroll of Protection",
			Category:  CategoryConsumable,
			Glyph:     '?',
			Color:     constants.ColorLOS,
			UseEffect: &UseEffect{DefBonus: 1},
		}

	// ── Weapons ──────────────────────────────────────────────────────────
	case "Dagger":
		return &Item{
			Name:       "Dagger",
			Category:   CategoryEquipment,
			Glyph:      '/',
			Color:      constants.ColorLOS,
			EquipStats: &EquipStats{Slot: SlotWeapon, AtkBonus: 1},
		}
	case "Iron Sword":
		return &Item{
			Name:       "Iron Sword",
			Category:   CategoryEquipment,
			Glyph:      '/',
			Color:      constants.ColorLOS,
			EquipStats: &EquipStats{Slot: SlotWeapon, AtkBonus: 2},
		}
	case "Steel Sword":
		return &Item{
			Name:       "Steel Sword",
			Category:   CategoryEquipment,
			Glyph:      '/',
			Color:      constants.ColorPlayer,
			EquipStats: &EquipStats{Slot: SlotWeapon, AtkBonus: 4},
		}

	// ── Armor ─────────────────────────────────────────────────────────────
	case "Leather Armor":
		return &Item{
			Name:       "Leather Armor",
			Category:   CategoryEquipment,
			Glyph:      '[',
			Color:      constants.ColorLOS,
			EquipStats: &EquipStats{Slot: SlotArmor, DefBonus: 1},
		}
	case "Chain Mail":
		return &Item{
			Name:       "Chain Mail",
			Category:   CategoryEquipment,
			Glyph:      '[',
			Color:      constants.ColorPlayer,
			EquipStats: &EquipStats{Slot: SlotArmor, DefBonus: 2},
		}
	case "Plate Armor":
		return &Item{
			Name:       "Plate Armor",
			Category:   CategoryEquipment,
			Glyph:      '[',
			Color:      constants.ColorPlayer,
			EquipStats: &EquipStats{Slot: SlotArmor, DefBonus: 3, MaxHPBonus: 5},
		}

	// ── Rings ─────────────────────────────────────────────────────────────
	case "Ring of Vitality":
		return &Item{
			Name:       "Ring of Vitality",
			Category:   CategoryEquipment,
			Glyph:      '=',
			Color:      constants.ColorPlayer,
			EquipStats: &EquipStats{Slot: SlotRing, MaxHPBonus: 10},
		}
	case "Ring of Power":
		return &Item{
			Name:       "Ring of Power",
			Category:   CategoryEquipment,
			Glyph:      '=',
			Color:      constants.ColorLOS,
			EquipStats: &EquipStats{Slot: SlotRing, AtkBonus: 2},
		}
	}
	return nil
}
