package models

import "github.com/Momopeach1/cornball-go/game/constants"

type CharacterClass string

const (
	ClassFighter CharacterClass = "Fighter"
	ClassPaladin CharacterClass = "Paladin"
	ClassRogue   CharacterClass = "Rogue"
	ClassArcher  CharacterClass = "Archer"
	ClassShaman  CharacterClass = "Shaman"
	ClassWizard  CharacterClass = "Wizard"
)

// GrowthProfile defines how a class's core stats increase on level-up.
type GrowthProfile struct {
	STRPerLevel  int
	INTPerLevel  int
	VITPerLevel  int
	DEXPerLevel  int
	ManaPerLevel int
}

// ClassTemplate is the authoritative definition of a class's starting stats and growth.
type ClassTemplate struct {
	Class          CharacterClass
	Description    string
	BaseSTR        int
	BaseINT        int
	BaseVIT        int
	BaseDEX        int
	BaseMana       int
	Growth         GrowthProfile
	StartingItems  []string
	StartingSpells []SpellID
}

// BaseHP returns the starting max HP derived from BaseVIT.
func (t ClassTemplate) BaseHP() int { return 10 + t.BaseVIT*3 }

// CharacterProfile is a resolved snapshot used to initialise a Player.
type CharacterProfile struct {
	Class          CharacterClass
	Name           string
	BaseSTR        int
	BaseINT        int
	BaseVIT        int
	BaseDEX        int
	BaseMana       int
	Growth         GrowthProfile
	StartingItems  []string
	StartingSpells []SpellID
}

var classTemplates = []ClassTemplate{
	{
		Class:       ClassFighter,
		Description: "Pure melee bruiser. Unmatched physical power and endurance.",
		BaseSTR:     8,
		BaseINT:     1,
		BaseVIT:     6,
		BaseDEX:     3,
		BaseMana:    0,
		Growth:      GrowthProfile{STRPerLevel: 2, VITPerLevel: 1},
		StartingItems: []string{
			"Iron Sword", "Chain Mail", "Health Potion",
		},
	},
	{
		Class:       ClassPaladin,
		Description: "Holy warrior blending melee strikes with sacred magic.",
		BaseSTR:     5,
		BaseINT:     5,
		BaseVIT:     5,
		BaseDEX:     2,
		BaseMana:    20,
		Growth:      GrowthProfile{STRPerLevel: 1, INTPerLevel: 1, VITPerLevel: 1, ManaPerLevel: 1},
		StartingItems: []string{
			"Iron Sword", "Iron Shield", "Leather Armor", "Health Potion",
		},
		StartingSpells: []SpellID{SpellHolyBolt},
	},
	{
		Class:       ClassRogue,
		Description: "Mobile skirmisher who exploits speed and precision for critical hits.",
		BaseSTR:     5,
		BaseINT:     1,
		BaseVIT:     4,
		BaseDEX:     7,
		BaseMana:    0,
		Growth:      GrowthProfile{STRPerLevel: 1, DEXPerLevel: 2},
		StartingItems: []string{
			"Dagger", "Scroll of Teleport", "Health Potion",
		},
	},
	{
		Class:       ClassArcher,
		Description: "Ranged specialist who keeps enemies at a deadly distance.",
		BaseSTR:     2,
		BaseINT:     1,
		BaseVIT:     5,
		BaseDEX:     8,
		BaseMana:    0,
		Growth:      GrowthProfile{VITPerLevel: 1, DEXPerLevel: 2},
		StartingItems: []string{
			"Shortbow", "Barbed Arrows", "Leather Cap", "Health Potion",
		},
	},
	{
		Class:       ClassShaman,
		Description: "Bulky caster who weathers punishment while unleashing powerful spells.",
		BaseSTR:     2,
		BaseINT:     6,
		BaseVIT:     7,
		BaseDEX:     1,
		BaseMana:    40,
		Growth:      GrowthProfile{INTPerLevel: 1, VITPerLevel: 2, ManaPerLevel: 2},
		StartingItems: []string{
			"Wand of Sparks", "Leather Armor", "Health Potion",
		},
		StartingSpells: []SpellID{SpellSpark},
	},
	{
		Class:       ClassWizard,
		Description: "Fragile glass cannon — devastating magic, minimal durability.",
		BaseSTR:     1,
		BaseINT:     9,
		BaseVIT:     3,
		BaseDEX:     4,
		BaseMana:    60,
		Growth:      GrowthProfile{INTPerLevel: 3, ManaPerLevel: 2},
		StartingItems: []string{
			"Wand of Sparks", "Scroll of Protection", "Potion of Fortitude",
		},
		StartingSpells: []SpellID{SpellSpark},
	},
}

func ClassTemplates() []ClassTemplate {
	out := make([]ClassTemplate, len(classTemplates))
	copy(out, classTemplates)
	return out
}

func ProfileFromClassTemplate(t ClassTemplate) CharacterProfile {
	items := make([]string, len(t.StartingItems))
	copy(items, t.StartingItems)
	spells := make([]SpellID, len(t.StartingSpells))
	copy(spells, t.StartingSpells)
	return CharacterProfile{
		Class:          t.Class,
		Name:           string(t.Class),
		BaseSTR:        t.BaseSTR,
		BaseINT:        t.BaseINT,
		BaseVIT:        t.BaseVIT,
		BaseDEX:        t.BaseDEX,
		BaseMana:       t.BaseMana,
		Growth:         t.Growth,
		StartingItems:  items,
		StartingSpells: spells,
	}
}

func ClassTemplateByName(name string) (ClassTemplate, bool) {
	for _, t := range classTemplates {
		if string(t.Class) == name {
			return t, true
		}
	}
	return ClassTemplate{}, false
}

func (p CharacterProfile) ClampToGameLimits() CharacterProfile {
	if p.BaseSTR < 1 {
		p.BaseSTR = 1
	}
	if p.BaseINT < 1 {
		p.BaseINT = 1
	}
	if p.BaseVIT < 1 {
		p.BaseVIT = 1
	}
	if p.BaseDEX < 1 {
		p.BaseDEX = 1
	}
	if len(p.StartingItems) > constants.MaxInventorySize {
		p.StartingItems = p.StartingItems[:constants.MaxInventorySize]
	}
	return p
}
