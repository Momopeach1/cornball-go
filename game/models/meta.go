package models

import (
	"encoding/gob"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"codeberg.org/anaseto/gruid"
)

const metaVersion = 1
const maxRecentRuns = 10

type UpgradeID string

const (
	UpgradeStartingPotion UpgradeID = "starting_potion"
	UpgradeStartingGold   UpgradeID = "starting_gold"
	UpgradeStartingHP     UpgradeID = "starting_hp"
	UpgradeExtraFOV       UpgradeID = "extra_fov"
	UpgradeIdentifyOne    UpgradeID = "identify_one"
	UpgradeEchoFindRate   UpgradeID = "echo_find_rate"
)

type UpgradeDef struct {
	ID           UpgradeID
	Name         string
	Description  string
	MaxLevel     int
	CostPerLevel int
}

var UpgradeCatalog = []UpgradeDef{
	{UpgradeStartingPotion, "Survivor's Stash", "Start each run with a Health Potion.", 1, 5},
	{UpgradeStartingGold, "Old Coin Purse", "+10 starting gold.", 3, 4},
	{UpgradeStartingHP, "Seasoned Body", "+5 starting Max HP.", 3, 8},
	{UpgradeExtraFOV, "Keen Eyes", "FOV radius +1.", 2, 10},
	{UpgradeIdentifyOne, "Scholar's Notes", "One random item starts identified.", 1, 6},
	{UpgradeEchoFindRate, "Echo Sense", "Echo shard find rate +10%.", 2, 12},
}

type RunResult struct {
	Class          CharacterClass
	FloorReached   int
	MonstersKilled int
	KilledBy       string
	EchoEarned     int
}

// PartyMember stores the persistent state of a hero between runs.
// Equipment survives death; Inventory does not.
type PartyMember struct {
	Class     CharacterClass
	Level     int
	XP        int
	NextXP    int
	MaxHP     int
	MaxMana   int
	Equipment map[EquipSlot]*Item
}

type MetaProgress struct {
	Version            int
	TotalRuns          int
	BestFloor          int
	EchoShards         int
	UnlockedClasses    []CharacterClass
	Upgrades           map[UpgradeID]int
	RecentRuns         []RunResult
	InOverworld          bool
	OverworldPlayerPos   gruid.Point
	Party                map[CharacterClass]*PartyMember
	HasSeenOverworldTip  bool
	Stash                []*Item
}

// defaultUnlockedClasses is the starting set — Paladin and Shaman are locked until discovered.
var defaultUnlockedClasses = []CharacterClass{
	ClassFighter, ClassRogue, ClassArcher, ClassWizard,
}

func defaultMeta() *MetaProgress {
	return &MetaProgress{
		Version:         metaVersion,
		UnlockedClasses: append([]CharacterClass(nil), defaultUnlockedClasses...),
		Upgrades:        make(map[UpgradeID]int),
		Party:           make(map[CharacterClass]*PartyMember),
	}
}

func metaSavePath() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "cornball-go", "meta.gob"), nil
}

func LoadMeta() (*MetaProgress, error) {
	p, err := metaSavePath()
	if err != nil {
		return defaultMeta(), nil
	}
	f, err := os.Open(p)
	if errors.Is(err, os.ErrNotExist) {
		return defaultMeta(), nil
	}
	if err != nil {
		return nil, err
	}
	defer f.Close()

	var meta MetaProgress
	if err := gob.NewDecoder(f).Decode(&meta); err != nil {
		return nil, fmt.Errorf("corrupt meta save: %w", err)
	}
	if meta.Upgrades == nil {
		meta.Upgrades = make(map[UpgradeID]int)
	}
	if meta.Party == nil {
		meta.Party = make(map[CharacterClass]*PartyMember)
	}
	return &meta, nil
}

func SaveMeta(meta *MetaProgress) error {
	p, err := metaSavePath()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(p), 0755); err != nil {
		return err
	}
	f, err := os.Create(p)
	if err != nil {
		return err
	}
	defer f.Close()
	return gob.NewEncoder(f).Encode(meta)
}

// RecordRun appends the result to meta's history and updates aggregate stats.
// Incrementing EchoShards is left to the caller so this stays testable.
func RecordRun(result RunResult, meta *MetaProgress) {
	meta.TotalRuns++
	if result.FloorReached > meta.BestFloor {
		meta.BestFloor = result.FloorReached
	}
	meta.RecentRuns = append(meta.RecentRuns, result)
	if len(meta.RecentRuns) > maxRecentRuns {
		meta.RecentRuns = meta.RecentRuns[len(meta.RecentRuns)-maxRecentRuns:]
	}
}

// HasClass reports whether the class is currently unlocked.
func (meta *MetaProgress) HasClass(c CharacterClass) bool {
	for _, uc := range meta.UnlockedClasses {
		if uc == c {
			return true
		}
	}
	return false
}

// UnlockClass adds the class to UnlockedClasses if it isn't already present.
func (meta *MetaProgress) UnlockClass(c CharacterClass) {
	if !meta.HasClass(c) {
		meta.UnlockedClasses = append(meta.UnlockedClasses, c)
	}
}
