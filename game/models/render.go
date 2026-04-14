package models

import (
	"fmt"

	"codeberg.org/anaseto/gruid"
	"github.com/Momopeach1/cornball-go/game/constants"
	"github.com/Momopeach1/cornball-go/game/utils"
)

func (m *Game) drawTitleScreen() {
	sz := m.Grid.Size()
	bg := gruid.Style{}.WithBg(constants.ColorDark)
	hl := bg.WithFg(constants.ColorPlayer)

	for y := 0; y < sz.Y; y++ {
		for x := 0; x < sz.X; x++ {
			m.Grid.Set(gruid.Point{X: x, Y: y}, gruid.Cell{Rune: ' ', Style: bg})
		}
	}

	boxW := 44
	boxH := 12
	x0 := (sz.X - boxW) / 2
	y0 := (sz.Y - boxH) / 2

	for x := x0 + 1; x < x0+boxW-1; x++ {
		m.Grid.Set(gruid.Point{X: x, Y: y0}, gruid.Cell{Rune: '-', Style: bg})
		m.Grid.Set(gruid.Point{X: x, Y: y0 + boxH - 1}, gruid.Cell{Rune: '-', Style: bg})
	}
	for y := y0 + 1; y < y0+boxH-1; y++ {
		m.Grid.Set(gruid.Point{X: x0, Y: y}, gruid.Cell{Rune: '|', Style: bg})
		m.Grid.Set(gruid.Point{X: x0 + boxW - 1, Y: y}, gruid.Cell{Rune: '|', Style: bg})
	}
	m.Grid.Set(gruid.Point{X: x0, Y: y0}, gruid.Cell{Rune: '+', Style: bg})
	m.Grid.Set(gruid.Point{X: x0 + boxW - 1, Y: y0}, gruid.Cell{Rune: '+', Style: bg})
	m.Grid.Set(gruid.Point{X: x0, Y: y0 + boxH - 1}, gruid.Cell{Rune: '+', Style: bg})
	m.Grid.Set(gruid.Point{X: x0 + boxW - 1, Y: y0 + boxH - 1}, gruid.Cell{Rune: '+', Style: bg})

	writeCentered := func(row int, text string, st gruid.Style) {
		cx := x0 + (boxW-len(text))/2
		for _, r := range text {
			if cx >= x0+boxW-1 {
				break
			}
			m.Grid.Set(gruid.Point{X: cx, Y: y0 + row}, gruid.Cell{Rune: r, Style: st})
			cx++
		}
	}

	writeCentered(1, "CORNBALL", hl)
	writeCentered(2, "A tiny roguelike", bg)
	for i, entry := range titleMenuEntries {
		st := bg
		if i == m.TitleCursor {
			st = hl
		}
		row := 4 + i
		cx := x0 + (boxW-len(entry))/2
		for _, r := range entry {
			if cx >= x0+boxW-1 {
				break
			}
			m.Grid.Set(gruid.Point{X: cx, Y: y0 + row}, gruid.Cell{Rune: r, Style: st})
			cx++
		}
		selX := x0 + (boxW-len(entry))/2 - 2
		if selX > x0 {
			selRune := ' '
			if i == m.TitleCursor {
				selRune = '>'
			}
			m.Grid.Set(gruid.Point{X: selX, Y: y0 + row}, gruid.Cell{Rune: selRune, Style: st})
		}
	}
	writeCentered(boxH-2, "[j/k] nav   [Enter] select", bg)
}

