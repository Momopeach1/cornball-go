package models

import (
	"fmt"

	"codeberg.org/anaseto/gruid"
	"github.com/Momopeach1/cornball-go/game/constants"
	"github.com/Momopeach1/cornball-go/game/utils"
)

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
				m.Grid.Set(screenPos, gruid.Cell{Rune: 'g', Style: gruid.Style{}.WithFg(constants.ColorLOS)})
			}
			continue
		}

		// Draw memory only if seen before and the last-seen position is currently out of sight.
		if mon.Seen {
			lastSeenVisible := m.Fov.Visible(mon.LastSeenPos) && utils.Distance(mon.LastSeenPos, m.Player.Pos) <= constants.MaxLOS
			lastSeenScreenPos := m.mapToScreenPoint(mon.LastSeenPos)
			if !lastSeenVisible && utils.Explored(m.Mapgd.At(mon.LastSeenPos)) && m.Grid.Contains(lastSeenScreenPos) {
				m.Grid.Set(lastSeenScreenPos, gruid.Cell{Rune: 'g', Style: gruid.Style{}.WithBg(constants.ColorDark)})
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
	floor := fmt.Sprintf("Floor:%d", m.Floor)
	hud := fmt.Sprintf(" %-12s %-16s %-18s %s", hpBar, stats, level, floor)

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
	writeRow(3, fmt.Sprintf("Killed by: %s", m.KilledBy), bgSt)
	writeRow(4, fmt.Sprintf("Floor: %d   Level: %d   XP: %d/%d", m.Floor, p.Level, p.XP, p.NextXP), bgSt)
	writeRow(5, fmt.Sprintf("Monsters defeated: %d", m.MonstersKilled), bgSt)
	writeRow(7, "[ R ] Restart      [ Q ] Quit", bgSt)
}
