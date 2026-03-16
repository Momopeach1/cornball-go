package models

import (
	"math/rand/v2"
	"strings"

	"codeberg.org/anaseto/gruid"
	"codeberg.org/anaseto/gruid/paths"
	"codeberg.org/anaseto/gruid/rl"
	"github.com/Momopeach1/cornball-go/game/constants"
	"github.com/Momopeach1/cornball-go/game/utils"
)

// Game represents our main application state.
type Game struct {
	Grid             gruid.Grid               // drawing grid
	PlayerPos        gruid.Point              // tracks player position
	Move             AutoMove                 // automatic movement
	Pr               *paths.PathRange         // path finding in the grid range
	Path             []gruid.Point            // current path (reverse highlighting)
	Mapgd            rl.Grid                  // map grid
	Rand             *rand.Rand               // random number generator
	Fov              *rl.FOV                  // field of vision
	Monsters         []*Monster               // list of monsters in the game
	MonsterPositions map[gruid.Point]*Monster // for O(1) monster position checks
}

// NewGame creates and initializes a new Game instance.
func NewGame(gd gruid.Grid, pr *paths.PathRange) *Game {
	g := &Game{
		Grid: gd,
		Pr:   pr,
	}
	g.InitializeMap() // Call the initialization method here
	return g
}

// Update implements gruid.Model.Update. It handles keyboard and mouse input
// messages and updates the model in response to them.
func (m *Game) Update(msg gruid.Msg) gruid.Effect {
	switch msg := msg.(type) {
	case gruid.MsgInit:
		m.InitializeMap()
	case gruid.MsgKeyDown:
		return m.updateMsgKeyDown(msg)
	case gruid.MsgMouse:
		return m.updateMsgMouse(msg)
	case MsgAutoMove:
		return m.updateMsgAutomove(msg)
	}
	return nil
}

func (m *Game) InitializeMap() {
	m.Mapgd = rl.NewGrid(80, 24)
	m.Rand = rand.New(rand.New(rand.NewPCG(rand.Uint64(), rand.Uint64())))
	wlk := NewWalker(m.Rand)
	mgen := rl.MapGen{Rand: m.Rand, Grid: m.Mapgd}
	m.MonsterPositions = make(map[gruid.Point]*Monster)
	if m.Rand.Float64() > 0.5 {
		mgen.RandomWalkCave(wlk, constants.Ground, 0.5, 1)
	} else {
		rules := []rl.CellularAutomataRule{
			{WCutoff1: 5, WCutoff2: 2, Reps: 4, WallsOutOfRange: true},
			{WCutoff1: 5, WCutoff2: 25, Reps: 3, WallsOutOfRange: true},
		}
		mgen.CellularAutomataCave(constants.Wall, constants.Ground, 0.40, rules)
	}

	p := utils.FindRandomWalkablePosition(m.Mapgd, m.Rand)
	m.Fov = rl.NewFOV(gruid.NewRange(-constants.MaxLOS, -constants.MaxLOS, constants.MaxLOS+1, constants.MaxLOS+1))
	m.MovePlayer(p)
	// Add some monsters
	for range 10 {
		mp := utils.FindRandomWalkablePosition(m.Mapgd, m.Rand)
		m.Monsters = append(m.Monsters, NewMonster(mp, m.Mapgd))
		m.MonsterPositions[mp] = m.Monsters[len(m.Monsters)-1]
	}
}

func (m *Game) MovePlayer(to gruid.Point) {
	// We shift the FOV's Range so that it will be centered on the new
	// player's position. We could have simply used the whole map for the
	// range, though it would have used a little bit more memory (not
	// important here, just for showing what can be done).
	rg := gruid.NewRange(-constants.MaxLOS, -constants.MaxLOS, constants.MaxLOS+1, constants.MaxLOS+1)
	m.Fov.SetRange(rg.Add(to).Intersect(m.Mapgd.Range()))
	m.PlayerPos = to

	for _, p := range m.Fov.SSCVisionMap(m.PlayerPos, constants.MaxLOS, m.passable, false) {
		if utils.Distance(p, m.PlayerPos) > constants.MaxLOS {
			continue
		}
		c := m.Mapgd.At(p)
		if !utils.Explored(c) {
			m.Mapgd.Set(p, c|constants.Explored)
		}
	}
	m.UpdateMonsters()
}

func (m *Game) updateMsgKeyDown(msg gruid.MsgKeyDown) gruid.Effect {
	// cancel automatic movement on any key
	if m.autoMove() {
		m.stopAuto()
		return nil
	}

	// remove mouse path highlighting
	m.Path = nil

	pdelta := gruid.Point{}
	switch msg.Key {
	case gruid.KeyArrowDown, "j", "J":
		pdelta = pdelta.Shift(0, 1)
	case gruid.KeyArrowLeft, "h", "H":
		pdelta = pdelta.Shift(-1, 0)
	case gruid.KeyArrowRight, "l", "L":
		pdelta = pdelta.Shift(1, 0)
	case gruid.KeyArrowUp, "k", "K":
		pdelta = pdelta.Shift(0, -1)
	case "Q", "q", gruid.KeyEscape:
		return gruid.End()
	}
	if pdelta.X != 0 || pdelta.Y != 0 {
		np := m.PlayerPos.Add(pdelta) //
		if m.Grid.Contains(np) && m.passable(np) {
			m.MovePlayer(np)
			if msg.Mod&gruid.ModShift != 0 || strings.ToUpper(string(msg.Key)) == string(msg.Key) {
				// activate automatic movement in that direction
				m.Move.Delta = pdelta
				return AutomoveCmd(m.Move.Delta)
			}
		}
	}
	return nil
}