func (m *Game) drawCharacterCreationScreen() {
	sz := m.Grid.Size()
	bg := gruid.Style{}.WithBg(constants.ColorDark)
	hl := bg.WithFg(constants.ColorPlayer)

	for y := 0; y < sz.Y; y++ {
		for x := 0; x < sz.X; x++ {
			m.Grid.Set(gruid.Point{X: x, Y: y}, gruid.Cell{Rune: ' ', Style: bg})
		}
	}

	if m.CreationStepIdx < 0 || m.CreationStepIdx >= len(m.CreationSteps) {
		return
	}
	step := m.CreationSteps[m.CreationStepIdx]

	boxW := 70
	boxH := 16
	x0 := (sz.X - boxW) / 2
	y0 := (sz.Y - boxH) / 2

	for x := x0 + 1; x < x0+boxW-1; x++ {
		m.Grid.Set(gruid.Point{X: x, Y: y0}, gruid.Cell{Rune: '-', Style: bg})
		m.Grid.Set(gruid.Point{X: x, Y: y0 + boxH - 1}, gruid.Cell{Rune: '-', Style: bg})
	}
	for y := y0 + 1; y < y0+boxH-1; y++ {
		m.Grid.Set(gruid.Point{X: x0, Y: y}, gruid.Cell{Rune: '|', Style: bg})
		m.Grid.Set(gruid.Point{X: x0 + boxW - 1, Y: y}, gruid.Cell{Rune: '|', Style: bg})
	}
	m.Grid.Set(gruid.Point{X: x0, Y: y0}, gruid.Cell{Rune: '+', Style: bg})
	m.Grid.Set(gruid.Point{X: x0 + boxW - 1, Y: y0}, gruid.Cell{Rune: '+', Style: bg})
	m.Grid.Set(gruid.Point{X: x0, Y: y0 + boxH - 1}, gruid.Cell{Rune: '+', Style: bg})
	m.Grid.Set(gruid.Point{X: x0 + boxW - 1, Y: y0 + boxH - 1}, gruid.Cell{Rune: '+', Style: bg})

	writeCentered := func(row int, text string, st gruid.Style) {
		cx := x0 + (boxW-len(text))/2
		for _, r := range text {
			if cx >= x0+boxW-1 {
				break
			}
			m.Grid.Set(gruid.Point{X: cx, Y: y0 + row}, gruid.Cell{Rune: r, Style: st})
			cx++
		}
	}

	writeCentered(1, "Character Creation", hl)
	writeCentered(2, fmt.Sprintf("Step %d/%d", m.CreationStepIdx+1, len(m.CreationSteps)), bg)
	writeCentered(3, step.Title, hl)
	writeCentered(4, step.Description, bg)

	for i, option := range step.Options {
		st := bg
		if i == m.CreationCursor {
			st = hl
		}
		row := 6 + i
		cx := x0 + (boxW-len(option))/2
		for _, r := range option {
			if cx >= x0+boxW-1 {
				break
			}
			m.Grid.Set(gruid.Point{X: cx, Y: y0 + row}, gruid.Cell{Rune: r, Style: st})
			cx++
		}
		selX := x0 + (boxW-len(option))/2 - 2
		if selX > x0 {
			selRune := ' '
			if i == m.CreationCursor {
				selRune = '>'
			}
			m.Grid.Set(gruid.Point{X: selX, Y: y0 + row}, gruid.Cell{Rune: selRune, Style: st})
		}
	}

	if len(step.Options) > 0 {
		if tpl, ok := ClassTemplateByName(step.Options[m.CreationCursor]); ok {
			stats := fmt.Sprintf("HP:%d  Atk:%d  Def:%d", tpl.BaseHP, tpl.BaseAtk, tpl.BaseDef)
			writeCentered(boxH-4, stats, bg)
			writeCentered(boxH-3, tpl.Description, bg)
		}
	}
	writeCentered(boxH-2, "[j/k] nav   [Enter] next   [Esc] back", bg)
}

func (m *Game) drawMapLayer() {
	gridSz := m.Grid.Size()
	viewW := gridSz.X
	viewH := gridSz.Y - 2 // top row: log bar, bottom row: HUD
	if viewW < 1 || viewH < 1 {
		return
	}

	mapSz := m.Mapgd.Size()
	startX := max(0, m.Cam.X)
	startY := max(0, m.Cam.Y)
	endX := min(mapSz.X, startX+viewW)
	endY := min(mapSz.Y, startY+viewH)

	for y := startY; y < endY; y++ {
		for x := startX; x < endX; x++ {
			p := gruid.Point{X: x, Y: y}
			c := m.Mapgd.At(p)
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
			case utils.Cell(c) == constants.StairsDown:
				m.Grid.Set(screenP, gruid.Cell{Rune: '>', Style: st})
			case utils.Cell(c) == constants.StairsUp:
				m.Grid.Set(screenP, gruid.Cell{Rune: '<', Style: st})
			case utils.Cell(c) == constants.Ground:
				m.Grid.Set(screenP, gruid.Cell{Rune: '.', Style: st})
			}
		}
	}
}

