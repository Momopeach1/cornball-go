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
	Messages         []string                 // in-game log
	LogExpanded      bool                     // whether the log panel is expanded
	LogScroll        int                      // 0 means newest logs, larger means scrolled up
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
	if m.handleLogKey(msg) {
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
		if m.Mapgd.Contains(np) && m.passable(np) {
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
	if msg.Action == gruid.MouseMain && m.inTopLogBar(msg.P) {
		m.LogExpanded = !m.LogExpanded
		m.LogScroll = 0
		m.stopAuto()
		m.Path = nil
		return nil
	}

	if m.LogExpanded {
		switch msg.Action {
		case gruid.MouseWheelUp:
			if m.inLogPanel(msg.P) {
				m.scrollLogUp(1)
				return nil
			}
		case gruid.MouseWheelDown:
			if m.inLogPanel(msg.P) {
				m.scrollLogDown(1)
				return nil
			}
		case gruid.MouseMain:
			if m.inLogPanel(msg.P) {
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
			m.scrollLogUp(1)
		}
	case gruid.MouseWheelDown:
		if msg.P.Y == 0 {
			m.scrollLogDown(1)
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
		if m.Mapgd.Contains(np) && m.passable(np) {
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
	m.drawMessageLog()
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
	msg := fmt.Sprintf(format, args...)
	if msg == "" {
		return
	}
	m.Messages = append(m.Messages, msg)
	m.LogScroll = 0

	const maxLog = 200
	if len(m.Messages) > maxLog {
		m.Messages = m.Messages[len(m.Messages)-maxLog:]
	}
	m.clampLogScroll()
}

func (m *Game) drawMessageLog() {
	sz := m.Grid.Size()
	if sz.Y == 0 {
		return
	}

	// Top collapsed log bar (always visible).
	for x := 0; x < sz.X; x++ {
		m.Grid.Set(gruid.Point{X: x, Y: 0}, gruid.Cell{Rune: ' ', Style: gruid.Style{}.WithBg(constants.ColorDark)})
	}
	prefix := "[ > ] "
	latest := ""
	if len(m.Messages) > 0 {
		latest = m.Messages[len(m.Messages)-1]
	}
	barText := prefix + latest
	m.drawTextLine(0, barText, sz.X)

	if !m.LogExpanded {
		return
	}

	panelRows := m.logPanelRows()
	if panelRows <= 0 {
		return
	}

	panelTop := 1
	panelBottom := panelTop + panelRows
	if panelBottom > sz.Y {
		panelBottom = sz.Y
	}
	panelLeft := 0
	panelRight := sz.X - 1

	for y := panelTop; y < panelBottom; y++ {
		for x := 0; x < sz.X; x++ {
			m.Grid.Set(gruid.Point{X: x, Y: y}, gruid.Cell{Rune: ' ', Style: gruid.Style{}.WithBg(constants.ColorDark)})
		}
	}

	if panelBottom-panelTop >= 2 && panelRight-panelLeft >= 2 {
		for x := panelLeft + 1; x < panelRight; x++ {
			m.Grid.Set(gruid.Point{X: x, Y: panelTop}, gruid.Cell{Rune: '-'})
			m.Grid.Set(gruid.Point{X: x, Y: panelBottom - 1}, gruid.Cell{Rune: '-'})
		}
		for y := panelTop + 1; y < panelBottom-1; y++ {
			m.Grid.Set(gruid.Point{X: panelLeft, Y: y}, gruid.Cell{Rune: '|'})
			m.Grid.Set(gruid.Point{X: panelRight, Y: y}, gruid.Cell{Rune: '|'})
		}
		m.Grid.Set(gruid.Point{X: panelLeft, Y: panelTop}, gruid.Cell{Rune: '+'})
		m.Grid.Set(gruid.Point{X: panelRight, Y: panelTop}, gruid.Cell{Rune: '+'})
		m.Grid.Set(gruid.Point{X: panelLeft, Y: panelBottom - 1}, gruid.Cell{Rune: '+'})
		m.Grid.Set(gruid.Point{X: panelRight, Y: panelBottom - 1}, gruid.Cell{Rune: '+'})
	}

	header := "Logs"
	m.drawTextAt(panelLeft+2, panelTop, header, panelRight-panelLeft-3)

	contentRows := m.logContentRows()
	if contentRows <= 0 {
		return
	}

	total := len(m.Messages)
	maxScroll := max(0, total-contentRows)
	if m.LogScroll > maxScroll {
		m.LogScroll = maxScroll
	}
	if m.LogScroll < 0 {
		m.LogScroll = 0
	}

	end := total - m.LogScroll
	if end < 0 {
		end = 0
	}
	start := end - contentRows
	if start < 0 {
		start = 0
	}

	row := 0
	contentTop := panelTop + 1
	contentLeft := panelLeft + 1
	contentWidth := panelRight - panelLeft - 1
	for i := start; i < end && row < contentRows; i++ {
		message := prefix + m.Messages[i]
		m.drawTextAt(contentLeft, contentTop+row, message, contentWidth)
		row++
	}
}

func (m *Game) drawTextLine(y int, text string, maxWidth int) {
	x := 0
	for _, r := range text {
		if x >= maxWidth {
			break
		}
		p := gruid.Point{X: x, Y: y}
		cell := m.Grid.At(p)
		cell.Rune = r
		m.Grid.Set(p, cell)
		x++
	}
}

func (m *Game) drawTextAt(x, y int, text string, maxWidth int) {
	if maxWidth <= 0 {
		return
	}
	dx := 0
	for _, r := range text {
		if dx >= maxWidth {
			break
		}
		p := gruid.Point{X: x + dx, Y: y}
		cell := m.Grid.At(p)
		cell.Rune = r
		m.Grid.Set(p, cell)
		dx++
	}
}

func (m *Game) logPanelRows() int {
	maxRows := m.Grid.Size().Y - 1
	if maxRows <= 0 {
		return 0
	}
	rows := maxRows * 2 / 3
	if rows < 4 {
		rows = maxRows
	}
	if rows > maxRows {
		rows = maxRows
	}
	return rows
}

func (m *Game) logContentRows() int {
	rows := m.logPanelRows() - 2 // minus border top and bottom
	if rows < 0 {
		return 0
	}
	return rows
}

func (m *Game) handleLogKey(msg gruid.MsgKeyDown) bool {
	switch msg.Key {
	case gruid.KeyTab:
		m.LogExpanded = !m.LogExpanded
		m.LogScroll = 0
		m.stopAuto()
		m.Path = nil
		return true
	}

	if !m.LogExpanded {
		return false
	}

	switch msg.Key {
	case "k", "K", gruid.KeyArrowUp:
		m.scrollLogUp(1)
		return true
	case "j", "J", gruid.KeyArrowDown:
		m.scrollLogDown(1)
		return true
	case gruid.KeyPageUp:
		m.scrollLogUp(m.logPanelRows() - 1)
		return true
	case gruid.KeyPageDown:
		m.scrollLogDown(m.logPanelRows() - 1)
		return true
	case gruid.KeyHome:
		m.LogScroll = m.maxLogScroll()
		return true
	case gruid.KeyEnd:
		m.LogScroll = 0
		return true
	case gruid.KeyEscape:
		m.LogExpanded = false
		return true
	}

	return false
}

func (m *Game) scrollLogUp(step int) {
	if step < 1 {
		step = 1
	}
	m.LogScroll += step
	m.clampLogScroll()
}

func (m *Game) scrollLogDown(step int) {
	if step < 1 {
		step = 1
	}
	m.LogScroll -= step
	m.clampLogScroll()
}

func (m *Game) clampLogScroll() {
	maxScroll := m.maxLogScroll()
	if m.LogScroll < 0 {
		m.LogScroll = 0
	}
	if m.LogScroll > maxScroll {
		m.LogScroll = maxScroll
	}
}

func (m *Game) maxLogScroll() int {
	contentRows := m.logContentRows()
	if contentRows < 1 {
		contentRows = 1
	}
	return max(0, len(m.Messages)-contentRows)
}

func (m *Game) inTopLogBar(p gruid.Point) bool {
	sz := m.Grid.Size()
	return p.Y == 0 && p.X >= 0 && p.X < sz.X
}

func (m *Game) inLogPanel(p gruid.Point) bool {
	if !m.LogExpanded {
		return false
	}
	rows := m.logPanelRows()
	return p.Y >= 1 && p.Y < 1+rows
}

func (m *Game) mapToScreenPoint(p gruid.Point) gruid.Point {
	return gruid.Point{X: p.X, Y: p.Y + 1}
}

func (m *Game) screenToMapPoint(p gruid.Point) (gruid.Point, bool) {
	mp := gruid.Point{X: p.X, Y: p.Y - 1}
	return mp, m.Mapgd.Contains(mp)
}