func (m *Game) updateMsgMouse(msg gruid.MsgMouse) gruid.Effect {
	switch msg.Action {
	case gruid.MouseMain:
		if m.autoMove() {
			m.stopAuto()
			m.pathSet(msg.P)
			break
		}
		if len(m.Path) > 1 {
			return m.pathNext()
		}
	case gruid.MouseMove:
		if m.autoMove() {
			break
		}
		m.pathSet(msg.P)
	}
	return nil
}

func (m *Game) updateMsgAutomove(msg MsgAutoMove) gruid.Effect {
	if m.Move.Delta != msg.Delta {
		return nil
	}
	if m.Move.Path {
		if len(m.Path) > 1 {
			return m.pathNext()
		}
	} else {
		np := m.PlayerPos.Add(msg.Delta)
		if m.Grid.Contains(np) && m.passable(np) {
			m.Path = nil // remove path highlighting if any
			m.MovePlayer(np)
			// continue automatic movement in the same direction
			return AutomoveCmd(msg.Delta)
		}
	}
	m.stopAuto()
	return nil
}

// autoMove checks whether automatic movement is activated.
func (m *Game) autoMove() bool {
	p := gruid.Point{}
	return m.Move.Delta != p
}

// stopAuto resets automatic movement information.
func (m *Game) stopAuto() {
	m.Move = AutoMove{}
	m.Path = nil
}

// pathSet updates the path from player to a new position.
func (m *Game) pathSet(p gruid.Point) {
	m.Path = m.Pr.JPSPath(m.Path, m.PlayerPos, p, m.passable, false)
}

// Draw implements gruid.Model.Draw. It draws a simple map that spans the whole
// grid.
func (m *Game) Draw() gruid.Grid {
	for p, c := range m.Mapgd.All() {
		st := gruid.Style{}
		if m.Fov.Visible(p) && utils.Distance(p, m.PlayerPos) <= constants.MaxLOS {
			st = st.WithFg(constants.ColorLOS)
		} else {
			st = st.WithBg(constants.ColorDark)
		}
		switch {
		case p == m.PlayerPos:
			m.Grid.Set(p, gruid.Cell{Rune: '@', Style: st.WithFg(constants.ColorPlayer)})
		case !utils.Explored(c):
			m.Grid.Set(p, gruid.Cell{Rune: ' ', Style: st})
		case utils.Cell(c) == constants.Wall:
			m.Grid.Set(p, gruid.Cell{Rune: '#', Style: st})
		case utils.Cell(c) == constants.Ground:
			m.Grid.Set(p, gruid.Cell{Rune: '.', Style: st})
		}
	}
	// Draw monsters as an overlay (only if visible)
	for _, mon := range m.Monsters {
		if m.Fov.Visible(mon.Pos) && utils.Distance(mon.Pos, m.PlayerPos) <= constants.MaxLOS {
			mon.LastSeenPos = mon.Pos                             // Update last seen position for future memory
			st := gruid.Style{}.WithFg(constants.ColorLOS)        // Use LOS color for visible monsters; change to a monster color if added
			m.Grid.Set(mon.Pos, gruid.Cell{Rune: 'g', Style: st}) // 'g' for goblin; customize per monster type later
		} else if utils.Explored(m.Mapgd.At(mon.LastSeenPos)) && mon.LastSeenPos != (gruid.Point{}) {
			st := gruid.Style{}.WithBg(constants.ColorDark) // Use dark color for explored but not visible monsters
			m.Grid.Set(mon.LastSeenPos, gruid.Cell{Rune: 'g', Style: st})
		}
	}

	for _, p := range m.Path {
		c := m.Grid.At(p)
		m.Grid.Set(p, c.WithStyle(c.Style.WithAttrs(constants.AttrReverse)))
	}
	return m.Grid
}

// pathNext moves the player to next position in the path, updates the path
// accordingly, and returns a command that will deliver the message for the
// next automatic movement step along the path.
func (m *Game) pathNext() gruid.Cmd {
	p := m.Path[1]
	m.Path = m.Path[1:]
	m.Move.Path = true
	m.Move.Delta = p.Sub(m.PlayerPos)
	m.MovePlayer(p)
	return AutomoveCmd(m.Move.Delta)
}

func (m *Game) passable(p gruid.Point) bool {
	if p == m.PlayerPos {
		return false
	}
	unit := utils.Cell(m.Mapgd.At(p))
	if unit == constants.Wall {
		return false
	}
	// O(1) check: Is there a monster at this position?
	_, occupied := m.MonsterPositions[p]
	if occupied {
		return false
	}
	return true
}

// UpdateMonsters handles monster actions by delegating to each monster.
func (m *Game) UpdateMonsters() {
	for _, mon := range m.Monsters {
		mon.Update(m) // Pass the game state to each monster
	}
}

func (m *Game) updateMonsterPosition(mon *Monster, newPos gruid.Point) {
	delete(m.MonsterPositions, mon.Pos) // Remove old position
	mon.Pos = newPos                    // Update monster's position
	m.MonsterPositions[newPos] = mon    // Add new position
}