func (m *Game) drawMonsterLayer() {
	for _, mon := range m.Monsters {
		visibleNow := m.Fov.Visible(mon.Pos) && utils.Distance(mon.Pos, m.Player.Pos) <= constants.MaxLOS
		screenPos := m.mapToScreenPoint(mon.Pos)

		if visibleNow {
			mon.Seen = true
			mon.LastSeenPos = mon.Pos
			if m.Grid.Contains(screenPos) {
				m.Grid.Set(screenPos, gruid.Cell{Rune: mon.Glyph, Style: gruid.Style{}.WithFg(mon.Color)})
			}
			continue
		}

		// Draw memory only if seen before and the last-seen position is currently out of sight.
		if mon.Seen {
			lastSeenVisible := m.Fov.Visible(mon.LastSeenPos) && utils.Distance(mon.LastSeenPos, m.Player.Pos) <= constants.MaxLOS
			lastSeenScreenPos := m.mapToScreenPoint(mon.LastSeenPos)
			if !lastSeenVisible && utils.Explored(m.Mapgd.At(mon.LastSeenPos)) && m.Grid.Contains(lastSeenScreenPos) {
				m.Grid.Set(lastSeenScreenPos, gruid.Cell{Rune: mon.Glyph, Style: gruid.Style{}.WithBg(constants.ColorDark)})
			}
		}
	}
}

func (m *Game) drawPathLayer() {
	for _, p := range m.Path {
		screenP := m.mapToScreenPoint(p)
		if !m.Grid.Contains(screenP) {
			continue
		}
		c := m.Grid.At(screenP)
		m.Grid.Set(screenP, c.WithStyle(c.Style.WithAttrs(constants.AttrReverse)))
	}
}

func (m *Game) drawItemLayer() {
	if m.FloorItems == nil {
		return
	}
	for pos, item := range m.FloorItems {
		if !m.Fov.Visible(pos) || utils.Distance(pos, m.Player.Pos) > constants.MaxLOS {
			continue
		}
		screenP := m.mapToScreenPoint(pos)
		if !m.Grid.Contains(screenP) {
			continue
		}
		m.Grid.Set(screenP, gruid.Cell{Rune: item.Glyph, Style: gruid.Style{}.WithFg(item.Color)})
	}
}

func (m *Game) drawTargetLayer() {
	lineSt := gruid.Style{}.WithAttrs(constants.AttrReverse)
	cursorSt := lineSt.WithFg(constants.ColorPlayer)

	// Draw aiming line from player (exclusive) to cursor (exclusive).
	for _, p := range bresenhamLine(m.Player.Pos, m.TargetCursor) {
		if p == m.TargetCursor {
			continue
		}
		screenP := m.mapToScreenPoint(p)
		if !m.Grid.Contains(screenP) {
			continue
		}
		c := m.Grid.At(screenP)
		m.Grid.Set(screenP, c.WithStyle(c.Style.WithAttrs(constants.AttrReverse)))
	}

	// Draw crosshair at cursor.
	screenTo := m.mapToScreenPoint(m.TargetCursor)
	if m.Grid.Contains(screenTo) {
		m.Grid.Set(screenTo, gruid.Cell{Rune: 'X', Style: cursorSt})
	}
}

