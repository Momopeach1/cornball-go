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

## Debug Mode

```bash
go run -tags=sdl . -debug
```


## Controls

| Key | Action |
|-----|--------|
| Arrow Keys | Move |
| R | Rest (recover health) |
| ESC | Quit |
