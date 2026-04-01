package models

import (
	"codeberg.org/anaseto/gruid"
	"github.com/Momopeach1/cornball-go/game/constants"
	"github.com/Momopeach1/cornball-go/game/utils"
)

func (m *Game) drawMapLayer() {
	gridSz := m.Grid.Size()
	viewW := gridSz.X
	viewH := gridSz.Y - 1 // top row reserved for log bar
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
