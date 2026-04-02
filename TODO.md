Features to Add (Roguelike Fleshing Out)
High Priority (core loop)

Multiple monster types — NewMonster always creates a Goblin. Add a MonsterDef struct or factory and vary type, glyph, color, HP, Atk, Def by floor depth.
XP and leveling — Award monster.Xp to the player on kill. Add a Level/XP/NextXP to Player and apply stat gains on level-up.
Medium Priority (dungeon structure)

Dungeon floors / stairs — Place a > staircase tile on each floor. Stepping on it calls a modified InitializeMap that increments a floor counter and scales difficulty.
Rooms-and-corridors generator — The current two generators (random walk cave, cellular automata) produce open caverns. A BSP or rooms-and-corridors approach would feel more classically roguelike and give natural chokepoints.
Doors — A natural companion to rooms; gives tactical value to corridors.
Items and inventory — Drop items on monster death using the existing LootTable. Let the player pick them up with a key, maintain an Inventory []Item on Player, and bind a key to use consumables (e.g. health potion).
Lower Priority (polish / depth)

FOV-based monster awareness — Only activate chase AI when the monster can actually see (or has recently seen) the player using the existing FOV system.
Diagonal movement — Add yubn / numpad keys. Also update Distance from Manhattan to Chebyshev if diagonals are free moves.
Seeded runs — Allow entering a seed at start for reproducibility (important for roguelike community sharing).
Save state — Serialize Game to disk with encoding/gob. Even just auto-save-on-quit / load-on-start makes runs persistent.
Status effects — Poison, slow, fear. These can be a simple []Effect slice on Player/Monster that tick each turn.
Auto-explore — A common roguelike convenience key that pathfinds to the nearest unexplored tile.
Post-game replay UX — The replay launches automatically after every session which is jarring. Gate it behind a menu option or --replay flag.