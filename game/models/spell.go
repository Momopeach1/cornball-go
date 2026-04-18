package models

// SpellID is a unique identifier for a spell.
type SpellID string

const (
	SpellSpark    SpellID = "spark"    // single-target magic bolt; Wizard/Shaman/Paladin
	SpellHolyBolt SpellID = "holybolt" // single-target holy bolt; Paladin only
)

// SpellDef defines the static properties of a spell.
type SpellDef struct {
	ID         SpellID
	Name       string
	ManaCost   int
	MaxRange   int
	BaseDamage int // base magic damage before INT scaling
	DmgType    DmgType
}

// SpellRegistry is the authoritative map of all spells in the game.
var SpellRegistry = map[SpellID]SpellDef{
	SpellSpark: {
		ID:         SpellSpark,
		Name:       "Spark",
		ManaCost:   5,
		MaxRange:   9,
		BaseDamage: 3,
		DmgType:    DmgMagic,
	},
	SpellHolyBolt: {
		ID:         SpellHolyBolt,
		Name:       "Holy Bolt",
		ManaCost:   8,
		MaxRange:   7,
		BaseDamage: 4,
		DmgType:    DmgMagic,
	},
}
