package models

import (
	"fmt"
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
	Move             AutoMove                 // automatic movement
	Pr               *paths.PathRange         // path finding in the grid range
	Path             []gruid.Point            // current path (reverse highlighting)
	Mapgd            rl.Grid                  // map grid
	Rand             *rand.Rand               // random number generator
	Fov              *rl.FOV                  // field of vision
	Monsters         []*Monster               // list of monsters in the game
	MonsterPositions map[gruid.Point]*Monster // for O(1) monster position checks
	Player           *Player                  // player entity
	LogPanel         LogPanel                 // log panel state
}

// NewGame creates and initializes a new Game instance.
func NewGame(gd gruid.Grid) *Game {
	g := &Game{
		Grid:     gd,
		LogPanel: *NewLogPanel(),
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
	sz := m.Grid.Size()
	fmt.Printf("Grid size: %dx%d\n", sz.X, sz.Y)
	// Playable map excludes the top log bar row.
	m.Mapgd = rl.NewGrid(sz.X, sz.Y-1)

	// IMPORTANT: path range should match playable map, not full screen.
	m.Pr = paths.NewPathRange(m.Mapgd.Range())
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
	fov := rl.NewFOV(gruid.NewRange(-constants.MaxLOS, -constants.MaxLOS, constants.MaxLOS+1, constants.MaxLOS+1))
	m.Fov = fov
	m.Player = NewPlayer(p, fov)
	m.Player.MovePlayer(p, m)
	// Add some monsters
	for range 10 {
		mp := utils.FindRandomWalkablePosition(m.Mapgd, m.Rand)
		m.Monsters = append(m.Monsters, NewMonster(mp, m.Mapgd))
		m.MonsterPositions[mp] = m.Monsters[len(m.Monsters)-1]
	}
}

func (m *Game) updateMsgKeyDown(msg gruid.MsgKeyDown) gruid.Effect {
	if m.LogPanel.handleLogKey(m, msg) {
		return nil
	}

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
		np := m.Player.Pos.Add(pdelta) //
		if m.playerCanActAt(np) {
			m.Player.MovePlayer(np, m)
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
	if msg.Action == gruid.MouseMain && m.LogPanel.inTopLogBar(m, msg.P) {
		m.LogPanel.Expanded = !m.LogPanel.Expanded
		m.LogPanel.Scroll = 0
		m.stopAuto()
		m.Path = nil
		return nil
	}

	if m.LogPanel.Expanded {
		switch msg.Action {
		case gruid.MouseWheelUp:
			if m.LogPanel.inLogPanel(m, msg.P) {
				m.LogPanel.scrollLogUp(m, 1)
				return nil
			}
		case gruid.MouseWheelDown:
			if m.LogPanel.inLogPanel(m, msg.P) {
				m.LogPanel.scrollLogDown(m, 1)
				return nil
			}
		case gruid.MouseMain:
			if m.LogPanel.inLogPanel(m, msg.P) {
				return nil
			}
		}
	}

	mp, ok := m.screenToMapPoint(msg.P)
	if !ok {
		return nil
	}

	switch msg.Action {
	case gruid.MouseMain:
		if m.autoMove() {
			m.stopAuto()
			m.pathSet(mp)
			break
		}
		if len(m.Path) > 1 {
			return m.pathNext()
		}
	case gruid.MouseMove:
		if m.autoMove() {
			break
		}
		m.pathSet(mp)
	case gruid.MouseWheelUp:
		if msg.P.Y == 0 {
			m.LogPanel.scrollLogUp(m, 1)
		}
	case gruid.MouseWheelDown:
		if msg.P.Y == 0 {
			m.LogPanel.scrollLogDown(m, 1)
		}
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
		np := m.Player.Pos.Add(msg.Delta)
		if m.playerCanActAt(np) {
			m.Path = nil // remove path highlighting if any
			m.Player.MovePlayer(np, m)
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
	m.Path = m.Pr.JPSPath(m.Path, m.Player.Pos, p, m.passable, false)
}

// Draw implements gruid.Model.Draw. It draws a simple map that spans the whole
// grid.
func (m *Game) Draw() gruid.Grid {
	for p, c := range m.Mapgd.All() {
		screenP := m.mapToScreenPoint(p)
		st := gruid.Style{}
		if m.Fov.Visible(p) && utils.Distance(p, m.Player.Pos) <= constants.MaxLOS {
			st = st.WithFg(constants.ColorLOS)
		} else {
			st = st.WithBg(constants.ColorDark)
		}
		switch {
		case p == m.Player.Pos:
			m.Grid.Set(screenP, gruid.Cell{Rune: '@', Style: st.WithFg(constants.ColorPlayer)})
		case !utils.Explored(c):
			m.Grid.Set(screenP, gruid.Cell{Rune: ' ', Style: st})
		case utils.Cell(c) == constants.Wall:
			m.Grid.Set(screenP, gruid.Cell{Rune: '#', Style: st})
		case utils.Cell(c) == constants.Ground:
			m.Grid.Set(screenP, gruid.Cell{Rune: '.', Style: st})
		}
	}
	// Draw monsters as an overlay (only if visible)
	for _, mon := range m.Monsters {
		visibleNow := m.Fov.Visible(mon.Pos) && utils.Distance(mon.Pos, m.Player.Pos) <= constants.MaxLOS

		if visibleNow {
			mon.Seen = true
			mon.LastSeenPos = mon.Pos
			m.Grid.Set(m.mapToScreenPoint(mon.Pos), gruid.Cell{Rune: 'g', Style: gruid.Style{}.WithFg(constants.ColorLOS)})
			continue
		}

		// memory draw only if seen before and last seen tile is not currently visible
		if mon.Seen {
			lastSeenVisible := m.Fov.Visible(mon.LastSeenPos) && utils.Distance(mon.LastSeenPos, m.Player.Pos) <= constants.MaxLOS
			if !lastSeenVisible && utils.Explored(m.Mapgd.At(mon.LastSeenPos)) {
				m.Grid.Set(m.mapToScreenPoint(mon.LastSeenPos), gruid.Cell{Rune: 'g', Style: gruid.Style{}.WithBg(constants.ColorDark)})
			}
		}
	}

	for _, p := range m.Path {
		screenP := m.mapToScreenPoint(p)
		c := m.Grid.At(screenP)
		m.Grid.Set(screenP, c.WithStyle(c.Style.WithAttrs(constants.AttrReverse)))
	}
	m.LogPanel.drawMessageLog(m)
	return m.Grid
}

// pathNext moves the player to next position in the path, updates the path
// accordingly, and returns a command that will deliver the message for the
// next automatic movement step along the path.
func (m *Game) pathNext() gruid.Cmd {
	p := m.Path[1]
	m.Path = m.Path[1:]
	m.Move.Path = true
	m.Move.Delta = p.Sub(m.Player.Pos)
	m.Player.MovePlayer(p, m)
	return AutomoveCmd(m.Move.Delta)
}

func (m *Game) passable(p gruid.Point) bool {
	if p == m.Player.Pos {
		return false
	}
	unit := utils.Cell(m.Mapgd.At(p))
	if unit == constants.Wall {
		return false
	}
	// Prevent entities (especially monsters) from moving onto tiles already
	// occupied by a monster, so MonsterPositions remains a one-monster-per-tile
	// index and is not silently overwritten.
	if _, occupied := m.MonsterPositions[p]; occupied {
		return false
	}
	return true
}

func (m *Game) playerCanActAt(p gruid.Point) bool {
	if !m.Mapgd.Contains(p) {
		return false
	}
	return utils.Cell(m.Mapgd.At(p)) != constants.Wall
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

func (g *Game) removeMonster(mon *Monster) {
	delete(g.MonsterPositions, mon.Pos) // Remove from position map
	for i, m := range g.Monsters {
		if m == mon {
			g.Monsters = append(g.Monsters[:i], g.Monsters[i+1:]...) // Remove from slice
			break
		}
	}
}

func (m *Game) AddMessage(format string, args ...any) {
	m.LogPanel.AddMessage(m, format, args...)
}

func (m *Game) mapToScreenPoint(p gruid.Point) gruid.Point {
	return gruid.Point{X: p.X, Y: p.Y + 1}
}

func (m *Game) screenToMapPoint(p gruid.Point) (gruid.Point, bool) {
	mp := gruid.Point{X: p.X, Y: p.Y - 1}
	return mp, m.Mapgd.Contains(mp)
}