func (m *Game) drawHUD() {
	sz := m.Grid.Size()
	if sz.Y < 2 {
		return
	}
	hudY := sz.Y - 1
	hudBg := gruid.Style{}.WithBg(constants.ColorDark)

	// Clear the HUD row.
	for x := 0; x < sz.X; x++ {
		m.Grid.Set(gruid.Point{X: x, Y: hudY}, gruid.Cell{Rune: ' ', Style: hudBg})
	}

	p := m.Player
	hpBar := fmt.Sprintf("HP:%d/%d", p.HP, p.MaxHP)
	stats := fmt.Sprintf("Atk:%d Def:%d", p.Atk, p.Def)
	level := fmt.Sprintf("Lv:%d XP:%d/%d", p.Level, p.XP, p.NextXP)
	gold := fmt.Sprintf("$:%d", p.Gold)
	floor := fmt.Sprintf("Floor:%d", m.Floor)
	hud := fmt.Sprintf(" %-12s %-16s %-18s %-8s %s", hpBar, stats, level, gold, floor)

	x := 0
	for _, r := range hud {
		if x >= sz.X {
			break
		}
		st := hudBg
		// Highlight the HP value in player color.
		if x < len(" "+hpBar)+1 {
			st = st.WithFg(constants.ColorPlayer)
		}
		m.Grid.Set(gruid.Point{X: x, Y: hudY}, gruid.Cell{Rune: r, Style: st})
		x++
	}
}

func (m *Game) drawTransitionPrompt() {
	sz := m.Grid.Size()
	boxW := 54
	boxH := 7
	x0 := (sz.X - boxW) / 2
	y0 := (sz.Y - boxH) / 2

	bg := gruid.Style{}.WithBg(constants.ColorDark)
	hl := bg.WithFg(constants.ColorPlayer)

	for y := y0; y < y0+boxH; y++ {
		for x := x0; x < x0+boxW; x++ {
			m.Grid.Set(gruid.Point{X: x, Y: y}, gruid.Cell{Rune: ' ', Style: bg})
		}
	}

	for x := x0 + 1; x < x0+boxW-1; x++ {
		m.Grid.Set(gruid.Point{X: x, Y: y0}, gruid.Cell{Rune: '-', Style: bg})
		m.Grid.Set(gruid.Point{X: x, Y: y0 + boxH - 1}, gruid.Cell{Rune: '-', Style: bg})
	}
	for y := y0 + 1; y < y0+boxH-1; y++ {
		m.Grid.Set(gruid.Point{X: x0, Y: y}, gruid.Cell{Rune: '|', Style: bg})
		m.Grid.Set(gruid.Point{X: x0 + boxW - 1, Y: y}, gruid.Cell{Rune: '|', Style: bg})
	}
	m.Grid.Set(gruid.Point{X: x0, Y: y0}, gruid.Cell{Rune: '+', Style: bg})
	m.Grid.Set(gruid.Point{X: x0 + boxW - 1, Y: y0}, gruid.Cell{Rune: '+', Style: bg})
	m.Grid.Set(gruid.Point{X: x0, Y: y0 + boxH - 1}, gruid.Cell{Rune: '+', Style: bg})
	m.Grid.Set(gruid.Point{X: x0 + boxW - 1, Y: y0 + boxH - 1}, gruid.Cell{Rune: '+', Style: bg})

	writeRow := func(row int, text string, st gruid.Style) {
		cx := x0 + (boxW-len(text))/2
		for _, r := range text {
			if cx >= x0+boxW-1 {
				break
			}
			m.Grid.Set(gruid.Point{X: cx, Y: y0 + row}, gruid.Cell{Rune: r, Style: st})
			cx++
		}
	}

	title := "Use Stairway?"
	action := "Descend to the next floor"
	if m.PromptDelta < 0 {
		action = "Ascend to the previous floor"
	}
	writeRow(1, title, hl)
	writeRow(3, action, bg)
	writeRow(5, "[ Y ] Yes      [ N ] No", bg)
}

