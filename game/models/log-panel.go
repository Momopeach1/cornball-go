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

func (lp *LogPanel) AddMessage(sz gruid.Point, format string, args ...any) {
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
	lp.clampLogScroll(sz)
}

func (lp *LogPanel) drawMessageLog(gd gruid.Grid) {
	sz := gd.Size()
	if sz.Y == 0 {
		return
	}

	for x := 0; x < sz.X; x++ {
		gd.Set(gruid.Point{X: x, Y: 0}, gruid.Cell{Rune: ' ', Style: gruid.Style{}.WithBg(constants.ColorDark)})
	}
	prefix := "[ > ] "
	latest := ""
	if len(lp.Messages) > 0 {
		latest = lp.Messages[len(lp.Messages)-1]
	}
	barText := prefix + latest
	lp.drawTextLine(gd, 0, barText, sz.X)

	if !lp.Expanded {
		return
	}

	panelRows := lp.logPanelRows(sz)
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
			gd.Set(gruid.Point{X: x, Y: y}, gruid.Cell{Rune: ' ', Style: gruid.Style{}.WithBg(constants.ColorDark)})
		}
	}

	if panelBottom-panelTop >= 2 && panelRight-panelLeft >= 2 {
		for x := panelLeft + 1; x < panelRight; x++ {
			topPt := gruid.Point{X: x, Y: panelTop}
			topCell := gd.At(topPt)
			topCell.Rune = '-'
			gd.Set(topPt, topCell)

			bottomPt := gruid.Point{X: x, Y: panelBottom - 1}
			bottomCell := gd.At(bottomPt)
			bottomCell.Rune = '-'
			gd.Set(bottomPt, bottomCell)
		}
		for y := panelTop + 1; y < panelBottom-1; y++ {
			leftPt := gruid.Point{X: panelLeft, Y: y}
			leftCell := gd.At(leftPt)
			leftCell.Rune = '|'
			gd.Set(leftPt, leftCell)

			rightPt := gruid.Point{X: panelRight, Y: y}
			rightCell := gd.At(rightPt)
			rightCell.Rune = '|'
			gd.Set(rightPt, rightCell)
		}
		topLeftPt := gruid.Point{X: panelLeft, Y: panelTop}
		topLeftCell := gd.At(topLeftPt)
		topLeftCell.Rune = '+'
		gd.Set(topLeftPt, topLeftCell)

		topRightPt := gruid.Point{X: panelRight, Y: panelTop}
		topRightCell := gd.At(topRightPt)
		topRightCell.Rune = '+'
		gd.Set(topRightPt, topRightCell)

		bottomLeftPt := gruid.Point{X: panelLeft, Y: panelBottom - 1}
		bottomLeftCell := gd.At(bottomLeftPt)
		bottomLeftCell.Rune = '+'
		gd.Set(bottomLeftPt, bottomLeftCell)

		bottomRightPt := gruid.Point{X: panelRight, Y: panelBottom - 1}
		bottomRightCell := gd.At(bottomRightPt)
		bottomRightCell.Rune = '+'
		gd.Set(bottomRightPt, bottomRightCell)
	}

	header := "Logs"
	lp.drawTextAt(gd, panelLeft+2, panelTop, header, panelRight-panelLeft-3)

	contentRows := lp.logContentRows(sz)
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
		lp.drawTextAt(gd, contentLeft, contentTop+row, message, contentWidth)
		row++
	}
}

func (lp *LogPanel) drawTextLine(gd gruid.Grid, y int, text string, maxWidth int) {
	x := 0
	for _, r := range text {
		if x >= maxWidth {
			break
		}
		p := gruid.Point{X: x, Y: y}
		cell := gd.At(p)
		cell.Rune = r
		gd.Set(p, cell)
		x++
	}
}

func (lp *LogPanel) drawTextAt(gd gruid.Grid, x, y int, text string, maxWidth int) {
	if maxWidth <= 0 {
		return
	}
	dx := 0
	for _, r := range text {
		if dx >= maxWidth {
			break
		}
		p := gruid.Point{X: x + dx, Y: y}
		cell := gd.At(p)
		cell.Rune = r
		gd.Set(p, cell)
		dx++
	}
}

func (lp *LogPanel) logPanelRows(sz gruid.Point) int {
	maxRows := sz.Y - 1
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

func (lp *LogPanel) logContentRows(sz gruid.Point) int {
	rows := lp.logPanelRows(sz) - 2
	if rows < 0 {
		return 0
	}
	return rows
}

// handleLogKey keeps *Game because it needs to call m.stopAuto() and clear m.Path.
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

	sz := m.Grid.Size()
	switch msg.Key {
	case "k", "K", gruid.KeyArrowUp:
		lp.scrollLogUp(sz, 1)
		return true
	case "j", "J", gruid.KeyArrowDown:
		lp.scrollLogDown(sz, 1)
		return true
	case gruid.KeyPageUp:
		lp.scrollLogUp(sz, lp.logPanelRows(sz)-1)
		return true
	case gruid.KeyPageDown:
		lp.scrollLogDown(sz, lp.logPanelRows(sz)-1)
		return true
	case gruid.KeyHome:
		lp.Scroll = lp.maxLogScroll(sz)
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

func (lp *LogPanel) scrollLogUp(sz gruid.Point, step int) {
	if step < 1 {
		step = 1
	}
	lp.Scroll += step
	lp.clampLogScroll(sz)
}

func (lp *LogPanel) scrollLogDown(sz gruid.Point, step int) {
	if step < 1 {
		step = 1
	}
	lp.Scroll -= step
	lp.clampLogScroll(sz)
}

func (lp *LogPanel) clampLogScroll(sz gruid.Point) {
	maxScroll := lp.maxLogScroll(sz)
	if lp.Scroll < 0 {
		lp.Scroll = 0
	}
	if lp.Scroll > maxScroll {
		lp.Scroll = maxScroll
	}
}

func (lp *LogPanel) maxLogScroll(sz gruid.Point) int {
	contentRows := lp.logContentRows(sz)
	if contentRows < 1 {
		contentRows = 1
	}
	return max(0, len(lp.Messages)-contentRows)
}

func (lp *LogPanel) inTopLogBar(sz gruid.Point, p gruid.Point) bool {
	return p.Y == 0 && p.X >= 0 && p.X < sz.X
}

func (lp *LogPanel) inLogPanel(sz gruid.Point, p gruid.Point) bool {
	if !lp.Expanded {
		return false
	}
	rows := lp.logPanelRows(sz)
	return p.Y >= 1 && p.Y < 1+rows
}
