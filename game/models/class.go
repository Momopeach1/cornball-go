package models

import "github.com/Momopeach1/cornball-go/game/constants"

type CharacterClass string

const (
	ClassPaladin CharacterClass = "Paladin"
	ClassWizard  CharacterClass = "Wizard"
	ClassRogue   CharacterClass = "Rogue"
	ClassArcher  CharacterClass = "Archer"
)

type GrowthProfile struct {
	HPPerLevel  int
	AtkPerLevel int
	DefPerLevel int
}

type ClassTemplate struct {
	Class         CharacterClass
	Description   string
	BaseHP        int
	BaseAtk       int
	BaseDef       int
	Growth        GrowthProfile
	StartingItems []string
}

type CharacterProfile struct {
	Class         CharacterClass
	Name          string
	BaseHP        int
	BaseAtk       int
	BaseDef       int
	Growth        GrowthProfile
	StartingItems []string
}

var classTemplates = []ClassTemplate{
	{
		Class:       ClassPaladin,
		Description: "Durable frontline fighter with strong defense.",
		BaseHP:      28,
		BaseAtk:     5,
		BaseDef:     3,
		Growth:      GrowthProfile{HPPerLevel: 4, AtkPerLevel: 1, DefPerLevel: 1},
		StartingItems: []string{
			"Iron Sword", "Iron Shield", "Leather Armor", "Health Potion",
		},
	},
	{
		Class:       ClassWizard,
		Description: "Fragile caster with ranged magical offense.",
		BaseHP:      18,
		BaseAtk:     4,
		BaseDef:     1,
		Growth:      GrowthProfile{HPPerLevel: 2, AtkPerLevel: 2, DefPerLevel: 0},
		StartingItems: []string{
			"Wand of Sparks", "Scroll of Protection", "Potion of Fortitude",
		},
	},
	{
		Class:       ClassRogue,
		Description: "Mobile skirmisher with high offense and utility.",
		BaseHP:      22,
		BaseAtk:     6,
		BaseDef:     1,
		Growth:      GrowthProfile{HPPerLevel: 3, AtkPerLevel: 2, DefPerLevel: 0},
		StartingItems: []string{
			"Dagger", "Scroll of Teleport", "Health Potion",
		},
	},
	{
		Class:       ClassArcher,
		Description: "Ranged specialist with bow and strong arrows.",
		BaseHP:      20,
		BaseAtk:     5,
		BaseDef:     1,
		Growth:      GrowthProfile{HPPerLevel: 3, AtkPerLevel: 1, DefPerLevel: 1},
		StartingItems: []string{
			"Shortbow", "Barbed Arrows", "Leather Cap", "Health Potion",
		},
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
	return CharacterProfile{
		Class:         t.Class,
		Name:          string(t.Class),
		BaseHP:        t.BaseHP,
		BaseAtk:       t.BaseAtk,
		BaseDef:       t.BaseDef,
		Growth:        t.Growth,
		StartingItems: items,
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
	if p.BaseHP < 1 {
		p.BaseHP = 1
	}
	p.BaseHP = min(p.BaseHP, 99)
	p.BaseAtk = max(1, p.BaseAtk)
	p.BaseDef = max(0, p.BaseDef)
	if len(p.StartingItems) > constants.MaxInventorySize {
		p.StartingItems = p.StartingItems[:constants.MaxInventorySize]
	}
	return p
}
