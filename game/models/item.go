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
	STRBonus   int  // permanent STR increase
	INTBonus   int  // permanent INT increase
	VITBonus   int  // permanent VIT increase (+3 MaxHP each)
	DEXBonus   int  // permanent DEX increase
	MaxHPBonus int  // permanent flat MaxHP increase
	ManaBonus  int  // permanent MaxMana increase (Phase 2 placeholder)
	Teleport   bool // blink player to a random walkable tile
}

// EquipStats holds the passive bonuses granted while the item is worn.
type EquipStats struct {
	Slot          EquipSlot
	DmgType       DmgType // weapon damage school; DmgNone for non-weapons
	STRBonus      int     // added to player STR while worn
	INTBonus      int     // added to player INT while worn
	VITBonus      int     // added to player VIT while worn (+3 MaxHP each)
	DEXBonus      int     // added to player DEX while worn
	ArmorBonus    int     // flat physical armour bonus
	MagicResBonus int     // flat magic resistance bonus
	MaxHPBonus    int     // flat MaxHP bonus (does not affect VIT)
	TwoHanded     bool    // MainHand only: occupies both hands, blocks SlotOffHand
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

// DmgType identifies the damage school of a weapon's attack.
type DmgType int

const (
	DmgNone   DmgType = iota // non-weapon; armor and accessories
	DmgPhys                  // melee physical; scales with player STR
	DmgMagic                 // magical; scales with player INT
	DmgRanged                // physical ranged; scales with player DEX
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
		if e.STRBonus != 0 {
			desc += fmt.Sprintf(" STR%+d", e.STRBonus)
		}
		if e.INTBonus != 0 {
			desc += fmt.Sprintf(" INT%+d", e.INTBonus)
		}
		if e.VITBonus != 0 {
			desc += fmt.Sprintf(" VIT%+d", e.VITBonus)
		}
		if e.DEXBonus != 0 {
			desc += fmt.Sprintf(" DEX%+d", e.DEXBonus)
		}
		if e.ArmorBonus != 0 {
			desc += fmt.Sprintf(" Armor%+d", e.ArmorBonus)
		}
		if e.MagicResBonus != 0 {
			desc += fmt.Sprintf(" MRes%+d", e.MagicResBonus)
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
		if u.STRBonus > 0 {
			parts = append(parts, fmt.Sprintf("STR+%d", u.STRBonus))
		}
		if u.INTBonus > 0 {
			parts = append(parts, fmt.Sprintf("INT+%d", u.INTBonus))
		}
		if u.VITBonus > 0 {
			parts = append(parts, fmt.Sprintf("VIT+%d", u.VITBonus))
		}
		if u.DEXBonus > 0 {
			parts = append(parts, fmt.Sprintf("DEX+%d", u.DEXBonus))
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
			UseEffect: &UseEffect{STRBonus: 1},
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
			UseEffect: &UseEffect{VITBonus: 1},
		}

	// ── Weapons (Main Hand) ───────────────────────────────────────────────
	case "Dagger":
		return &Item{
			Name:       "Dagger",
			Category:   CategoryEquipment,
			Glyph:      '/',
			Color:      constants.ColorLOS,
			EquipStats: &EquipStats{Slot: SlotMainHand, DmgType: DmgPhys, STRBonus: 1},
		}
	case "Iron Sword":
		return &Item{
			Name:       "Iron Sword",
			Category:   CategoryEquipment,
			Glyph:      '/',
			Color:      constants.ColorLOS,
			EquipStats: &EquipStats{Slot: SlotMainHand, DmgType: DmgPhys, STRBonus: 2},
		}
	case "Steel Sword":
		return &Item{
			Name:       "Steel Sword",
			Category:   CategoryEquipment,
			Glyph:      '/',
			Color:      constants.ColorPlayer,
			EquipStats: &EquipStats{Slot: SlotMainHand, DmgType: DmgPhys, STRBonus: 4},
		}
	case "Battle Axe":
		return &Item{
			Name:       "Battle Axe",
			Category:   CategoryEquipment,
			Glyph:      '/',
			Color:      constants.ColorPlayer,
			EquipStats: &EquipStats{Slot: SlotMainHand, DmgType: DmgPhys, STRBonus: 6, TwoHanded: true},
		}

	// ── Bows (Ranged Main Hand) ─────────────────────────────────────────
	case "Shortbow":
		return &Item{
			Name:       "Shortbow",
			Category:   CategoryEquipment,
			Glyph:      ')',
			Color:      constants.ColorLOS,
			EquipStats: &EquipStats{Slot: SlotMainHand, DmgType: DmgRanged, DEXBonus: 2},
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
			EquipStats: &EquipStats{Slot: SlotMainHand, DmgType: DmgRanged, DEXBonus: 4, TwoHanded: true},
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
			EquipStats: &EquipStats{Slot: SlotMainHand, DmgType: DmgMagic, INTBonus: 1},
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
			EquipStats: &EquipStats{Slot: SlotOffHand, ArmorBonus: 2},
		}
	case "Tower Shield":
		return &Item{
			Name:       "Tower Shield",
			Category:   CategoryEquipment,
			Glyph:      '(',
			Color:      constants.ColorPlayer,
			EquipStats: &EquipStats{Slot: SlotOffHand, ArmorBonus: 3, MaxHPBonus: 5},
		}

	// ── Helmets ───────────────────────────────────────────────────────────
	case "Leather Cap":
		return &Item{
			Name:       "Leather Cap",
			Category:   CategoryEquipment,
			Glyph:      '^',
			Color:      constants.ColorLOS,
			EquipStats: &EquipStats{Slot: SlotHelmet, ArmorBonus: 1},
		}
	case "Iron Helmet":
		return &Item{
			Name:       "Iron Helmet",
			Category:   CategoryEquipment,
			Glyph:      '^',
			Color:      constants.ColorPlayer,
			EquipStats: &EquipStats{Slot: SlotHelmet, ArmorBonus: 2},
		}

	// ── Chest ─────────────────────────────────────────────────────────────
	case "Leather Armor":
		return &Item{
			Name:       "Leather Armor",
			Category:   CategoryEquipment,
			Glyph:      '[',
			Color:      constants.ColorLOS,
			EquipStats: &EquipStats{Slot: SlotChest, ArmorBonus: 1},
		}
	case "Chain Mail":
		return &Item{
			Name:       "Chain Mail",
			Category:   CategoryEquipment,
			Glyph:      '[',
			Color:      constants.ColorPlayer,
			EquipStats: &EquipStats{Slot: SlotChest, ArmorBonus: 2},
		}
	case "Plate Armor":
		return &Item{
			Name:       "Plate Armor",
			Category:   CategoryEquipment,
			Glyph:      '[',
			Color:      constants.ColorPlayer,
			EquipStats: &EquipStats{Slot: SlotChest, ArmorBonus: 3, MaxHPBonus: 5},
		}

	// ── Legs ──────────────────────────────────────────────────────────────
	case "Leather Leggings":
		return &Item{
			Name:       "Leather Leggings",
			Category:   CategoryEquipment,
			Glyph:      '[',
			Color:      constants.ColorLOS,
			EquipStats: &EquipStats{Slot: SlotLegs, ArmorBonus: 1},
		}

	// ── Boots ─────────────────────────────────────────────────────────────
	case "Leather Boots":
		return &Item{
			Name:       "Leather Boots",
			Category:   CategoryEquipment,
			Glyph:      '}',
			Color:      constants.ColorLOS,
			EquipStats: &EquipStats{Slot: SlotBoots, ArmorBonus: 1},
		}

	// ── Cape ──────────────────────────────────────────────────────────────
	case "Leather Cape":
		return &Item{
			Name:       "Leather Cape",
			Category:   CategoryEquipment,
			Glyph:      '(',
			Color:      constants.ColorLOS,
			EquipStats: &EquipStats{Slot: SlotCape, ArmorBonus: 1},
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
			EquipStats: &EquipStats{Slot: SlotBracelet, STRBonus: 1},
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
			EquipStats: &EquipStats{Slot: SlotRing, STRBonus: 2},
		}
	}
	return nil
}