func (m *Game) drawPauseMenu() {
	sz := m.Grid.Size()
	boxW := 36
	boxH := 11
	x0 := (sz.X - boxW) / 2
	viewH := sz.Y - 2 // exclude top log row and bottom HUD row
	y0 := 1 + (viewH-boxH)/2

	bg := gruid.Style{}.WithBg(constants.ColorDark)
	hl := bg.WithFg(constants.ColorPlayer)

	for y := y0; y < y0+boxH; y++ {
		for x := x0; x < x0+boxW; x++ {
			m.Grid.Set(gruid.Point{X: x, Y: y}, gruid.Cell{Rune: ' ', Style: bg})
		}
	}
	for x := x0 + 1; x < x0+boxW-1; x++ {
		m.Grid.Set(gruid.Point{X: x, Y: y0}, gruid.Cell{Rune: '-', Style: bg})
		m.Grid.Set(gruid.Point{X: x, Y: y0 + boxH - 1}, gruid.Cell{Rune: '-', Style: bg})
	}
	for y := y0 + 1; y < y0+boxH-1; y++ {
		m.Grid.Set(gruid.Point{X: x0, Y: y}, gruid.Cell{Rune: '|', Style: bg})
		m.Grid.Set(gruid.Point{X: x0 + boxW - 1, Y: y}, gruid.Cell{Rune: '|', Style: bg})
	}
	m.Grid.Set(gruid.Point{X: x0, Y: y0}, gruid.Cell{Rune: '+', Style: bg})
	m.Grid.Set(gruid.Point{X: x0 + boxW - 1, Y: y0}, gruid.Cell{Rune: '+', Style: bg})
	m.Grid.Set(gruid.Point{X: x0, Y: y0 + boxH - 1}, gruid.Cell{Rune: '+', Style: bg})
	m.Grid.Set(gruid.Point{X: x0 + boxW - 1, Y: y0 + boxH - 1}, gruid.Cell{Rune: '+', Style: bg})

	writeCentered := func(row int, text string, st gruid.Style) {
		cx := x0 + (boxW-len(text))/2
		for _, r := range text {
			if cx >= x0+boxW-1 {
				break
			}
			m.Grid.Set(gruid.Point{X: cx, Y: y0 + row}, gruid.Cell{Rune: r, Style: st})
			cx++
		}
	}

	writeCentered(1, "Paused", hl)
	for i, entry := range pauseMenuEntries {
		st := bg
		if i == m.PauseCursor {
			st = hl
		}
		row := 3 + i
		cx := x0 + (boxW-len(entry))/2
		for _, r := range entry {
			if cx >= x0+boxW-1 {
				break
			}
			m.Grid.Set(gruid.Point{X: cx, Y: y0 + row}, gruid.Cell{Rune: r, Style: st})
			cx++
		}
		selX := x0 + (boxW-len(entry))/2 - 2
		if selX > x0 {
			selRune := ' '
			if i == m.PauseCursor {
				selRune = '>'
			}
			m.Grid.Set(gruid.Point{X: selX, Y: y0 + row}, gruid.Cell{Rune: selRune, Style: st})
		}
	}
}

func (m *Game) drawQuitConfirm() {
	sz := m.Grid.Size()
	boxW := 58
	boxH := 9
	x0 := (sz.X - boxW) / 2
	viewH := sz.Y - 2 // exclude top log row and bottom HUD row
	y0 := 1 + (viewH-boxH)/2

	bg := gruid.Style{}.WithBg(constants.ColorDark)
	hl := bg.WithFg(constants.ColorPlayer)

	for y := y0; y < y0+boxH; y++ {
		for x := x0; x < x0+boxW; x++ {
			m.Grid.Set(gruid.Point{X: x, Y: y}, gruid.Cell{Rune: ' ', Style: bg})
		}
	}
	for x := x0 + 1; x < x0+boxW-1; x++ {
		m.Grid.Set(gruid.Point{X: x, Y: y0}, gruid.Cell{Rune: '-', Style: bg})
		m.Grid.Set(gruid.Point{X: x, Y: y0 + boxH - 1}, gruid.Cell{Rune: '-', Style: bg})
	}
	for y := y0 + 1; y < y0+boxH-1; y++ {
		m.Grid.Set(gruid.Point{X: x0, Y: y}, gruid.Cell{Rune: '|', Style: bg})
		m.Grid.Set(gruid.Point{X: x0 + boxW - 1, Y: y}, gruid.Cell{Rune: '|', Style: bg})
	}
	m.Grid.Set(gruid.Point{X: x0, Y: y0}, gruid.Cell{Rune: '+', Style: bg})
	m.Grid.Set(gruid.Point{X: x0 + boxW - 1, Y: y0}, gruid.Cell{Rune: '+', Style: bg})
	m.Grid.Set(gruid.Point{X: x0, Y: y0 + boxH - 1}, gruid.Cell{Rune: '+', Style: bg})
	m.Grid.Set(gruid.Point{X: x0 + boxW - 1, Y: y0 + boxH - 1}, gruid.Cell{Rune: '+', Style: bg})

	writeCentered := func(row int, text string, st gruid.Style) {
		cx := x0 + (boxW-len(text))/2
		for _, r := range text {
			if cx >= x0+boxW-1 {
				break
			}
			m.Grid.Set(gruid.Point{X: cx, Y: y0 + row}, gruid.Cell{Rune: r, Style: st})
			cx++
		}
	}

	action := "exit the game"
	switch m.QuitAction {
	case QuitActionSaveAndQuit:
		action = "save and quit"
	case QuitActionQuitToTitle:
		action = "quit to title"
	}
	writeCentered(1, "Are you sure?", hl)
	writeCentered(3, fmt.Sprintf("You are about to %s.", action), bg)
	if m.DirtyRun {
		writeCentered(4, "Unsaved progress will be lost.", hl)
	}
	writeCentered(6, "[ Y ] Yes      [ N ] No", bg)
}

