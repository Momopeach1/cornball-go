package models

import (
	"fmt"

	"codeberg.org/anaseto/gruid"
	"github.com/Momopeach1/cornball-go/game/constants"
)

type LogPanel struct {
	Messages []string
	Expanded bool
	Scroll   int
}

func NewLogPanel() *LogPanel {
	return &LogPanel{
		Messages: []string{},
		Expanded: false,
		Scroll:   0,
	}
}

func (lp *LogPanel) AddMessage(m *Game, format string, args ...any) {
	msg := fmt.Sprintf(format, args...)
	if msg == "" {
		return
	}
	lp.Messages = append(lp.Messages, msg)
	lp.Scroll = 0

	const maxLog = 200
	if len(lp.Messages) > maxLog {
		lp.Messages = lp.Messages[len(lp.Messages)-maxLog:]
	}
	lp.clampLogScroll(m)
}

func (lp *LogPanel) drawMessageLog(m *Game) {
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
	if len(lp.Messages) > 0 {
		latest = lp.Messages[len(lp.Messages)-1]
	}
	barText := prefix + latest
	lp.drawTextLine(m, 0, barText, sz.X)

	if !lp.Expanded {
		return
	}

	panelRows := lp.logPanelRows(m)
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
	lp.drawTextAt(m, panelLeft+2, panelTop, header, panelRight-panelLeft-3)

	contentRows := lp.logContentRows(m)
	if contentRows <= 0 {
		return
	}

	total := len(lp.Messages)
	maxScroll := max(0, total-contentRows)
	if lp.Scroll > maxScroll {
		lp.Scroll = maxScroll
	}
	if lp.Scroll < 0 {
		lp.Scroll = 0
	}

	end := total - lp.Scroll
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
		message := prefix + lp.Messages[i]
		lp.drawTextAt(m, contentLeft, contentTop+row, message, contentWidth)
		row++
	}
}

func (lp *LogPanel) drawTextLine(m *Game, y int, text string, maxWidth int) {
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

func (lp *LogPanel) drawTextAt(m *Game, x, y int, text string, maxWidth int) {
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

func (lp *LogPanel) logPanelRows(m *Game) int {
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

func (lp *LogPanel) logContentRows(m *Game) int {
	rows := lp.logPanelRows(m) - 2 // minus border top and bottom
	if rows < 0 {
		return 0
	}
	return rows
}

func (lp *LogPanel) handleLogKey(m *Game, msg gruid.MsgKeyDown) bool {
	switch msg.Key {
	case gruid.KeyTab:
		lp.Expanded = !lp.Expanded
		lp.Scroll = 0
		m.stopAuto()
		m.Path = nil
		return true
	}

	if !lp.Expanded {
		return false
	}

	switch msg.Key {
	case "k", "K", gruid.KeyArrowUp:
		lp.scrollLogUp(m, 1)
		return true
	case "j", "J", gruid.KeyArrowDown:
		lp.scrollLogDown(m, 1)
		return true
	case gruid.KeyPageUp:
		lp.scrollLogUp(m, lp.logPanelRows(m)-1)
		return true
	case gruid.KeyPageDown:
		lp.scrollLogDown(m, lp.logPanelRows(m)-1)
		return true
	case gruid.KeyHome:
		lp.Scroll = lp.maxLogScroll(m)
		return true
	case gruid.KeyEnd:
		lp.Scroll = 0
		return true
	case gruid.KeyEscape:
		lp.Expanded = false
		return true
	}

	return false
}

func (lp *LogPanel) scrollLogUp(m *Game, step int) {
	if step < 1 {
		step = 1
	}
	lp.Scroll += step
	lp.clampLogScroll(m)
}

func (lp *LogPanel) scrollLogDown(m *Game, step int) {
	if step < 1 {
		step = 1
	}
	lp.Scroll -= step
	lp.clampLogScroll(m)
}

func (lp *LogPanel) clampLogScroll(m *Game) {
	maxScroll := lp.maxLogScroll(m)
	if lp.Scroll < 0 {
		lp.Scroll = 0
	}
	if lp.Scroll > maxScroll {
		lp.Scroll = maxScroll
	}
}

func (lp *LogPanel) maxLogScroll(m *Game) int {
	contentRows := lp.logContentRows(m)
	if contentRows < 1 {
		contentRows = 1
	}
	return max(0, len(lp.Messages)-contentRows)
}

func (lp *LogPanel) inTopLogBar(m *Game, p gruid.Point) bool {
	sz := m.Grid.Size()
	return p.Y == 0 && p.X >= 0 && p.X < sz.X
}

func (lp *LogPanel) inLogPanel(m *Game, p gruid.Point) bool {
	if !lp.Expanded {
		return false
	}
	rows := lp.logPanelRows(m)
	return p.Y >= 1 && p.Y < 1+rows
}
