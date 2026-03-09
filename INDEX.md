# Cornball Roguelike - Project Index

## 📚 Documentation Files

Start here based on your goal:

### For Players
- **[README.md](README.md)** - What is Cornball? Features and overview
- **[Controls Reference](README.md#controls)** - How to play

### For First-Time Developers  
- **[QUICKSTART.md](QUICKSTART.md)** - How to build and run
- **[SETUP_COMPLETE.md](SETUP_COMPLETE.md)** - What was built and how to use it

### For Understanding the Code
- **[ARCHITECTURE.md](ARCHITECTURE.md)** - How it all works
  - Component diagrams
  - Data flow examples
  - Entity system hierarchy
  - Game loop explanation

### For Contributing
- **[DEVELOPMENT.md](DEVELOPMENT.md)** - What to build next
  - Feature checklist
  - Known issues
  - Roadmap and priorities
  - Testing strategies

## 💻 Source Code Files

### Game Files (game/ package)
```
game/
├── entity.go      - Base entity system (all objects inherit from this)
├── player.go      - Player character with inventory and leveling
├── monster.go     - Monsters with AI behaviors
├── map.go         - Dungeon generation and map management
├── game.go        - Central game state and logic
└── input.go       - Input handling utilities
```

### Application Files
```
main.go            - Gruid integration and terminal rendering
go.mod             - Go module definition and dependencies
```

## 🎯 Quick Navigation

### I want to...

**...play the game**
→ Run: `./cornball` or `go run main.go`

**...understand the architecture**
→ Read: ARCHITECTURE.md → then look at game/game.go

**...add a new feature**
→ Read: DEVELOPMENT.md → find your feature in the checklist → code it up

**...understand a specific component**
- Player system: game/player.go
- Monster AI: game/monster.go  
- Map generation: game/map.go
- Rendering: main.go
- Combat: game/game.go (attackEntity function)
- Game state: game/game.go (GameState struct)

**...modify how something works**
- Change monster stats: game/monster.go (monsterStats map)
- Add a new ability: game/player.go (add method + game/game.go HandleInput)
- Better dungeon: game/map.go (generateDungeon function)
- New monster type: game/monster.go (add to MonsterType + stats)
- Different UI: main.go (Draw function)

**...fix a bug**
→ Read: DEVELOPMENT.md (Known Issues & TODOs section)

**...understand the game loop**
→ ARCHITECTURE.md → Model-View-Update Pattern section

## 📊 Project Statistics

- **Total Lines of Code**: ~717 lines
- **Total Files**: 13 (6 Go files, 7 documentation files)
- **Documentation**: 4 comprehensive guides
- **Binary Size**: 4.0 MB
- **Dependencies**: 2 (Gruid, tcell)

## 🔧 Building and Running

### Build
```bash
cd /Users/pantsuki/Github/cornball-go
go build -o cornball
```

### Run
```bash
./cornball
```

### Rebuild after changes
```bash
go build -o cornball && ./cornball
```

## 📖 Reading Order

For best understanding, read in this order:

1. **SETUP_COMPLETE.md** (5 min) - Overview of what was built
2. **QUICKSTART.md** (15 min) - How to build and play
3. **main.go** (10 min) - How Gruid integration works
4. **game/game.go** (15 min) - Central game logic
5. **game/entity.go** (5 min) - Base system
6. **game/player.go** + **game/monster.go** (10 min) - Game objects
7. **ARCHITECTURE.md** (30 min) - Deep dive into systems
8. **DEVELOPMENT.md** (10 min) - What to build next

**Total**: ~90 minutes to understand everything

## 🎮 Gameplay Quick Guide

### Objective
Defeat monsters, gain experience, and survive!

### Controls
| Key | Action |
|-----|--------|
| Arrow Keys | Move around |
| R | Rest (recover health) |
| ESC | Quit |

### Mechanics
- **Combat**: Move into a monster to attack
- **Leveling**: Defeat monsters to gain XP
- **Stat Growth**: Level up to increase HP, Attack, and Defense
- **Game Over**: Your HP reaches 0
- **Victory**: Depends on how you define winning!

## 🚀 Getting Started

### First Time?
1. Read SETUP_COMPLETE.md
2. Run: `./cornball`
3. Play for 5 minutes
4. Read QUICKSTART.md

### First Code Change?
1. Open game/monster.go
2. Find `monsterStats` map
3. Change a goblin's HP from 10 to 50
4. Run: `go build -o cornball && ./cornball`
5. See the change in-game!

### Want to Contribute?
1. Read ARCHITECTURE.md
2. Review DEVELOPMENT.md checklist
3. Pick a feature
4. Implement it
5. Test it
6. Commit and push

## 📁 File Descriptions

### Documentation (Read These!)
- **README.md** - Project overview, features, controls, future enhancements
- **QUICKSTART.md** - How to build, run, controls, development tips
- **SETUP_COMPLETE.md** - What was built, how to use it, next steps
- **ARCHITECTURE.md** - Detailed system design, diagrams, data flow
- **DEVELOPMENT.md** - Checklist, roadmap, known issues, metrics

### Core Game (Understand These)
- **main.go** - Bridges Gruid and your game; implements Model interface
- **game/game.go** - Central GameState, turn logic, combat, win/lose conditions
- **game/entity.go** - Base class for all entities (HP, attack, defense)
- **game/player.go** - Player character with inventory and leveling
- **game/monster.go** - Monsters with AI (hunt/wander behaviors)
- **game/map.go** - Map generation, tiles, collision detection
- **game/input.go** - Input handling and key bindings

### Configuration
- **go.mod** - Go module with Gruid and tcell dependencies

## 🎓 Learning Resources

In this project:
- Gruid framework usage
- Model-View-Update pattern
- Entity-component system design
- Turn-based game logic
- Terminal rendering
- Monster AI basics
- Combat systems

External resources:
- [Gruid Docs](https://codeberg.org/anaseto/gruid)
- [Roguelike Development](https://www.roguebasin.com/)
- [Go Language](https://golang.org/doc/)
- [tcell Library](https://github.com/gdamore/tcell)

## ✅ Verification Checklist

- [x] Project builds without errors
- [x] Binary runs successfully
- [x] Game loop works
- [x] Player movement works
- [x] Monster spawning works
- [x] Combat works
- [x] UI displays stats
- [x] Game over detection works
- [x] Code is documented
- [x] Architecture is sound

## 🎯 Next Steps

### Immediate (This Week)
1. Play the game for 10 minutes
2. Read ARCHITECTURE.md
3. Make 1 small code change
4. Review DEVELOPMENT.md priorities

### Short Term (This Month)
1. Add 1 new feature from DEVELOPMENT.md checklist
2. Improve map generation
3. Add more monster types
4. Write unit tests

### Long Term (This Quarter)
1. Add item system
2. Multiple dungeon levels
3. Save/load functionality
4. Polish UI and controls

## 📞 Questions?

Each documentation file has specific sections:

- How do I...? → QUICKSTART.md
- Why is it...? → ARCHITECTURE.md
- What should I...? → DEVELOPMENT.md
- Tell me more about... → specific source file

## 🏁 You're All Set!

Everything you need to:
- ✅ Understand the codebase
- ✅ Build and run the game
- ✅ Make changes and improvements
- ✅ Add new features
- ✅ Extend the framework

is right here. Get started with QUICKSTART.md or SETUP_COMPLETE.md!

---

**Framework Status**: ✅ Complete
**Ready to**: 🚀 Build Features
**Start Reading**: SETUP_COMPLETE.md