func (m *Game) drawGameOver() {
	sz := m.Grid.Size()
	p := m.Player

	// Box dimensions: 52 wide, 10 tall.
	boxW := 52
	boxH := 10
	x0 := (sz.X - boxW) / 2
	y0 := (sz.Y - boxH) / 2

	bgSt := gruid.Style{}.WithBg(constants.ColorDark)
	hlSt := bgSt.WithFg(constants.ColorPlayer)

	// Fill interior.
	for y := y0; y < y0+boxH; y++ {
		for x := x0; x < x0+boxW; x++ {
			m.Grid.Set(gruid.Point{X: x, Y: y}, gruid.Cell{Rune: ' ', Style: bgSt})
		}
	}

	// Border.
	for x := x0 + 1; x < x0+boxW-1; x++ {
		m.Grid.Set(gruid.Point{X: x, Y: y0}, gruid.Cell{Rune: '-', Style: bgSt})
		m.Grid.Set(gruid.Point{X: x, Y: y0 + boxH - 1}, gruid.Cell{Rune: '-', Style: bgSt})
	}
	for y := y0 + 1; y < y0+boxH-1; y++ {
		m.Grid.Set(gruid.Point{X: x0, Y: y}, gruid.Cell{Rune: '|', Style: bgSt})
		m.Grid.Set(gruid.Point{X: x0 + boxW - 1, Y: y}, gruid.Cell{Rune: '|', Style: bgSt})
	}
	m.Grid.Set(gruid.Point{X: x0, Y: y0}, gruid.Cell{Rune: '+', Style: bgSt})
	m.Grid.Set(gruid.Point{X: x0 + boxW - 1, Y: y0}, gruid.Cell{Rune: '+', Style: bgSt})
	m.Grid.Set(gruid.Point{X: x0, Y: y0 + boxH - 1}, gruid.Cell{Rune: '+', Style: bgSt})
	m.Grid.Set(gruid.Point{X: x0 + boxW - 1, Y: y0 + boxH - 1}, gruid.Cell{Rune: '+', Style: bgSt})

	writeRow := func(row int, text string, st gruid.Style) {
		cx := x0 + (boxW-len(text))/2
		for _, r := range text {
			if cx >= x0+boxW-1 {
				break
			}
			m.Grid.Set(gruid.Point{X: cx, Y: y0 + row}, gruid.Cell{Rune: r, Style: st})
			cx++
		}
	}

	writeRow(1, "* YOU DIED *", hlSt)
	writeRow(3, fmt.Sprintf("Killed by: %s", m.Player.KilledBy), bgSt)
	writeRow(4, fmt.Sprintf("Floor: %d   Level: %d   XP: %d/%d", m.Floor, p.Level, p.XP, p.NextXP), bgSt)
	writeRow(5, fmt.Sprintf("Monsters defeated: %d", m.MonstersKilled), bgSt)
	writeRow(7, "[ R ] Restart      [ Q ] Quit", bgSt)
}

