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
	SlotNone     EquipSlot = iota
	SlotHelmet             // head
	SlotAmulet             // neck
	SlotCape               // back
	SlotChest              // torso
	SlotLegs               // lower body
	SlotBoots              // feet
	SlotBracelet           // wrist
	SlotRing               // finger
	SlotMainHand           // primary weapon hand
	SlotOffHand            // shield, off-hand tome, etc.; blocked by TwoHanded weapons
	SlotAmmo               // arrows, bolts, etc.
)

func (s EquipSlot) String() string {
	switch s {
	case SlotHelmet:
		return "Helmet"
	case SlotAmulet:
		return "Amulet"
	case SlotCape:
		return "Cape"
	case SlotChest:
		return "Chest"
	case SlotLegs:
		return "Legs"
	case SlotBoots:
		return "Boots"
	case SlotBracelet:
		return "Bracelet"
	case SlotRing:
		return "Ring"
	case SlotMainHand:
		return "Main Hand"
	case SlotOffHand:
		return "Off Hand"
	case SlotAmmo:
		return "Ammo"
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
	TwoHanded  bool // MainHand only: occupies both hands, blocks SlotOffHand
}

// ProjectileKind identifies the projectile family a ranged weapon fires.
type ProjectileKind int

const (
	ProjectileArrow ProjectileKind = iota
	ProjectileBolt
	ProjectileSpell
)

// AmmoSource defines where a ranged weapon consumes ammo from.
type AmmoSource int

const (
	AmmoFromSlot AmmoSource = iota
	AmmoFromCharges
	AmmoInfinite
)

// RangedStats defines the ranged combat profile for a weapon.
type RangedStats struct {
	MaxRange       int
	ProjectileKind ProjectileKind
	AmmoSource     AmmoSource
	BaseRangedAtk  int
	Charges        int
	MaxCharges     int
}

// AmmoStats defines stack data for equipment worn in SlotAmmo.
type AmmoStats struct {
	ProjectileKind ProjectileKind
	Quantity       int
	DamageBonus    int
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
	Name        string
	Category    Category
	Glyph       rune
	Color       gruid.Color
	GoldValue   int         // > 0 for currency items, auto-collected on pickup
	UseEffect   *UseEffect  // non-nil if the item can be activated
	EquipStats  *EquipStats // non-nil if the item can be worn in a slot
	RangedStats *RangedStats
	AmmoStats   *AmmoStats
	QuestData   *QuestData // non-nil for quest / key items
}

// Description returns a short one-line summary of the item's effects.
func (it *Item) Description() string {
	if it.GoldValue > 0 {
		return fmt.Sprintf("%d gold", it.GoldValue)
	}
	if it.EquipStats != nil {
		e := it.EquipStats
		desc := e.Slot.String()
		if e.TwoHanded {
			desc += " (2H)"
		}
		if it.AmmoStats != nil {
			desc += fmt.Sprintf(" x%d", it.AmmoStats.Quantity)
			if it.AmmoStats.DamageBonus != 0 {
				desc += fmt.Sprintf(" Dmg%+d", it.AmmoStats.DamageBonus)
			}
		}
		if it.RangedStats != nil {
			r := it.RangedStats
			desc += fmt.Sprintf(" (ranged R:%d Base:%d)", r.MaxRange, r.BaseRangedAtk)
			if r.AmmoSource == AmmoFromCharges {
				desc += fmt.Sprintf(" C:%d/%d", r.Charges, r.MaxCharges)
			}
		}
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

	// ── Weapons (Main Hand) ───────────────────────────────────────────────
	case "Dagger":
		return &Item{
			Name:       "Dagger",
			Category:   CategoryEquipment,
			Glyph:      '/',
			Color:      constants.ColorLOS,
			EquipStats: &EquipStats{Slot: SlotMainHand, AtkBonus: 1},
		}
	case "Iron Sword":
		return &Item{
			Name:       "Iron Sword",
			Category:   CategoryEquipment,
			Glyph:      '/',
			Color:      constants.ColorLOS,
			EquipStats: &EquipStats{Slot: SlotMainHand, AtkBonus: 2},
		}
	case "Steel Sword":
		return &Item{
			Name:       "Steel Sword",
			Category:   CategoryEquipment,
			Glyph:      '/',
			Color:      constants.ColorPlayer,
			EquipStats: &EquipStats{Slot: SlotMainHand, AtkBonus: 4},
		}
	case "Battle Axe":
		return &Item{
			Name:       "Battle Axe",
			Category:   CategoryEquipment,
			Glyph:      '/',
			Color:      constants.ColorPlayer,
			EquipStats: &EquipStats{Slot: SlotMainHand, AtkBonus: 6, TwoHanded: true},
		}

	// ── Bows (Ranged Main Hand) ─────────────────────────────────────────
	case "Shortbow":
		return &Item{
			Name:       "Shortbow",
			Category:   CategoryEquipment,
			Glyph:      ')',
			Color:      constants.ColorLOS,
			EquipStats: &EquipStats{Slot: SlotMainHand, AtkBonus: 2},
			RangedStats: &RangedStats{
				MaxRange:       8,
				ProjectileKind: ProjectileArrow,
				AmmoSource:     AmmoFromSlot,
				BaseRangedAtk:  2,
			},
		}
	case "Longbow":
		return &Item{
			Name:       "Longbow",
			Category:   CategoryEquipment,
			Glyph:      ')',
			Color:      constants.ColorPlayer,
			EquipStats: &EquipStats{Slot: SlotMainHand, AtkBonus: 4, TwoHanded: true},
			RangedStats: &RangedStats{
				MaxRange:       10,
				ProjectileKind: ProjectileArrow,
				AmmoSource:     AmmoFromSlot,
				BaseRangedAtk:  4,
			},
		}
	case "Wand of Sparks":
		return &Item{
			Name:       "Wand of Sparks",
			Category:   CategoryEquipment,
			Glyph:      '/',
			Color:      constants.ColorPlayer,
			EquipStats: &EquipStats{Slot: SlotMainHand, AtkBonus: 1},
			RangedStats: &RangedStats{
				MaxRange:       9,
				ProjectileKind: ProjectileSpell,
				AmmoSource:     AmmoFromCharges,
				BaseRangedAtk:  3,
				Charges:        8,
				MaxCharges:     8,
			},
		}

	// ── Ammo ─────────────────────────────────────────────────────────────
	case "Arrow Bundle":
		return &Item{
			Name:       "Arrow Bundle",
			Category:   CategoryEquipment,
			Glyph:      '{',
			Color:      constants.ColorLOS,
			EquipStats: &EquipStats{Slot: SlotAmmo},
			AmmoStats: &AmmoStats{
				ProjectileKind: ProjectileArrow,
				Quantity:       12,
				DamageBonus:    0,
			},
		}
	case "Barbed Arrows":
		return &Item{
			Name:       "Barbed Arrows",
			Category:   CategoryEquipment,
			Glyph:      '{',
			Color:      constants.ColorPlayer,
			EquipStats: &EquipStats{Slot: SlotAmmo},
			AmmoStats: &AmmoStats{
				ProjectileKind: ProjectileArrow,
				Quantity:       8,
				DamageBonus:    2,
			},
		}

	// ── Off Hand ──────────────────────────────────────────────────────────
	case "Iron Shield":
		return &Item{
			Name:       "Iron Shield",
			Category:   CategoryEquipment,
			Glyph:      '(',
			Color:      constants.ColorLOS,
			EquipStats: &EquipStats{Slot: SlotOffHand, DefBonus: 2},
		}
	case "Tower Shield":
		return &Item{
			Name:       "Tower Shield",
			Category:   CategoryEquipment,
			Glyph:      '(',
			Color:      constants.ColorPlayer,
			EquipStats: &EquipStats{Slot: SlotOffHand, DefBonus: 3, MaxHPBonus: 5},
		}

	// ── Helmets ───────────────────────────────────────────────────────────
	case "Leather Cap":
		return &Item{
			Name:       "Leather Cap",
			Category:   CategoryEquipment,
			Glyph:      '^',
			Color:      constants.ColorLOS,
			EquipStats: &EquipStats{Slot: SlotHelmet, DefBonus: 1},
		}
	case "Iron Helmet":
		return &Item{
			Name:       "Iron Helmet",
			Category:   CategoryEquipment,
			Glyph:      '^',
			Color:      constants.ColorPlayer,
			EquipStats: &EquipStats{Slot: SlotHelmet, DefBonus: 2},
		}

	// ── Chest ─────────────────────────────────────────────────────────────
	case "Leather Armor":
		return &Item{
			Name:       "Leather Armor",
			Category:   CategoryEquipment,
			Glyph:      '[',
			Color:      constants.ColorLOS,
			EquipStats: &EquipStats{Slot: SlotChest, DefBonus: 1},
		}
	case "Chain Mail":
		return &Item{
			Name:       "Chain Mail",
			Category:   CategoryEquipment,
			Glyph:      '[',
			Color:      constants.ColorPlayer,
			EquipStats: &EquipStats{Slot: SlotChest, DefBonus: 2},
		}
	case "Plate Armor":
		return &Item{
			Name:       "Plate Armor",
			Category:   CategoryEquipment,
			Glyph:      '[',
			Color:      constants.ColorPlayer,
			EquipStats: &EquipStats{Slot: SlotChest, DefBonus: 3, MaxHPBonus: 5},
		}

	// ── Legs ──────────────────────────────────────────────────────────────
	case "Leather Leggings":
		return &Item{
			Name:       "Leather Leggings",
			Category:   CategoryEquipment,
			Glyph:      '[',
			Color:      constants.ColorLOS,
			EquipStats: &EquipStats{Slot: SlotLegs, DefBonus: 1},
		}

	// ── Boots ─────────────────────────────────────────────────────────────
	case "Leather Boots":
		return &Item{
			Name:       "Leather Boots",
			Category:   CategoryEquipment,
			Glyph:      '}',
			Color:      constants.ColorLOS,
			EquipStats: &EquipStats{Slot: SlotBoots, DefBonus: 1},
		}

	// ── Cape ──────────────────────────────────────────────────────────────
	case "Leather Cape":
		return &Item{
			Name:       "Leather Cape",
			Category:   CategoryEquipment,
			Glyph:      '(',
			Color:      constants.ColorLOS,
			EquipStats: &EquipStats{Slot: SlotCape, DefBonus: 1},
		}

	// ── Amulets ───────────────────────────────────────────────────────────
	case "Silver Amulet":
		return &Item{
			Name:       "Silver Amulet",
			Category:   CategoryEquipment,
			Glyph:      '"',
			Color:      constants.ColorPlayer,
			EquipStats: &EquipStats{Slot: SlotAmulet, MaxHPBonus: 5},
		}

	// ── Bracelets ─────────────────────────────────────────────────────────
	case "Silver Bracelet":
		return &Item{
			Name:       "Silver Bracelet",
			Category:   CategoryEquipment,
			Glyph:      '"',
			Color:      constants.ColorLOS,
			EquipStats: &EquipStats{Slot: SlotBracelet, AtkBonus: 1},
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
