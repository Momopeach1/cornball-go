# Features to Add

## High Priority (world feel + run rhythm)

**Milestone bosses** — Named, hand-tuned monsters on floors 5, 10, and 15. Guaranteed drops, unique colors/glyphs. Gives the run a sense of pacing and payoff.

**Floor themes** — A Theme field per floor (Cave → Ruins → Crypt → ???) that adjusts wall/floor glyphs, tile colors, and monster roster. Makes descending feel like actual progression rather than the same room deeper down.

**Interactive tiles** — Shrines and altars: step on one for a random boon (heal, buff, shard) or curse (debuff, monster spawn). Gives a reason to explore rather than beeline the stairs.

**Flavor text** — Item descriptions, boss death messages, floor entry lines. Small but makes the world feel authored rather than procedural.

---

## Medium Priority (dungeon structure)

**Item rarity and affixes** — Add a Rarity tier (Common, Uncommon, Rare, Legendary) to Item. Uncommon+ items roll one or two affixes (e.g. *of Flames* → +fire damage, *of the Bear* → +MaxHP). Expands loot variety without requiring many hand-authored items.

**Cursed items** — Equipment with a net benefit but a hidden cost (e.g. strong Atk bonus but cannot be unequipped until a Scroll of Uncurse is used). Fits naturally on top of the affix system; adds risk to equipping unknown gear.

**Traps** — Hidden floor tiles that trigger on step: Spike (damage), Alarm (wake all monsters), Teleport, Slow. Revealed once triggered or spotted. Gives a reason to move cautiously beyond FOV.

**Rooms and corridors generator** — The current generators (random walk cave, cellular automata) produce open caverns. A BSP or rooms-and-corridors approach would feel more classically roguelike and produce natural chokepoints for tactical play.

**Doors** — A natural companion to rooms; gives corridors tactical value.

**Static / structured maps** — A town or starting area, eventually tied to a loose story. Intended as a long-term direction (think Diablo 2 town hubs rather than pure Slay the Spire runs).

---

## Lower Priority (polish / depth)

**Diagonal movement** — Add yubn / numpad keys. Update `utils.Distance` from Manhattan to Chebyshev if diagonals cost the same as cardinals.

**Status effects** — Poison, slow, fear. A simple `[]Effect` slice on Player and Monster that ticks each turn. Enables more interesting combat interactions.
