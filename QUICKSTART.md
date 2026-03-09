# Cornball Roguelike - Getting Started Guide

## Overview

Cornball is a turn-based roguelike game written in Go using the [Gruid](https://codeberg.org/anaseto/gruid) framework. This guide will help you understand the architecture and get started with development.

## Building and Running

### Prerequisites
- Go 1.20 or later
- No external dependencies beyond what's in `go.mod` (Gruid and tcell)

### Build
```bash
cd /Users/pantsuki/Github/cornball-go
go build -o cornball
```

### Run
```bash
./cornball
```

## Project Architecture

### Core Game Loop

The application follows the **Elm Architecture** pattern:

1. **Messages** → **Update** → **State** → **Draw** → **Render**

```
User Input (Keyboard)
         ↓
MsgKeyDown Message
         ↓
App.Update() - processes input & updates GameState
         ↓
App.Draw() - renders state to grid
         ↓
Driver renders to terminal
```

### File Structure Explained

```
├── main.go              # Application driver and Gruid integration
│   ├── App struct       # Implements gruid.Model interface
│   ├── Update()         # Processes messages (keyboard input)
│   └── Draw()           # Renders game state to grid
│
├── game/
│   ├── game.go          # GameState - overall game logic
│   ├── entity.go        # Base Entity system with stats
│   ├── player.go        # Player character implementation
│   ├── monster.go       # Monster AI and behavior
│   ├── map.go           # Dungeon map generation
│   └── input.go         # Input handler utilities
│
├── go.mod              # Module definition
└── README.md           # Project documentation
```

## Key Components

### 1. App (main.go)
The bridge between Gruid and your game logic. Implements two critical methods:
- **Update(msg gruid.Msg) gruid.Effect**: Processes input and updates game state
- **Draw() gruid.Grid**: Returns the rendered game grid

### 2. GameState (game/game.go)
Central game logic manager:
- Manages player, monsters, and map
- Handles turn logic and combat
- Tracks game status (running/game over/won)

### 3. Entity System (game/entity.go)
Base class for all interactive objects:
```go
type Entity struct {
    Position  gruid.Point  // 2D position
    Rune      rune         // ASCII character to display
    HP, MaxHP int          // Health points
    AttackPow int          // Damage dealt
    DefensePw int          // Damage reduction
}
```

### 4. Player (game/player.go)
Extends Entity with:
- Inventory system
- Experience and leveling
- Stat progression

### 5. Monster (game/monster.go)
Enemy entities with AI:
- **Wander**: Random movement when far from player
- **Hunt**: Chase player when within 8 tiles

### 6. GameMap (game/map.go)
Dungeon generation and management:
- Tile-based map with walls and floors
- Entity placement and collision detection
- Walkability checking

## Game Mechanics

### Combat
1. Move into a monster → automatic attack
2. Damage = Attacker's Attack - Defender's Defense (minimum 1)
3. Defeating monsters grants XP

### Leveling
- Gain 25 XP per monster defeated
- Level up every 100 XP
- Stats increase: HP +20, Attack +3, Defense +1

### Map
- Randomly generated with walls and corridors
- Monsters spawn at game start
- Player can explore and engage enemies

## Adding Features

### Adding a New Monster Type

1. Update `game/monster.go`:
```go
// In MonsterType constants
const (
    MonsterGoblin MonsterType = iota
    MonsterOrc
    MonsterDragon
    MonsterLich    // NEW
)

// In monsterStats
MonsterLich: {rune: 'L', hp: 60, attack: 12, defense: 2},
```

2. Use in `game/game.go`:
```go
monsterType := MonsterType(rand.Intn(4)) // Now 0-3 instead of 0-2
```

### Adding a Player Ability

1. Add method to `Player` in `game/player.go`:
```go
func (p *Player) PowerAttack() int {
    return p.AttackPow * 2 // Double damage
}
```

2. Handle input in `game/game.go` HandleInput:
```go
case gruid.KeyRune:
    if key.Rune == 'a' || key.Rune == 'A' {
        gs.Player.PowerAttack()
        turnTaken = true
    }
```

### Improving Map Generation

In `game/map.go`, the `generateDungeon()` method currently creates random walls. Replace with:
- Binary Space Partitioning (BSP)
- Cellular Automata
- Recursive Backtracker
- Or integrate Gruid's `rl` package utilities

## Gruid API Quick Reference

### Key Types

```go
// 2D Point
type Point struct {
    X, Y int
}

// A single grid cell
type Cell struct {
    Rune rune
    // Color fields available but unused in our implementation
}

// The game grid
type Grid interface {
    Set(Point, Cell)      // Set a cell
    At(Point) Cell        // Get a cell
    Size() Point          // Get dimensions
    Fill(Cell)            // Fill entire grid
    Slice(Range) Grid     // Get sub-grid
}

// Message types
type MsgKeyDown struct {
    Key Key
}
```

### Common Key Constants
```go
gruid.KeyArrowUp, Down, Left, Right
gruid.KeyEscape
gruid.KeyEnter
gruid.KeyRune  // For character input (check key.Rune)
```

### Effects (For Advanced Use)
```go
gruid.End()              // Quit the game
gruid.Cmd(func() Msg)    // Command that produces a message
gruid.Sub(func() {})     // Subscription for async events
```

## Controls Reference

| Key | Action |
|-----|--------|
| Arrow Keys | Move player |
| R | Rest (recover health) |
| ESC | Quit |

## Tips for Development

1. **Recompile after changes**: `go build -o cornball`
2. **Check build errors**: `go build` will show all compile issues
3. **Use the game loop**: All state changes go through `Update()`
4. **Separation of concerns**: Logic in `game/`, rendering in `main.go`
5. **Test monsters**: Create a test in a new file to verify AI
6. **Performance**: The grid-based system is fast; optimize map generation if needed

## Next Steps

1. **Run the game**: `./cornball` and test movement and combat
2. **Modify monsters**: Change their stats or behaviors in `game/monster.go`
3. **Add features**: Items, spells, multiple levels, boss fights
4. **Expand the map**: Implement better dungeon generation
5. **Polish UI**: Add colors, animations, or ASCII art

## Troubleshooting

### Game won't compile
```bash
go mod tidy  # Fix dependencies
go clean     # Clear build cache
go build     # Try again
```

### Monsters not moving
Check `game/game.go` `updateMonsters()` - ensure it's called after each player move

### Terminal issues
The tcell driver should handle most terminals. If you see rendering issues:
- Check terminal size (needs at least 100x50)
- Try a different terminal emulator
- Ensure TERM environment variable is set

## Resources

- [Gruid Documentation](https://codeberg.org/anaseto/gruid)
- [Gruid Examples](https://pkg.go.dev/codeberg.org/anaseto/gruid)
- [Roguelike Development](https://www.roguebasin.com/)
- [Go Documentation](https://golang.org/doc/)