func (m *Game) drawInventory() {
	sz := m.Grid.Size()
	p := m.Player

	// Clamp cursor to valid range.
	nSlots := len(equipSlotOrder) // 11
	total := nSlots + len(p.Inventory)
	if total == 0 {
		total = nSlots
	}
	if m.InvCursor >= total {
		m.InvCursor = total - 1
	}

	visibleBag := min(len(p.Inventory), constants.MaxVisibleBagItems)
	if visibleBag == 0 {
		visibleBag = 1 // reserve 1 row for "(empty)"
	}

	// Interior row layout:
	//   1          : title + gold
	//   2          : "[ Equipment ]" section header
	//   3..3+N-1   : N equipment slots
	//   3+N        : "[ Bag k/28 ]" section header
	//   4+N..      : bag items (scrolled window)
	//   4+N+vis    : footer  (= boxH-2)
	const boxW = 66
	fixedRows := 3 + nSlots + 1            // title + equip header + slots + bag header
	boxH := fixedRows + visibleBag + 1 + 2 // +1 footer row, +2 border rows
	if boxH > sz.Y-2 {
		boxH = sz.Y - 2
	}
	x0 := (sz.X - boxW) / 2
	y0 := (sz.Y - boxH) / 2

	bg := gruid.Style{}.WithBg(constants.ColorDark)
	hl := bg.WithFg(constants.ColorPlayer)

	// Fill and draw border.
	for y := y0; y < y0+boxH; y++ {
		for x := x0; x < x0+boxW; x++ {
			m.Grid.Set(gruid.Point{X: x, Y: y}, gruid.Cell{Rune: ' ', Style: bg})
		}
	}
	for x := x0 + 1; x < x0+boxW-1; x++ {
		m.Grid.Set(gruid.Point{X: x, Y: y0}, gruid.Cell{Rune: '-', Style: bg})
		m.Grid.Set(gruid.Point{X: x, Y: y0 + boxH - 1}, gruid.Cell{Rune: '-', Style: bg})
	}
	for y := y0 + 1; y < y0+boxH-1; y++ {
		m.Grid.Set(gruid.Point{X: x0, Y: y}, gruid.Cell{Rune: '|', Style: bg})
		m.Grid.Set(gruid.Point{X: x0 + boxW - 1, Y: y}, gruid.Cell{Rune: '|', Style: bg})
	}
	m.Grid.Set(gruid.Point{X: x0, Y: y0}, gruid.Cell{Rune: '+', Style: bg})
	m.Grid.Set(gruid.Point{X: x0 + boxW - 1, Y: y0}, gruid.Cell{Rune: '+', Style: bg})
	m.Grid.Set(gruid.Point{X: x0, Y: y0 + boxH - 1}, gruid.Cell{Rune: '+', Style: bg})
	m.Grid.Set(gruid.Point{X: x0 + boxW - 1, Y: y0 + boxH - 1}, gruid.Cell{Rune: '+', Style: bg})

	writeRow := func(row int, text string, st gruid.Style) {
		cx := x0 + 1
		for _, r := range text {
			if cx >= x0+boxW-1 {
				break
			}
			m.Grid.Set(gruid.Point{X: cx, Y: y0 + row}, gruid.Cell{Rune: r, Style: st})
			cx++
		}
	}

	// Title.
	writeRow(1, fmt.Sprintf("Inventory   [ Gold: %d g ]", p.Gold), hl)

	// Equipment section.
	writeRow(2, "[ Equipment ]", bg)
	for i, slot := range equipSlotOrder {
		cur := " "
		rowSt := bg
		if m.InvCursor == i {
			cur = ">"
			rowSt = hl
		}
		var text string
		if slot == SlotOffHand && p.isTwoHandedBlocked() {
			text = fmt.Sprintf("%s %-9s : (locked - 2H weapon equipped)", cur, slot.String())
		} else if item, ok := p.Equipment[slot]; ok {
			text = fmt.Sprintf("%s %-9s : %-22s %s", cur, slot.String(), item.Name, item.Description())
		} else {
			text = fmt.Sprintf("%s %-9s : (none)", cur, slot.String())
		}
		writeRow(3+i, text, rowSt)
	}

	// Bag section.
	bagHeaderRow := 3 + nSlots
	bagItemStartRow := bagHeaderRow + 1

	// Keep cursor in view by adjusting scroll.
	bagIdx := m.InvCursor - nSlots
	if bagIdx >= 0 {
		if bagIdx < m.InvScroll {
			m.InvScroll = bagIdx
		}
		if bagIdx >= m.InvScroll+constants.MaxVisibleBagItems {
			m.InvScroll = bagIdx - constants.MaxVisibleBagItems + 1
		}
	}
	maxScroll := max(0, len(p.Inventory)-constants.MaxVisibleBagItems)
	if m.InvScroll > maxScroll {
		m.InvScroll = maxScroll
	}

	bagHeader := fmt.Sprintf("[ Bag %d/%d ]", len(p.Inventory), constants.MaxInventorySize)
	if m.InvScroll > 0 {
		bagHeader += " (^ more)"
	}
	writeRow(bagHeaderRow, bagHeader, bg)

	if len(p.Inventory) == 0 {
		writeRow(bagItemStartRow, "  (empty)", bg)
	} else {
		for vi := 0; vi < visibleBag; vi++ {
			ii := m.InvScroll + vi
			if ii >= len(p.Inventory) {
				break
			}
			item := p.Inventory[ii]
			cur := " "
			rowSt := bg.WithFg(item.Color)
			if m.InvCursor == nSlots+ii {
				cur = ">"
				rowSt = hl
			}
			text := fmt.Sprintf("%s %-22s %s", cur, item.Name, item.Description())
			writeRow(bagItemStartRow+vi, text, rowSt)
		}
		if m.InvScroll+constants.MaxVisibleBagItems < len(p.Inventory) {
			writeRow(bagItemStartRow+visibleBag-1, "  ... (v more)", bg)
		}
	}

	// Footer.
	writeRow(boxH-2, "[j/k/\u2191\u2193] nav   [Enter] use/equip   [d] drop   [x] destroy   [i/Esc] close", bg)
}

