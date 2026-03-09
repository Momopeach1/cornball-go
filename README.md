# Cornball - A Roguelike Game in Go

A terminal-based roguelike game built with [Gruid](https://codeberg.org/anaseto/gruid) and [tcell](https://github.com/gdamore/tcell).

## Features

- **Turn-based combat system**: Strategic gameplay with monsters that have AI behaviors
- **Entity system**: Players, monsters, and items with stats (HP, Attack, Defense)
- **Procedural dungeon generation**: Randomly generated levels with walls and corridors
- **Player progression**: Level up system with experience points and stat increases
- **Monster AI**: Simple hunt/wander behaviors for dynamic encounters
- **Real-time status display**: See your stats and game messages

## Building

```bash
go build -tags=sdl
```

## Running

```bash
go run -tags=sdl .
```

## Controls

| Key | Action |
|-----|--------|
| Arrow Keys | Move |
| R | Rest (recover health) |
| ESC | Quit |

## Game Mechanics

### Combat
- Attack enemies by moving into them
- Damage is reduced by the defender's Defense stat
- Defeating monsters grants experience points

### Progression
- Gain experience by defeating monsters
- Level up every 100 XP
- Each level increases HP, Attack, and Defense

### Map
- Navigate procedurally generated dungeons
- Walls block movement
- Explore and defeat monsters

## Project Structure

```
├── main.go                 # Application driver and UI rendering
├── game/
│   ├── game.go            # Core game state and logic
│   ├── entity.go          # Base entity system
│   ├── player.go          # Player character and inventory
│   ├── monster.go         # Monsters and AI behaviors
│   ├── map.go             # Dungeon generation and map logic
│   └── input.go           # Input handling
└── go.mod                 # Module definition
```

## Architecture

### Game Flow
1. **Initialization**: Create game state with map, player, and monsters
2. **Input Processing**: Handle player keyboard input
3. **Game Update**: Process monster AI and resolve actions
4. **Rendering**: Draw the viewport and UI

### Key Components

- **GameState**: Manages overall game state, turn tracking, and win/lose conditions
- **Entity**: Base class for all interactive objects with combat stats
- **Player**: Player character with inventory and progression
- **Monster**: Enemy entities with AI behaviors (hunt/wander)
- **GameMap**: Dungeon representation with tile and entity placement

## Future Enhancements

- [ ] More dungeon generation algorithms (BSP, cellular automata)
- [ ] Item system and equipment
- [ ] Special abilities and spells
- [ ] Multiple dungeon levels
- [ ] Save/load system
- [ ] Sound effects
- [ ] Enhanced graphics and animations
- [ ] Boss encounters
- [ ] Difficulty levels
