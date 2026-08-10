package models

import "codeberg.org/anaseto/gruid"

type NPCType string

const (
	NPCMentorPaladin NPCType = "paladin_mentor"
	NPCMentorShaman  NPCType = "shaman_mentor"
	NPCMerchant      NPCType = "merchant"
	NPCPartyMember   NPCType = "party_member"
	NPCSage          NPCType = "sage"
	NPCStash         NPCType = "stash"
)

type NPC struct {
	Pos     gruid.Point
	Type    NPCType
	Glyph   rune
	Name    string
	Greeted bool
	Stock   []MerchantItem  // NPCMerchant only
	Class   CharacterClass  // NPCPartyMember only
}

type npcDef struct {
	glyph       rune
	name        string
	greetMsg    string
	revisitMsg  string
	boonMsg     string
	targetClass CharacterClass
}

var npcDefs = map[NPCType]npcDef{
	NPCMentorPaladin: {
		glyph:       '@',
		name:        "Paladin Mentor",
		greetMsg:    "A holy warrior steps forward: \"Prove your worth and I shall teach you the sacred arts. Paladin unlocked!\"",
		revisitMsg:  "The Paladin Mentor nods: \"May your blade stay true.\"",
		boonMsg:     "The Paladin Mentor blesses your wounds. You are fully restored.",
		targetClass: ClassPaladin,
	},
	NPCMentorShaman: {
		glyph:       '@',
		name:        "Shaman Elder",
		greetMsg:    "An elder shaman speaks solemnly: \"The spirits have guided you here. The ancient ways of the Shaman are yours to walk. Shaman unlocked!\"",
		revisitMsg:  "The Shaman Elder murmurs: \"The spirits watch over you.\"",
		boonMsg:     "The Shaman Elder channels nature's power into you. You are fully restored.",
		targetClass: ClassShaman,
	},
}

func newMentor(pos gruid.Point, t NPCType) *NPC {
	def := npcDefs[t]
	return &NPC{Pos: pos, Type: t, Glyph: def.glyph, Name: def.name}
}

func (m *Game) interactNPC(npc *NPC) {
	if npc.Type == NPCPartyMember {
		m.ClassSwitchPrompt = true
		m.ClassSwitchTarget = npc.Class
		return
	}

	if npc.Type == NPCSage {
		m.Legacy.Open = true
		m.Legacy.Cursor = 0
		m.Legacy.Feedback = ""
		return
	}

	if npc.Type == NPCStash {
		m.Stash.Open = true
		m.Stash.FocusStash = true
		m.Stash.StashCursor = 0
		m.Stash.BagCursor = 0
		m.Stash.StashScroll = 0
		m.Stash.BagScroll = 0
		return
	}

	if npc.Type == NPCMerchant {
		if len(npc.Stock) == 0 {
			m.AddMessage("The merchant shrugs: \"Nothing left to sell.\"")
			return
		}
		m.AddMessage("The merchant grins: \"Welcome, traveller! Browse my wares.\"")
		m.Shop = ShopUI{Open: true, Cursor: 0, Merchant: npc}
		return
	}

	def, ok := npcDefs[npc.Type]
	if !ok {
		m.AddMessage("...")
		return
	}
	if npc.Greeted {
		m.AddMessage("%s", def.revisitMsg)
		return
	}
	npc.Greeted = true
	m.Meta.UnlockClass(def.targetClass)
	if err := SaveMeta(m.Meta); err != nil {
		m.AddMessage("Warning: could not save meta-progress: %v", err)
	}
	m.AddMessage("%s", def.greetMsg)
	m.Player.HP = m.Player.MaxHP
	if m.Player.MaxMana > 0 {
		m.Player.Mana = m.Player.MaxMana
	}
	m.AddMessage("%s", def.boonMsg)
}
