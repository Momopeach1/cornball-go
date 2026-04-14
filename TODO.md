# Features to Add

## Medium Priority (dungeon structure)

**Variable spawn rate** - Mobs are too static, should be more variety (some ranged perhaps) and more quantity since the map has gotten larger. Maybe it should scale with map size?

**Difficulty scaling for monsters** — Right now monster stats are fixed regardless of floor. Add a floor-depth multiplier to HP and Atk in NewMonster. This is separate from variable spawn rate — it ensures late-floor Goblins are still threatening.

**Shop / Merchant NPC** — A special room type (or guaranteed room on certain floors) with an NPC that sells consumables and equipment for gold. Gold currently accumulates with no use; a shop gives it purpose. The simplest model: fixed stock per floor, items shown in the same modal style as inventory.

**Item rarity and affixes** — Add a Rarity tier (Common, Uncommon, Rare, Legendary) to Item. Uncommon+ items get one or two procedurally chosen affixes (e.g. of Flames → +fire damage, of the Bear → +MaxHP). This dramatically expands loot variety without requiring many hand-authored items.

**Cursed items** — Equipment that gives a net benefit (e.g. strong Atk bonus) but with a negative affix (e.g. −Def, or cannot be unequipped until a Scroll of Uncurse is used). Already fits the affix system above; adds meaningful risk to equipping unknown gear.

**Traps** — Hidden floor tiles (mimicking Ground) that trigger on step: Spike (damage), Alarm (wake all monsters on floor), Teleport, Slow. Revealed permanently once triggered or spotted via high Perception (a stat class to add). Gives a reason to move cautiously beyond just FOV.

**Have static vs generated maps** - Maybe a town/starting area. Eventually this will be more structured with somewhat of a loose story.

**Permanant progress** - Should be done AFTER saving is implemented. Some form of permanant progress when a user dies in a run. still unsure if this is going to be a linear game with traditional rouglike elements (think diablo 2) or something more like Slay the Spire where you continuosly have "runs" where usually when a run ends there is some tangible progress that you can take into the next run.

**Rooms and corridors generator** — The current two generators (random walk cave, cellular automata) produce open caverns. A BSP or rooms-and-corridors approach would feel more classically roguelike and give natural chokepoints.

**Doors** — A natural companion to rooms; gives tactical value to corridors.

## Lower Priority (polish / depth)**

**Color/theme variation per floor depth** — Right now all floors are visually identical. Add a Theme field per floor (Cave, Dungeon, Crypt, Fire Caves) that changes wall/floor glyphs and colors. Purely cosmetic but makes descending feel like actual progression.

**FOV-based monster awareness** — Only activate chase AI when the monster can actually see (or has recently seen) the player using the existing FOV system.

**Diagonal movement** — Add yubn / numpad keys. Also update Distance from Manhattan to Chebyshev if diagonals are free moves.

**Save state** — Serialize Game to disk with encoding/gob. Even just auto-save-on-quit / load-on-start makes runs persistent.

**Status effects** — Poison, slow, fear. These can be a simple []Effect slice on Player/Monster that tick each turn.
