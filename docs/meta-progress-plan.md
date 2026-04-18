# Meta-Progress Plan: Class Discovery + Echo Shards

## Overview

Two core pillars:
1. **Class Discovery** — Paladin and Shaman are unlocked by finding mentor NPCs deep in the dungeon. One-time world encounter, permanent unlock.
2. **Echo Shards** — A meta-currency dropped by elite/boss monsters. Persists across runs. Spent at a "Legacy" title-screen menu on permanent minor upgrades.

---

## Step 1 — MetaProgress foundation (`meta.go`)

New file: `game/models/meta.go`

```go
type RunResult struct {
    Class          CharacterClass
    FloorReached   int
    MonstersKilled int
    KilledBy       string
    EchoEarned     int
}

type MetaProgress struct {
    Version         int
    TotalRuns       int
    BestFloor       int
    EchoShards      int               // spendable balance
    UnlockedClasses []CharacterClass  // Paladin/Shaman added here on discovery
    Upgrades        map[UpgradeID]int // upgrade → current level
    RecentRuns      []RunResult       // last 10 for display
}
```

- Saved to `meta.gob` alongside `run.gob` (never deleted)
- Functions: `LoadMeta()`, `SaveMeta(*MetaProgress)`, `RecordRun(result, meta)`
- `Game` gets a `Meta *MetaProgress` field — loaded once at startup, updated on run end

---

## Step 2 — Echo shards in-run + transfer on death

- Add `EchosThisRun int` to `Game`
- Introduce a `Champion bool` flag on `Monster` — elites drop 1–3 shards on kill
- Floor milestone monsters (boss at floors 5, 10, 15…) guarantee 5 shards
- On player death:
  1. Call `RecordRun` — appends `RunResult` to `Meta.RecentRuns`, updates `BestFloor`/`TotalRuns`
  2. Add `EchosThisRun` to `Meta.EchoShards`
  3. Call `SaveMeta`
  4. Call `DeleteRunSave` — run.gob is only deleted here, after its contribution is banked

---

## Step 3 — NPC entity + mentor system

New file: `game/models/npc.go`

```go
type NPCType string

const (
    NPCMentorPaladin NPCType = "paladin_mentor"
    NPCMentorShaman  NPCType = "shaman_mentor"
    // NPCMerchant   NPCType = "merchant"  // future
)

type NPC struct {
    Pos     gruid.Point
    Type    NPCType
    Glyph   rune
    Name    string
    Greeted bool
}
```

- `Game` gets `NPCs []*NPC` and `NPCPositions map[gruid.Point]*NPC`
- Add NPCs to `FloorState` and `SavedFloorState` for save/load

Floor spawning rules (in `floor.go`):
- Paladin mentor: floors 4–6, spawns only if `ClassPaladin` not in `Meta.UnlockedClasses`
- Shaman mentor: floors 7–9, spawns only if `ClassShaman` not in `Meta.UnlockedClasses`

Interaction: walking into an NPC triggers dialogue + effect instead of combat.
- Mentor: unlocks the class in `MetaProgress`, gives a mid-run boon (e.g. full heal), saves meta immediately

---

## Step 4 — Legacy menu (title screen)

New title option: **"Legacy"** (after Options, before Quit)

6 starting upgrades:

| UpgradeID             | Description                       | Max Level | Cost/level |
|-----------------------|-----------------------------------|-----------|------------|
| `starting_potion`     | Start with a Health Potion        | 1         | 5 shards   |
| `starting_gold`       | +10 starting gold                 | 3         | 4 shards   |
| `starting_hp`         | +5 starting MaxHP                 | 3         | 8 shards   |
| `extra_fov`           | FOV radius +1                     | 2         | 10 shards  |
| `identify_one`        | One random item identified        | 1         | 6 shards   |
| `echo_find_rate`      | Echo shard find rate +10%         | 2         | 12 shards  |

UI: navigable list showing current level, cost, and current shard balance.

---

## Step 5 — Apply upgrades to new runs

In `restart()` or `ApplyCharacterProfile`, read `Meta.Upgrades` and apply bonuses.
This is the only place upgrades touch live gameplay — everything else is meta-layer only.

---

## World "aliveness" backlog (separate from meta-progress)

Lower priority but noted for future reference:

- **Merchant NPC** on every 3rd floor — economy, buy-or-save decisions
- **Milestone bosses** on floors 5, 10, 15 — named monsters, guaranteed drops, run rhythm
- **Floor themes** — change monster roster + tile color per depth band (cave → ruins → ???)
- **Interactive tiles** — shrines/altars for random boon or curse
- **Flavor text** — item descriptions, boss death messages, floor entry lines

---

## Build order

1. `meta.go` — structs, load/save, RecordRun
2. Wire death → RecordRun → save meta → delete run.gob
3. Echo shard drops on elites (Champion monster flag)
4. NPC entity + floor spawning + mentor interaction
5. Legacy menu UI + upgrade application at run start
