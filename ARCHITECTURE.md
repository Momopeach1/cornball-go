# Cornball Architecture & Design Guide

## Gruid Framework Integration

### Model-View-Update Pattern

Cornball uses the Model-View-Update architecture provided by Gruid:

```
┌─────────────────────────────────────────────────────────┐
│                    User Input Event                     │
│                   (Keyboard Input)                      │
└──────────────────┬──────────────────────────────────────┘
                   │
                   ▼
         ┌─────────────────────┐
         │  gruid.MsgKeyDown   │
         └──────────┬──────────┘
                    │
                    ▼
         ┌─────────────────────────────────┐
         │  App.Update(msg) gruid.Effect   │
         │  - Process message              │
         │  - Update GameState             │
         │  - Return optional command      │
         └──────────┬──────────────────────┘
                    │
                    ▼
         ┌─────────────────────────────────┐
         │  App.Draw() gruid.Grid          │
         │  - Render current state         │
         │  - Return updated grid          │
         └──────────┬──────────────────────┘
                    │
                    ▼
         ┌─────────────────────────────────┐
         │    tcell Driver Rendering       │
         │    (Flush to terminal)          │
         └─────────────────────────────────┘
```

## Component Interaction Diagram

```
┌──────────────────────────────────────────────────────────────┐
│                         App (main.go)                        │
│  - Implements gruid.Model                                    │
│  - Holds GameState reference                                 │
│  - Handles Update() and Draw()                               │
└────────────────┬─────────────────────────────┬───────────────┘
                 │                             │
        Update() │                             │ Draw()
                 │                             │
                 ▼                             ▼
    ┌────────────────────────┐    ┌──────────────────────────┐
    │     GameState          │    │    Render to Grid        │
    │  (game/game.go)        │    │                          │
    │                        │    │ - Draw map tiles         │
    │ - Player               │    │ - Draw entities          │
    │ - Monsters             │    │ - Draw UI panel          │
    │ - Map                  │    │ - Draw status messages   │
    │ - Turn logic           │    │                          │
    └────┬────────┬──────┬───┘    └──────────────────────────┘
         │        │      │
         ▼        ▼      ▼
    ┌────────┬────────┬──────────┐
    │ Player │Monsters│  Map     │
    │        │        │          │
    │ - HP   │ - AI   │ - Tiles  │
    │ - XP   │ - HP   │ - Walls  │
    │ - Lvl  │ - Pos  │ - Ents   │
    └────────┴────────┴──────────┘
```

## Entity System

### Entity Hierarchy

```
Entity (game/entity.go)
├── Fields
│   ├── ID: int
│   ├── Type: EntityType (Player, Monster, Item)
│   ├── Position: gruid.Point
│   ├── Rune: rune (display character)
│   ├── HP: int (current health)
│   ├── MaxHP: int (maximum health)
│   ├── AttackPow: int (damage dealt)
│   └── DefensePw: int (damage reduction)
│
├── Methods
│   ├── Move(pos)
│   ├── TakeDamage(damage) int
│   └── IsAlive() bool
│
├── Player (game/player.go)
│   ├── Additional Fields
│   │   ├── Inventory: []Item
│   │   ├── Level: int
│   │   └── Experience: int
│   │
│   └── Additional Methods
│       ├── CalculateAttack() int
│       ├── GainExperience(amount)
│       └── LevelUp()
│
└── Monster (game/monster.go)
    ├── Additional Fields
    │   └── AI: AIBehavior (Wander, Hunt)
    │
    └── Additional Methods
        ├── Update(playerPos) gruid.Point
        ├── moveToward(target)
        ├── moveRandom()
        └── manhattanDistance(a, b) int
```

## Game State Management

### Turn Sequence

```
Player Input
    ↓
HandleInput() processes key
    ↓
Player moves (if valid)
    ↓
Monster AI updates
    ├→ Move monsters
    └→ Check collisions
    ↓
Check combat
    ├→ Player vs monster
    ├→ Monster vs player
    └→ Award XP if monster dies
    ↓
Check win/lose conditions
    ↓
Update turn counter
```

### Game State Fields

```go
type GameState struct {
    Player   *Player      // Player character
    Monsters []*Monster   // All active monsters
    Map      *GameMap     // Game world
    Turn     int          // Turn counter
    Status   string       // Game status text
    Message  string       // Last action message
    GameOver bool         // Game over flag
    Won      bool         // Victory flag
    Seed     int64        // Random seed for reproducibility
}
```

## Rendering System

### Grid Coordinate System

```
(0,0) ──────────────────────────────→ X
 │
 │     Visible Game Area
 │     (80x24 default)
 │     ┌──────────────────┐
 │     │  Map and Entities│
 │     └──────────────────┘
 │
 │     Status Area
 ▼     (below game area)
 Y
```

### Rendering Order

1. **Background**: Fill with spaces
2. **Map**: Draw tiles (walls '#', floor '.')
3. **Entities**: Draw on top (player '@', monsters 'go D', etc.)
4. **UI Panel**: Draw stats and messages below

### Camera System

The game uses a centered camera following the player:

