Features to Add (Roguelike Fleshing Out)

Medium Priority (dungeon structure)

Rooms-and-corridors generator — The current two generators (random walk cave, cellular automata) produce open caverns. A BSP or rooms-and-corridors approach would feel more classically roguelike and give natural chokepoints.
Doors — A natural companion to rooms; gives tactical value to corridors.

Lower Priority (polish / depth)

FOV-based monster awareness — Only activate chase AI when the monster can actually see (or has recently seen) the player using the existing FOV system.
Diagonal movement — Add yubn / numpad keys. Also update Distance from Manhattan to Chebyshev if diagonals are free moves.
Seeded runs — Allow entering a seed at start for reproducibility (important for roguelike community sharing).
Save state — Serialize Game to disk with encoding/gob. Even just auto-save-on-quit / load-on-start makes runs persistent.
Status effects — Poison, slow, fear. These can be a simple []Effect slice on Player/Monster that tick each turn.
Auto-explore — A common roguelike convenience key that pathfinds to the nearest unexplored tile.
