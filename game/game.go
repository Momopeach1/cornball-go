package game

import (
	"math/rand"

	"codeberg.org/anaseto/gruid"
)

// GameState represents the overall game state
type GameState struct {
	Player   *Player
	Monsters []*Monster
	Map      *GameMap
	Turn     int
	Status   string
	Message  string
	GameOver bool
	Won      bool
	Seed     int64
}

// NewGameState initializes a new game
func NewGameState(width, height int, seed int64) *GameState {
	rand.Seed(seed)

	gm := NewGameMap(width, height)

	// Create player at random walkable position
	playerPos := findRandomWalkablePosition(gm)
	player := NewPlayer(1, playerPos)
	gm.PlaceEntity(player.Entity)

	// Create some monsters
	monsters := make([]*Monster, 0)
	numMonsters := rand.Intn(3) + 2
	for i := 0; i < numMonsters; i++ {
		monsterPos := findRandomWalkablePosition(gm)
		if monsterPos == playerPos {
			continue
		}
		monsterType := MonsterType(rand.Intn(3))
		monster := NewMonster(i+2, monsterType, monsterPos)
		gm.PlaceEntity(monster.Entity)
		monsters = append(monsters, monster)
	}

	return &GameState{
		Player:   player,
		Monsters: monsters,
		Map:      gm,
		Turn:     0,
		Status:   "Welcome to Cornball!",
		Message:  "Press arrow keys to move, ESC to quit",
		GameOver: false,
		Won:      false,
		Seed:     seed,
	}
}

// HandleInput processes player input
func (gs *GameState) HandleInput(key gruid.Key) {
	if gs.GameOver || gs.Won {
		return
	}

	newPos := gs.Player.Position
	turnTaken := false

	switch key {
	case gruid.KeyArrowUp:
		newPos.Y--
		turnTaken = true
	case gruid.KeyArrowDown:
		newPos.Y++
		turnTaken = true
	case gruid.KeyArrowLeft:
		newPos.X--
		turnTaken = true
	case gruid.KeyArrowRight:
		newPos.X++
		turnTaken = true
	}

	if turnTaken {
		// Try to move player
		if gs.Map.CanMoveTo(newPos, gs.Player.Entity) {
			// Check for entity collision
			if entity := gs.Map.GetEntityAt(newPos); entity != nil && entity.Type != EntityPlayer {
				gs.attackEntity(gs.Player.Entity, entity)
				gs.Message = "You attack!"
			} else {
				gs.Map.PlaceEntity(gs.Player.Entity)
				gs.Player.Position = newPos
				gs.Map.PlaceEntity(gs.Player.Entity)
				gs.Message = "You move."
			}
		}

		// Update monster AI and actions
		gs.updateMonsters()
		gs.Turn++
	}
}

// updateMonsters handles monster AI and turns
func (gs *GameState) updateMonsters() {
	for _, monster := range gs.Monsters {
		if !monster.IsAlive() {
			continue
		}

		monster.Update(gs.Player.Position)
		gs.Map.PlaceEntity(monster.Entity)

		// Check for collision with player
		if monster.Position == gs.Player.Position {
			gs.checkMonsterPlayerCollision(monster)
		}
	}
}

// checkMonsterPlayerCollision handles combat between monster and player
func (gs *GameState) checkMonsterPlayerCollision(monster *Monster) {
	damage := monster.AttackPow
	_ = gs.Player.TakeDamage(damage)
	gs.Message = "A monster attacks you!"

	if !gs.Player.IsAlive() {
		gs.GameOver = true
		gs.Message = "You have been defeated!"
	}
}

// attackEntity handles entity combat
func (gs *GameState) attackEntity(attacker *Entity, defender *Entity) {
	damage := attacker.AttackPow
	_ = defender.TakeDamage(damage)

	if !defender.IsAlive() {
		gs.Message = "Enemy defeated!"
		if defender.Type == EntityMonster {
			gs.Player.GainExperience(25)
		}
	}
}

// Update is the main game update function
func (gs *GameState) Update(msg gruid.Msg) {
	switch msg := msg.(type) {
	case gruid.MsgKeyDown:
		gs.HandleInput(msg.Key)
	}
}

// GetVisibleArea returns the area visible to the player (for drawing)
func (gs *GameState) GetVisibleArea() (int, int, int, int) {
	viewWidth := 80
	viewHeight := 24

	startX := gs.Player.Position.X - viewWidth/2
	startY := gs.Player.Position.Y - viewHeight/2

	if startX < 0 {
		startX = 0
	}
	if startY < 0 {
		startY = 0
	}

	if startX+viewWidth > gs.Map.Width {
		startX = gs.Map.Width - viewWidth
	}
	if startY+viewHeight > gs.Map.Height {
		startY = gs.Map.Height - viewHeight
	}

	return startX, startY, viewWidth, viewHeight
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func findRandomWalkablePosition(gm *GameMap) gruid.Point {
	for {
		x := rand.Intn(gm.Width-2) + 1
		y := rand.Intn(gm.Height-2) + 1
		pos := gruid.Point{X: x, Y: y}
		if gm.IsWalkable(pos) && gm.GetEntityAt(pos) == nil {
			return pos
		}
	}
}