```go
GetVisibleArea() returns:
- startX: camera position X
- startY: camera position Y
- viewWidth: 80 cells
- viewHeight: 24 cells

Map rendering: iterate from (startX, startY) for view dimensions
UI rendering: draws below at y = viewHeight + 1
```

## Monster AI System

### AIBehavior States

```
AIWander (default):
    ├→ Random direction selection
    ├→ Move randomly if no player threat
    └→ No combat initiation

AIHunt (triggered):
    ├→ Distance check: if < 8 tiles to player
    ├→ Move toward player
    └→ Combat on collision
```

### Monster Spawning

In `NewGameState()`:
- Random number of monsters (2-3)
- Random monster types
- Random valid spawn positions
- Placed on map without overlap

## Map System

### Dungeon Generation

Current implementation (game/map.go):

```go
generateDungeon():
    ├→ Create border walls
    ├→ Add random interior walls (5% of map)
    └→ All other tiles are walkable floors
```

Features:
- **Walkability checking**: IsWalkable(pos) bool
- **Entity placement**: CanMoveTo(pos, entity) bool
- **Collision detection**: GetEntityAt(pos) *Entity
- **Exploration**: SetExplored(pos) for FOV later

### Tile System

```go
type Tile struct {
    Rune     rune        // Display character
    Walkable bool        // Can move here?
    Explored bool        // Has player seen this?
    Entity   *Entity     // Occupying entity (if any)
}
```

## Combat System

### Damage Calculation

```go
actualDamage := max(1, attackerAttack - defenderDefense)

// Applies to both player and monsters
// Prevents overpowered defense stats
// Minimum damage ensures progress
```

### Combat Flow

```
Player moves into monster:
    ├→ Collision detected
    ├→ Player deals damage to monster
    ├→ Monster HP reduced
    ├→ If monster dies: Grant XP, remove from game
    └→ Message displayed to player

Monster occupies player tile:
    ├→ During updateMonsters()
    ├→ Monster deals damage to player
    ├→ Player HP reduced
    ├→ If player dies: Game Over
    └→ Message displayed to player
```

## Input Processing

### Key Binding System

```go
gruid.KeyArrowUp    → Move North (Y-1)
gruid.KeyArrowDown  → Move South (Y+1)
gruid.KeyArrowLeft  → Move West (X-1)
gruid.KeyArrowRight → Move East (X+1)
gruid.KeyRune 'r'   → Rest (heal)
gruid.KeyEscape     → Quit

// Extensible: Can add more keys in HandleInput()
```

### Input Validation

Before applying movement:
1. Check bounds
2. Check walkability
3. Check entity collision
4. Resolve collision (combat or pass)

## Data Flow Examples

### Example 1: Player Movement

```
User presses → (right arrow)
    ↓
gruid dispatches MsgKeyDown{Key: KeyArrowRight}
    ↓
App.Update() receives message
    ↓
gs.HandleInput(key) called
    ↓
Switch on KeyArrowRight:
    newPos.X++
    ↓
Check gs.Map.CanMoveTo(newPos, player)
    ├→ Check IsWalkable
    ├→ Check no entity blocking
    └→ Return true/false
    ↓
If valid:
    ├→ Update player position
    ├→ Update monster positions
    ├→ Increment turn counter
    └→ Set message "You move."
    ↓
App.Draw() called
    ↓
Render updated grid
```

### Example 2: Combat

```
Player moves into monster tile
    ↓
MapGetEntityAt(newPos) returns *Monster
    ↓
Call gs.attackEntity(player, monster)
    ↓
Calculate damage:
    damage := player.AttackPow
    actual := monster.TakeDamage(damage)
    ↓
If monster HP ≤ 0:
    ├→ Monster is dead
    ├→ Grant 25 XP to player
    ├→ Message "Enemy defeated!"
    └→ Monster remains on map but inactive
    ↓
Draw() shows dead monster still visible
```

## Performance Considerations

### Grid Operations
- Grid updates are O(width × height) but optimized by Gruid
- Only affected cells are re-rendered to terminal
- Fill operations are fast

### Entity Updates
- Monster AI: O(n_monsters) per turn
- Collision detection: O(1) with entity map
- Movement validation: O(1)

### Map Generation
- Current: O(width × height × wall_count)
- Could be optimized with better algorithms

## Extension Points

### Easy to Add:
1. More monster types (update MonsterType and stats)
2. Player abilities (add methods to Player)
3. Items and inventory (use Player.Inventory)
4. Status effects (add fields to Entity)
5. Different dungeon levels

### Moderate Complexity:
1. Advanced map generation (cellular automata, BSP)
2. Pathfinding (A*, Dijkstra)
3. Field of view (ray casting)
4. Save/load system
5. Multiple map types

### High Complexity:
1. Multiplayer (networking)
2. Advanced combat (tactical elements)
3. Procedural content (infinite dungeons)
4. Modding system
5. Graphics (integrate with SDL or Raylib)

## Testing Strategy

### Unit Testing
- Monster AI logic
- Combat damage calculations
- Map generation
- Pathfinding

### Integration Testing
- Full game loop
- Player → Monster interactions
- Map transitions
- Win/lose conditions

### Manual Testing
- Play the game
- Test edge cases
- Check terminal rendering
- Verify monster behaviors