func (m *Game) updateCamera() {
	sz := m.Grid.Size()
	viewW := sz.X
	viewH := sz.Y - 2 // top row: log bar, bottom row: HUD
	if viewW < 1 || viewH < 1 {
		m.Cam = gruid.Point{}
		return
	}

	mapSz := m.Mapgd.Size()
	halfW := viewW / 2
	halfH := viewH / 2

	camX := m.Player.Pos.X - halfW
	camY := m.Player.Pos.Y - halfH

	maxCamX := max(0, mapSz.X-viewW)
	maxCamY := max(0, mapSz.Y-viewH)

	if camX < 0 {
		camX = 0
	}
	if camY < 0 {
		camY = 0
	}
	if camX > maxCamX {
		camX = maxCamX
	}
	if camY > maxCamY {
		camY = maxCamY
	}

	m.Cam = gruid.Point{X: camX, Y: camY}
}

func (m *Game) mapToScreenPoint(p gruid.Point) gruid.Point {
	return gruid.Point{X: p.X - m.Cam.X, Y: p.Y - m.Cam.Y + 1}
}

func (m *Game) screenToMapPoint(p gruid.Point) (gruid.Point, bool) {
	sz := m.Grid.Size()
	// Top row (Y==0) is the log bar UI; bottom row (Y==sz.Y-1) is the HUD.
	// Neither row maps to game world coordinates.
	if p.Y == 0 || p.Y == sz.Y-1 {
		return gruid.Point{}, false
	}
	mp := gruid.Point{X: p.X + m.Cam.X, Y: p.Y - 1 + m.Cam.Y}
	return mp, m.Mapgd.Contains(mp)
}
