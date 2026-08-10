package models

import (
	"fmt"

	"codeberg.org/anaseto/gruid"
	"codeberg.org/anaseto/gruid/rl"
	"github.com/Momopeach1/cornball-go/game/constants"
	"github.com/Momopeach1/cornball-go/game/utils"
)

func mapToScreen(p, cam gruid.Point) gruid.Point {
	return gruid.Point{X: p.X - cam.X, Y: p.Y - cam.Y + 1}
}

func drawTitleScreen(gd gruid.Grid, cursor int) {
	sz := gd.Size()
	bg := gruid.Style{}.WithBg(constants.ColorDark)
	hl := bg.WithFg(constants.ColorPlayer)

	for y := 0; y < sz.Y; y++ {
		for x := 0; x < sz.X; x++ {
			gd.Set(gruid.Point{X: x, Y: y}, gruid.Cell{Rune: ' ', Style: bg})
		}
	}

	boxW := 44
	boxH := 12
	x0 := (sz.X - boxW) / 2
	y0 := (sz.Y - boxH) / 2

	for x := x0 + 1; x < x0+boxW-1; x++ {
		gd.Set(gruid.Point{X: x, Y: y0}, gruid.Cell{Rune: '-', Style: bg})
		gd.Set(gruid.Point{X: x, Y: y0 + boxH - 1}, gruid.Cell{Rune: '-', Style: bg})
	}
	for y := y0 + 1; y < y0+boxH-1; y++ {
		gd.Set(gruid.Point{X: x0, Y: y}, gruid.Cell{Rune: '|', Style: bg})
		gd.Set(gruid.Point{X: x0 + boxW - 1, Y: y}, gruid.Cell{Rune: '|', Style: bg})
	}
	gd.Set(gruid.Point{X: x0, Y: y0}, gruid.Cell{Rune: '+', Style: bg})
	gd.Set(gruid.Point{X: x0 + boxW - 1, Y: y0}, gruid.Cell{Rune: '+', Style: bg})
	gd.Set(gruid.Point{X: x0, Y: y0 + boxH - 1}, gruid.Cell{Rune: '+', Style: bg})
	gd.Set(gruid.Point{X: x0 + boxW - 1, Y: y0 + boxH - 1}, gruid.Cell{Rune: '+', Style: bg})

	writeCentered := func(row int, text string, st gruid.Style) {
		cx := x0 + (boxW-len(text))/2
		for _, r := range text {
			if cx >= x0+boxW-1 {
				break
			}
			gd.Set(gruid.Point{X: cx, Y: y0 + row}, gruid.Cell{Rune: r, Style: st})
			cx++
		}
	}

	writeCentered(1, "CORNBALL", hl)
	writeCentered(2, "A tiny roguelike", bg)
	for i, entry := range titleMenuEntries {
		st := bg
		if i == cursor {
			st = hl
		}
		row := 4 + i
		cx := x0 + (boxW-len(entry))/2
		for _, r := range entry {
			if cx >= x0+boxW-1 {
				break
			}
			gd.Set(gruid.Point{X: cx, Y: y0 + row}, gruid.Cell{Rune: r, Style: st})
			cx++
		}
		selX := x0 + (boxW-len(entry))/2 - 2
		if selX > x0 {
			selRune := ' '
			if i == cursor {
				selRune = '>'
			}
			gd.Set(gruid.Point{X: selX, Y: y0 + row}, gruid.Cell{Rune: selRune, Style: st})
		}
	}
	writeCentered(boxH-2, "[j/k] nav   [Enter] select", bg)
}

func drawCharacterCreationScreen(gd gruid.Grid, c CharCreation) {
	sz := gd.Size()
	bg := gruid.Style{}.WithBg(constants.ColorDark)
	hl := bg.WithFg(constants.ColorPlayer)

	for y := 0; y < sz.Y; y++ {
		for x := 0; x < sz.X; x++ {
			gd.Set(gruid.Point{X: x, Y: y}, gruid.Cell{Rune: ' ', Style: bg})
		}
	}

	if c.StepIdx < 0 || c.StepIdx >= len(c.Steps) {
		return
	}
	step := c.Steps[c.StepIdx]

	boxW := 70
	boxH := 16
	x0 := (sz.X - boxW) / 2
	y0 := (sz.Y - boxH) / 2

	for x := x0 + 1; x < x0+boxW-1; x++ {
		gd.Set(gruid.Point{X: x, Y: y0}, gruid.Cell{Rune: '-', Style: bg})
		gd.Set(gruid.Point{X: x, Y: y0 + boxH - 1}, gruid.Cell{Rune: '-', Style: bg})
	}
	for y := y0 + 1; y < y0+boxH-1; y++ {
		gd.Set(gruid.Point{X: x0, Y: y}, gruid.Cell{Rune: '|', Style: bg})
		gd.Set(gruid.Point{X: x0 + boxW - 1, Y: y}, gruid.Cell{Rune: '|', Style: bg})
	}
	gd.Set(gruid.Point{X: x0, Y: y0}, gruid.Cell{Rune: '+', Style: bg})
	gd.Set(gruid.Point{X: x0 + boxW - 1, Y: y0}, gruid.Cell{Rune: '+', Style: bg})
	gd.Set(gruid.Point{X: x0, Y: y0 + boxH - 1}, gruid.Cell{Rune: '+', Style: bg})
	gd.Set(gruid.Point{X: x0 + boxW - 1, Y: y0 + boxH - 1}, gruid.Cell{Rune: '+', Style: bg})

	writeCentered := func(row int, text string, st gruid.Style) {
		cx := x0 + (boxW-len(text))/2
		for _, r := range text {
			if cx >= x0+boxW-1 {
				break
			}
			gd.Set(gruid.Point{X: cx, Y: y0 + row}, gruid.Cell{Rune: r, Style: st})
			cx++
		}
	}

	writeCentered(1, "Character Creation", hl)
	writeCentered(2, fmt.Sprintf("Step %d/%d", c.StepIdx+1, len(c.Steps)), bg)
	writeCentered(3, step.Title, hl)
	writeCentered(4, step.Description, bg)

	for i, option := range step.Options {
		st := bg
		if i == c.Cursor {
			st = hl
		}
		row := 6 + i
		cx := x0 + (boxW-len(option))/2
		for _, r := range option {
			if cx >= x0+boxW-1 {
				break
			}
			gd.Set(gruid.Point{X: cx, Y: y0 + row}, gruid.Cell{Rune: r, Style: st})
			cx++
		}
		selX := x0 + (boxW-len(option))/2 - 2
		if selX > x0 {
			selRune := ' '
			if i == c.Cursor {
				selRune = '>'
			}
			gd.Set(gruid.Point{X: selX, Y: y0 + row}, gruid.Cell{Rune: selRune, Style: st})
		}
	}

	if len(step.Options) > 0 {
		if tpl, ok := ClassTemplateByName(step.Options[c.Cursor]); ok {
			stats := fmt.Sprintf("HP:%d  STR:%d INT:%d VIT:%d DEX:%d", tpl.BaseHP(), tpl.BaseSTR, tpl.BaseINT, tpl.BaseVIT, tpl.BaseDEX)
			writeCentered(boxH-4, stats, bg)
			writeCentered(boxH-3, tpl.Description, bg)
		}
	}
	writeCentered(boxH-2, "[j/k] nav   [Enter] next   [Esc] back", bg)
}

func drawMapLayer(gd gruid.Grid, mapgd rl.Grid, cam gruid.Point, fov *rl.FOV, playerPos gruid.Point) {
	gridSz := gd.Size()
	viewW := gridSz.X
	viewH := gridSz.Y - 2
	if viewW < 1 || viewH < 1 {
		return
	}

	mapSz := mapgd.Size()
	startX := max(0, cam.X)
	startY := max(0, cam.Y)
	endX := min(mapSz.X, startX+viewW)
	endY := min(mapSz.Y, startY+viewH)

	for y := startY; y < endY; y++ {
		for x := startX; x < endX; x++ {
			p := gruid.Point{X: x, Y: y}
			c := mapgd.At(p)
			screenP := mapToScreen(p, cam)
			st := gruid.Style{}
			if fov.Visible(p) && utils.Distance(p, playerPos) <= constants.MaxLOS {
				st = st.WithFg(constants.ColorLOS)
			} else {
				st = st.WithBg(constants.ColorDark)
			}

			switch {
			case p == playerPos:
				gd.Set(screenP, gruid.Cell{Rune: '@', Style: st.WithFg(constants.ColorPlayer)})
			case !utils.Explored(c):
				gd.Set(screenP, gruid.Cell{Rune: ' ', Style: st})
			case utils.Cell(c) == constants.Wall:
				gd.Set(screenP, gruid.Cell{Rune: '#', Style: st})
			case utils.Cell(c) == constants.StairsDown:
				gd.Set(screenP, gruid.Cell{Rune: '>', Style: st})
			case utils.Cell(c) == constants.StairsUp:
				gd.Set(screenP, gruid.Cell{Rune: '<', Style: st})
			case utils.Cell(c) == constants.Ground:
				gd.Set(screenP, gruid.Cell{Rune: '.', Style: st})
			}
		}
	}
}

func drawMonsterLayer(gd gruid.Grid, mapgd rl.Grid, monsters []*Monster, fov *rl.FOV, playerPos gruid.Point, cam gruid.Point) {
	for _, mon := range monsters {
		visibleNow := fov.Visible(mon.Pos) && utils.Distance(mon.Pos, playerPos) <= constants.MaxLOS
		screenPos := mapToScreen(mon.Pos, cam)

		if visibleNow {
			mon.RenderSeen = true
			mon.RenderLastSeenPos = mon.Pos
			if gd.Contains(screenPos) {
				gd.Set(screenPos, gruid.Cell{Rune: mon.Glyph, Style: gruid.Style{}.WithFg(mon.Color)})
			}
			continue
		}

		if mon.RenderSeen {
			lastSeenVisible := fov.Visible(mon.RenderLastSeenPos) && utils.Distance(mon.RenderLastSeenPos, playerPos) <= constants.MaxLOS
			lastSeenScreenPos := mapToScreen(mon.RenderLastSeenPos, cam)
			if !lastSeenVisible && utils.Explored(mapgd.At(mon.RenderLastSeenPos)) && gd.Contains(lastSeenScreenPos) {
				gd.Set(lastSeenScreenPos, gruid.Cell{Rune: mon.Glyph, Style: gruid.Style{}.WithBg(constants.ColorDark)})
			}
		}
	}
}

func drawPathLayer(gd gruid.Grid, path []gruid.Point, cam gruid.Point) {
	for _, p := range path {
		screenP := mapToScreen(p, cam)
		if !gd.Contains(screenP) {
			continue
		}
		c := gd.At(screenP)
		gd.Set(screenP, c.WithStyle(c.Style.WithAttrs(constants.AttrReverse)))
	}
}

func drawItemLayer(gd gruid.Grid, items map[gruid.Point]*Item, fov *rl.FOV, playerPos gruid.Point, cam gruid.Point) {
	if items == nil {
		return
	}
	for pos, item := range items {
		if !fov.Visible(pos) || utils.Distance(pos, playerPos) > constants.MaxLOS {
			continue
		}
		screenP := mapToScreen(pos, cam)
		if !gd.Contains(screenP) {
			continue
		}
		gd.Set(screenP, gruid.Cell{Rune: item.Glyph, Style: gruid.Style{}.WithFg(item.Color)})
	}
}

func drawTargetLayer(gd gruid.Grid, playerPos gruid.Point, cursor gruid.Point, cam gruid.Point) {
	lineSt := gruid.Style{}.WithAttrs(constants.AttrReverse)
	cursorSt := lineSt.WithFg(constants.ColorPlayer)

	for _, p := range bresenhamLine(playerPos, cursor) {
		if p == cursor {
			continue
		}
		screenP := mapToScreen(p, cam)
		if !gd.Contains(screenP) {
			continue
		}
		c := gd.At(screenP)
		gd.Set(screenP, c.WithStyle(c.Style.WithAttrs(constants.AttrReverse)))
	}

	screenTo := mapToScreen(cursor, cam)
	if gd.Contains(screenTo) {
		gd.Set(screenTo, gruid.Cell{Rune: 'X', Style: cursorSt})
	}
}

func drawHUD(gd gruid.Grid, p *Player, floor int) {
	sz := gd.Size()
	if sz.Y < 2 {
		return
	}
	hudY := sz.Y - 1
	hudBg := gruid.Style{}.WithBg(constants.ColorDark)

	for x := 0; x < sz.X; x++ {
		gd.Set(gruid.Point{X: x, Y: hudY}, gruid.Cell{Rune: ' ', Style: hudBg})
	}

	hpBar := fmt.Sprintf("HP:%d/%d", p.HP, p.MaxHP)
	var mpBar string
	if p.MaxMana > 0 {
		mpBar = fmt.Sprintf(" MP:%d/%d", p.Mana, p.MaxMana)
	}
	level := fmt.Sprintf("Lv:%d XP:%d/%d", p.Level, p.XP, p.NextXP)
	gold := fmt.Sprintf("$:%d", p.Gold)
	floorStr := fmt.Sprintf("Floor:%d", floor)
	hud := fmt.Sprintf(" %-12s%-10s %-18s %-8s %s", hpBar, mpBar, level, gold, floorStr)

	x := 0
	hpEnd := len(" " + hpBar)
	mpEnd := hpEnd + len(mpBar)
	for _, r := range hud {
		if x >= sz.X {
			break
		}
		st := hudBg
		if x < hpEnd {
			st = st.WithFg(constants.ColorPlayer)
		} else if x < mpEnd {
			st = st.WithFg(constants.ColorRanged)
		}
		gd.Set(gruid.Point{X: x, Y: hudY}, gruid.Cell{Rune: r, Style: st})
		x++
	}
}

func drawTransitionPrompt(gd gruid.Grid, delta int) {
	sz := gd.Size()
	boxW := 54
	boxH := 7
	x0 := (sz.X - boxW) / 2
	y0 := (sz.Y - boxH) / 2

	bg := gruid.Style{}.WithBg(constants.ColorDark)
	hl := bg.WithFg(constants.ColorPlayer)

	for y := y0; y < y0+boxH; y++ {
		for x := x0; x < x0+boxW; x++ {
			gd.Set(gruid.Point{X: x, Y: y}, gruid.Cell{Rune: ' ', Style: bg})
		}
	}

	for x := x0 + 1; x < x0+boxW-1; x++ {
		gd.Set(gruid.Point{X: x, Y: y0}, gruid.Cell{Rune: '-', Style: bg})
		gd.Set(gruid.Point{X: x, Y: y0 + boxH - 1}, gruid.Cell{Rune: '-', Style: bg})
	}
	for y := y0 + 1; y < y0+boxH-1; y++ {
		gd.Set(gruid.Point{X: x0, Y: y}, gruid.Cell{Rune: '|', Style: bg})
		gd.Set(gruid.Point{X: x0 + boxW - 1, Y: y}, gruid.Cell{Rune: '|', Style: bg})
	}
	gd.Set(gruid.Point{X: x0, Y: y0}, gruid.Cell{Rune: '+', Style: bg})
	gd.Set(gruid.Point{X: x0 + boxW - 1, Y: y0}, gruid.Cell{Rune: '+', Style: bg})
	gd.Set(gruid.Point{X: x0, Y: y0 + boxH - 1}, gruid.Cell{Rune: '+', Style: bg})
	gd.Set(gruid.Point{X: x0 + boxW - 1, Y: y0 + boxH - 1}, gruid.Cell{Rune: '+', Style: bg})

	writeRow := func(row int, text string, st gruid.Style) {
		cx := x0 + (boxW-len(text))/2
		for _, r := range text {
			if cx >= x0+boxW-1 {
				break
			}
			gd.Set(gruid.Point{X: cx, Y: y0 + row}, gruid.Cell{Rune: r, Style: st})
			cx++
		}
	}

	title := "Use Stairway?"
	action := "Descend to the next floor"
	if delta < 0 {
		action = "Ascend to the previous floor"
	}
	writeRow(1, title, hl)
	writeRow(3, action, bg)
	writeRow(5, "[ Y ] Yes      [ N ] No", bg)
}

func drawPauseMenu(gd gruid.Grid, pause PauseUI) {
	sz := gd.Size()
	boxW := 36
	boxH := 11
	x0 := (sz.X - boxW) / 2
	viewH := sz.Y - 2
	y0 := 1 + (viewH-boxH)/2

	bg := gruid.Style{}.WithBg(constants.ColorDark)
	hl := bg.WithFg(constants.ColorPlayer)

	for y := y0; y < y0+boxH; y++ {
		for x := x0; x < x0+boxW; x++ {
			gd.Set(gruid.Point{X: x, Y: y}, gruid.Cell{Rune: ' ', Style: bg})
		}
	}
	for x := x0 + 1; x < x0+boxW-1; x++ {
		gd.Set(gruid.Point{X: x, Y: y0}, gruid.Cell{Rune: '-', Style: bg})
		gd.Set(gruid.Point{X: x, Y: y0 + boxH - 1}, gruid.Cell{Rune: '-', Style: bg})
	}
	for y := y0 + 1; y < y0+boxH-1; y++ {
		gd.Set(gruid.Point{X: x0, Y: y}, gruid.Cell{Rune: '|', Style: bg})
		gd.Set(gruid.Point{X: x0 + boxW - 1, Y: y}, gruid.Cell{Rune: '|', Style: bg})
	}
	gd.Set(gruid.Point{X: x0, Y: y0}, gruid.Cell{Rune: '+', Style: bg})
	gd.Set(gruid.Point{X: x0 + boxW - 1, Y: y0}, gruid.Cell{Rune: '+', Style: bg})
	gd.Set(gruid.Point{X: x0, Y: y0 + boxH - 1}, gruid.Cell{Rune: '+', Style: bg})
	gd.Set(gruid.Point{X: x0 + boxW - 1, Y: y0 + boxH - 1}, gruid.Cell{Rune: '+', Style: bg})

	writeCentered := func(row int, text string, st gruid.Style) {
		cx := x0 + (boxW-len(text))/2
		for _, r := range text {
			if cx >= x0+boxW-1 {
				break
			}
			gd.Set(gruid.Point{X: cx, Y: y0 + row}, gruid.Cell{Rune: r, Style: st})
			cx++
		}
	}

	writeCentered(1, "Paused", hl)
	for i, entry := range pauseMenuEntries {
		st := bg
		if i == pause.Cursor {
			st = hl
		}
		row := 3 + i
		cx := x0 + (boxW-len(entry))/2
		for _, r := range entry {
			if cx >= x0+boxW-1 {
				break
			}
			gd.Set(gruid.Point{X: cx, Y: y0 + row}, gruid.Cell{Rune: r, Style: st})
			cx++
		}
		selX := x0 + (boxW-len(entry))/2 - 2
		if selX > x0 {
			selRune := ' '
			if i == pause.Cursor {
				selRune = '>'
			}
			gd.Set(gruid.Point{X: selX, Y: y0 + row}, gruid.Cell{Rune: selRune, Style: st})
		}
	}
}

func drawQuitConfirm(gd gruid.Grid, pause PauseUI, dirtyRun bool) {
	sz := gd.Size()
	boxW := 58
	boxH := 9
	x0 := (sz.X - boxW) / 2
	viewH := sz.Y - 2
	y0 := 1 + (viewH-boxH)/2

	bg := gruid.Style{}.WithBg(constants.ColorDark)
	hl := bg.WithFg(constants.ColorPlayer)

	for y := y0; y < y0+boxH; y++ {
		for x := x0; x < x0+boxW; x++ {
			gd.Set(gruid.Point{X: x, Y: y}, gruid.Cell{Rune: ' ', Style: bg})
		}
	}
	for x := x0 + 1; x < x0+boxW-1; x++ {
		gd.Set(gruid.Point{X: x, Y: y0}, gruid.Cell{Rune: '-', Style: bg})
		gd.Set(gruid.Point{X: x, Y: y0 + boxH - 1}, gruid.Cell{Rune: '-', Style: bg})
	}
	for y := y0 + 1; y < y0+boxH-1; y++ {
		gd.Set(gruid.Point{X: x0, Y: y}, gruid.Cell{Rune: '|', Style: bg})
		gd.Set(gruid.Point{X: x0 + boxW - 1, Y: y}, gruid.Cell{Rune: '|', Style: bg})
	}
	gd.Set(gruid.Point{X: x0, Y: y0}, gruid.Cell{Rune: '+', Style: bg})
	gd.Set(gruid.Point{X: x0 + boxW - 1, Y: y0}, gruid.Cell{Rune: '+', Style: bg})
	gd.Set(gruid.Point{X: x0, Y: y0 + boxH - 1}, gruid.Cell{Rune: '+', Style: bg})
	gd.Set(gruid.Point{X: x0 + boxW - 1, Y: y0 + boxH - 1}, gruid.Cell{Rune: '+', Style: bg})

	writeCentered := func(row int, text string, st gruid.Style) {
		cx := x0 + (boxW-len(text))/2
		for _, r := range text {
			if cx >= x0+boxW-1 {
				break
			}
			gd.Set(gruid.Point{X: cx, Y: y0 + row}, gruid.Cell{Rune: r, Style: st})
			cx++
		}
	}

	action := "exit the game"
	switch pause.QuitAction {
	case QuitActionSaveAndQuit:
		action = "save and quit"
	case QuitActionQuitToTitle:
		action = "quit to title"
	}
	writeCentered(1, "Are you sure?", hl)
	writeCentered(3, fmt.Sprintf("You are about to %s.", action), bg)
	if dirtyRun {
		writeCentered(4, "Unsaved progress will be lost.", hl)
	}
	writeCentered(6, "[ Y ] Yes      [ N ] No", bg)
}

func drawGameOver(gd gruid.Grid, p *Player, floor int, monstersKilled int) {
	sz := gd.Size()

	boxW := 52
	boxH := 10
	x0 := (sz.X - boxW) / 2
	y0 := (sz.Y - boxH) / 2

	bgSt := gruid.Style{}.WithBg(constants.ColorDark)
	hlSt := bgSt.WithFg(constants.ColorPlayer)

	for y := y0; y < y0+boxH; y++ {
		for x := x0; x < x0+boxW; x++ {
			gd.Set(gruid.Point{X: x, Y: y}, gruid.Cell{Rune: ' ', Style: bgSt})
		}
	}

	for x := x0 + 1; x < x0+boxW-1; x++ {
		gd.Set(gruid.Point{X: x, Y: y0}, gruid.Cell{Rune: '-', Style: bgSt})
		gd.Set(gruid.Point{X: x, Y: y0 + boxH - 1}, gruid.Cell{Rune: '-', Style: bgSt})
	}
	for y := y0 + 1; y < y0+boxH-1; y++ {
		gd.Set(gruid.Point{X: x0, Y: y}, gruid.Cell{Rune: '|', Style: bgSt})
		gd.Set(gruid.Point{X: x0 + boxW - 1, Y: y}, gruid.Cell{Rune: '|', Style: bgSt})
	}
	gd.Set(gruid.Point{X: x0, Y: y0}, gruid.Cell{Rune: '+', Style: bgSt})
	gd.Set(gruid.Point{X: x0 + boxW - 1, Y: y0}, gruid.Cell{Rune: '+', Style: bgSt})
	gd.Set(gruid.Point{X: x0, Y: y0 + boxH - 1}, gruid.Cell{Rune: '+', Style: bgSt})
	gd.Set(gruid.Point{X: x0 + boxW - 1, Y: y0 + boxH - 1}, gruid.Cell{Rune: '+', Style: bgSt})

	writeRow := func(row int, text string, st gruid.Style) {
		cx := x0 + (boxW-len(text))/2
		for _, r := range text {
			if cx >= x0+boxW-1 {
				break
			}
			gd.Set(gruid.Point{X: cx, Y: y0 + row}, gruid.Cell{Rune: r, Style: st})
			cx++
		}
	}

	writeRow(1, "* YOU DIED *", hlSt)
	writeRow(3, fmt.Sprintf("Killed by: %s", p.KilledBy), bgSt)
	writeRow(4, fmt.Sprintf("Floor: %d   Level: %d   XP: %d/%d", floor, p.Level, p.XP, p.NextXP), bgSt)
	writeRow(5, fmt.Sprintf("Monsters defeated: %d", monstersKilled), bgSt)
	writeRow(7, "[ R ] Restart      [ Q ] Quit", bgSt)
}

func drawInventory(gd gruid.Grid, p *Player, inv *InventoryUI) {
	sz := gd.Size()

	nSlots := len(equipSlotOrder)
	total := nSlots + len(p.Inventory)
	if total == 0 {
		total = nSlots
	}
	if inv.Cursor >= total {
		inv.Cursor = total - 1
	}

	visibleBag := min(len(p.Inventory), constants.MaxVisibleBagItems)
	if visibleBag == 0 {
		visibleBag = 1
	}

	const boxW = 66
	fixedRows := 3 + nSlots + 1
	boxH := fixedRows + visibleBag + 1 + 2
	if boxH > sz.Y-2 {
		boxH = sz.Y - 2
	}
	x0 := (sz.X - boxW) / 2
	y0 := (sz.Y - boxH) / 2

	bg := gruid.Style{}.WithBg(constants.ColorDark)
	hl := bg.WithFg(constants.ColorPlayer)

	for y := y0; y < y0+boxH; y++ {
		for x := x0; x < x0+boxW; x++ {
			gd.Set(gruid.Point{X: x, Y: y}, gruid.Cell{Rune: ' ', Style: bg})
		}
	}
	for x := x0 + 1; x < x0+boxW-1; x++ {
		gd.Set(gruid.Point{X: x, Y: y0}, gruid.Cell{Rune: '-', Style: bg})
		gd.Set(gruid.Point{X: x, Y: y0 + boxH - 1}, gruid.Cell{Rune: '-', Style: bg})
	}
	for y := y0 + 1; y < y0+boxH-1; y++ {
		gd.Set(gruid.Point{X: x0, Y: y}, gruid.Cell{Rune: '|', Style: bg})
		gd.Set(gruid.Point{X: x0 + boxW - 1, Y: y}, gruid.Cell{Rune: '|', Style: bg})
	}
	gd.Set(gruid.Point{X: x0, Y: y0}, gruid.Cell{Rune: '+', Style: bg})
	gd.Set(gruid.Point{X: x0 + boxW - 1, Y: y0}, gruid.Cell{Rune: '+', Style: bg})
	gd.Set(gruid.Point{X: x0, Y: y0 + boxH - 1}, gruid.Cell{Rune: '+', Style: bg})
	gd.Set(gruid.Point{X: x0 + boxW - 1, Y: y0 + boxH - 1}, gruid.Cell{Rune: '+', Style: bg})

	writeRow := func(row int, text string, st gruid.Style) {
		cx := x0 + 1
		for _, r := range text {
			if cx >= x0+boxW-1 {
				break
			}
			gd.Set(gruid.Point{X: cx, Y: y0 + row}, gruid.Cell{Rune: r, Style: st})
			cx++
		}
	}

	writeRow(1, fmt.Sprintf("Inventory   [ Gold: %d g ]", p.Gold), hl)

	writeRow(2, "[ Equipment ]", bg)
	for i, slot := range equipSlotOrder {
		cur := " "
		rowSt := bg
		if inv.Cursor == i {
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

	bagHeaderRow := 3 + nSlots
	bagItemStartRow := bagHeaderRow + 1

	bagIdx := inv.Cursor - nSlots
	if bagIdx >= 0 {
		if bagIdx < inv.Scroll {
			inv.Scroll = bagIdx
		}
		if bagIdx >= inv.Scroll+constants.MaxVisibleBagItems {
			inv.Scroll = bagIdx - constants.MaxVisibleBagItems + 1
		}
	}
	maxScroll := max(0, len(p.Inventory)-constants.MaxVisibleBagItems)
	if inv.Scroll > maxScroll {
		inv.Scroll = maxScroll
	}

	bagHeader := fmt.Sprintf("[ Bag %d/%d ]", len(p.Inventory), constants.MaxInventorySize)
	if inv.Scroll > 0 {
		bagHeader += " (^ more)"
	}
	writeRow(bagHeaderRow, bagHeader, bg)

	if len(p.Inventory) == 0 {
		writeRow(bagItemStartRow, "  (empty)", bg)
	} else {
		for vi := 0; vi < visibleBag; vi++ {
			ii := inv.Scroll + vi
			if ii >= len(p.Inventory) {
				break
			}
			item := p.Inventory[ii]
			cur := " "
			rowSt := bg.WithFg(item.Color)
			if inv.Cursor == nSlots+ii {
				cur = ">"
				rowSt = hl
			}
			text := fmt.Sprintf("%s %-22s %s", cur, item.Name, item.Description())
			writeRow(bagItemStartRow+vi, text, rowSt)
		}
		if inv.Scroll+constants.MaxVisibleBagItems < len(p.Inventory) {
			writeRow(bagItemStartRow+visibleBag-1, "  ... (v more)", bg)
		}
	}

	writeRow(boxH-2, "[j/k/\u2191\u2193] nav   [Enter] use/equip   [d] drop   [x] destroy   [i/Esc] close", bg)
}

func drawCharScreen(gd gruid.Grid, p *Player) {
	sz := gd.Size()

	boxW := 44
	boxH := 20
	x0 := (sz.X - boxW) / 2
	viewH := sz.Y - 2
	y0 := 1 + (viewH-boxH)/2

	bg := gruid.Style{}.WithBg(constants.ColorDark)
	hl := bg.WithFg(constants.ColorPlayer)
	mpStyle := bg.WithFg(constants.ColorRanged)

	for y := y0; y < y0+boxH; y++ {
		for x := x0; x < x0+boxW; x++ {
			gd.Set(gruid.Point{X: x, Y: y}, gruid.Cell{Rune: ' ', Style: bg})
		}
	}
	for x := x0 + 1; x < x0+boxW-1; x++ {
		gd.Set(gruid.Point{X: x, Y: y0}, gruid.Cell{Rune: '-', Style: bg})
		gd.Set(gruid.Point{X: x, Y: y0 + boxH - 1}, gruid.Cell{Rune: '-', Style: bg})
	}
	for y := y0 + 1; y < y0+boxH-1; y++ {
		gd.Set(gruid.Point{X: x0, Y: y}, gruid.Cell{Rune: '|', Style: bg})
		gd.Set(gruid.Point{X: x0 + boxW - 1, Y: y}, gruid.Cell{Rune: '|', Style: bg})
	}
	for _, corner := range []gruid.Point{
		{X: x0, Y: y0}, {X: x0 + boxW - 1, Y: y0},
		{X: x0, Y: y0 + boxH - 1}, {X: x0 + boxW - 1, Y: y0 + boxH - 1},
	} {
		gd.Set(corner, gruid.Cell{Rune: '+', Style: bg})
	}

	writeRow := func(row int, text string, st gruid.Style) {
		x := x0 + 2
		for _, r := range text {
			if x >= x0+boxW-2 {
				break
			}
			gd.Set(gruid.Point{X: x, Y: y0 + row}, gruid.Cell{Rune: r, Style: st})
			x++
		}
	}

	classStr := string(p.Class)
	if classStr == "" {
		classStr = "Adventurer"
	}
	title := fmt.Sprintf("[ %s ]", classStr)
	tx := x0 + (boxW-len(title))/2
	for _, r := range title {
		gd.Set(gruid.Point{X: tx, Y: y0 + 1}, gruid.Cell{Rune: r, Style: hl})
		tx++
	}

	writeRow(3, fmt.Sprintf("Level : %d", p.Level), bg)
	writeRow(4, fmt.Sprintf("XP    : %d / %d", p.XP, p.NextXP), bg)

	for x := x0 + 1; x < x0+boxW-1; x++ {
		gd.Set(gruid.Point{X: x, Y: y0 + 5}, gruid.Cell{Rune: '-', Style: bg})
	}

	writeRow(6, "-- Core Stats --", bg)
	writeRow(7, fmt.Sprintf("STR : %d", p.STR), bg)
	writeRow(8, fmt.Sprintf("INT : %d", p.INT), bg)
	writeRow(9, fmt.Sprintf("VIT : %d", p.VIT), bg)
	writeRow(10, fmt.Sprintf("DEX : %d", p.DEX), bg)

	for x := x0 + 1; x < x0+boxW-1; x++ {
		gd.Set(gruid.Point{X: x, Y: y0 + 11}, gruid.Cell{Rune: '-', Style: bg})
	}

	writeRow(12, "-- Derived --", bg)
	writeRow(13, fmt.Sprintf("Phys Atk  : %d", p.PhysAtk()), bg)
	writeRow(14, fmt.Sprintf("Phys Armor: %d", p.PhysArmor()), bg)
	writeRow(15, fmt.Sprintf("Magic Atk : %d", p.MagicAtk()), bg)
	writeRow(16, fmt.Sprintf("Magic Res : %d", p.MagicRes()), bg)
	if p.MaxMana > 0 {
		writeRow(17, fmt.Sprintf("Mana      : %d / %d", p.Mana, p.MaxMana), mpStyle)
	}

	writeRow(boxH-2, "[ c / Esc ] close", bg)
}

func drawSpellMenu(gd gruid.Grid, p *Player, target TargetUI) {
	sz := gd.Size()
	spells := p.KnownSpells
	if len(spells) == 0 {
		return
	}

	innerW := 36
	boxW := innerW + 2
	boxH := len(spells) + 4
	x0 := (sz.X - boxW) / 2
	y0 := (sz.Y - boxH) / 2

	bg := gruid.Style{}.WithBg(constants.ColorDark)
	hl := bg.WithFg(constants.ColorPlayer)
	mpStyle := bg.WithFg(constants.ColorRanged)

	writeRow := func(row int, text string, st gruid.Style) {
		x := x0 + 1
		for _, r := range text {
			if x >= x0+boxW-1 || x >= sz.X {
				break
			}
			gd.Set(gruid.Point{X: x, Y: y0 + row}, gruid.Cell{Rune: r, Style: st})
			x++
		}
		for x < x0+boxW-1 && x < sz.X {
			gd.Set(gruid.Point{X: x, Y: y0 + row}, gruid.Cell{Rune: ' ', Style: st})
			x++
		}
	}

	for y := y0; y < y0+boxH; y++ {
		for x := x0; x < x0+boxW; x++ {
			r := ' '
			if y == y0 || y == y0+boxH-1 {
				r = '-'
			} else if x == x0 || x == x0+boxW-1 {
				r = '|'
			}
			gd.Set(gruid.Point{X: x, Y: y}, gruid.Cell{Rune: rune(r), Style: bg})
		}
	}

	writeRow(0, " Spells", bg)
	writeRow(1, "", bg)

	for i, id := range spells {
		def, ok := SpellRegistry[id]
		if !ok {
			continue
		}
		cursor := "  "
		st := bg
		if i == target.SpellCursor {
			cursor = "> "
			st = hl
		}
		line := fmt.Sprintf("%s%-18s  %dMP  rng:%d", cursor, def.Name, def.ManaCost, def.MaxRange)
		writeRow(2+i, line, st)
	}

	footerText := fmt.Sprintf(" [j/k] nav  [Enter] cast  [z/Esc] cancel  MP:%d/%d",
		p.Mana, p.MaxMana)
	writeRow(boxH-2, footerText, mpStyle)
}

func drawNPCLayer(gd gruid.Grid, npcs []*NPC, fov *rl.FOV, playerPos gruid.Point, cam gruid.Point) {
	for _, npc := range npcs {
		if !fov.Visible(npc.Pos) || utils.Distance(npc.Pos, playerPos) > constants.MaxLOS {
			continue
		}
		screenP := mapToScreen(npc.Pos, cam)
		if !gd.Contains(screenP) {
			continue
		}
		gd.Set(screenP, gruid.Cell{Rune: npc.Glyph, Style: gruid.Style{}.WithFg(constants.ColorNPC)})
	}
}

func drawLegacyMenu(gd gruid.Grid, meta *MetaProgress, ui *LegacyUI) {
	sz := gd.Size()
	const boxW = 72
	boxH := len(UpgradeCatalog) + 7
	x0 := (sz.X - boxW) / 2
	y0 := (sz.Y - boxH) / 2

	bg := gruid.Style{}.WithBg(constants.ColorDark)
	hl := bg.WithFg(constants.ColorPlayer)
	dim := gruid.Style{}.WithBg(constants.ColorDark) // same as bg; visual dim via no highlight

	writeAt := func(x, y int, text string, st gruid.Style, maxW int) {
		for _, r := range text {
			if x >= x0+maxW-1 {
				break
			}
			gd.Set(gruid.Point{X: x, Y: y}, gruid.Cell{Rune: r, Style: st})
			x++
		}
	}

	// Clear box
	for y := y0; y < y0+boxH; y++ {
		for x := x0; x < x0+boxW; x++ {
			gd.Set(gruid.Point{X: x, Y: y}, gruid.Cell{Rune: ' ', Style: bg})
		}
	}
	// Border
	for x := x0 + 1; x < x0+boxW-1; x++ {
		gd.Set(gruid.Point{X: x, Y: y0}, gruid.Cell{Rune: '-', Style: bg})
		gd.Set(gruid.Point{X: x, Y: y0 + boxH - 1}, gruid.Cell{Rune: '-', Style: bg})
	}
	for y := y0 + 1; y < y0+boxH-1; y++ {
		gd.Set(gruid.Point{X: x0, Y: y}, gruid.Cell{Rune: '|', Style: bg})
		gd.Set(gruid.Point{X: x0 + boxW - 1, Y: y}, gruid.Cell{Rune: '|', Style: bg})
	}
	for _, c := range []gruid.Point{
		{X: x0, Y: y0}, {X: x0 + boxW - 1, Y: y0},
		{X: x0, Y: y0 + boxH - 1}, {X: x0 + boxW - 1, Y: y0 + boxH - 1},
	} {
		gd.Set(c, gruid.Cell{Rune: '+', Style: bg})
	}

	// Header
	title := "Legacy Upgrades"
	writeAt(x0+2, y0+1, title, hl, x0+boxW)
	shards := fmt.Sprintf("Echo Shards: %d", meta.EchoShards)
	writeAt(x0+boxW-2-len(shards), y0+1, shards, hl, x0+boxW)

	// Divider
	for x := x0 + 1; x < x0+boxW-1; x++ {
		gd.Set(gruid.Point{X: x, Y: y0 + 2}, gruid.Cell{Rune: '-', Style: bg})
	}

	// Upgrade rows
	for i, def := range UpgradeCatalog {
		y := y0 + 3 + i
		level := meta.Upgrades[def.ID]
		cursor := "  "
		rowSt := dim
		if i == ui.Cursor {
			cursor = "> "
			rowSt = hl
		}
		levelStr := fmt.Sprintf("[%d/%d]", level, def.MaxLevel)
		costStr := fmt.Sprintf("%d shards", def.CostPerLevel)
		if level >= def.MaxLevel {
			costStr = "[MAX]"
		}
		line := fmt.Sprintf("%s%-28s %-8s  %s", cursor, def.Name, levelStr, costStr)
		writeAt(x0+1, y, line, rowSt, x0+boxW)
	}

	// Divider
	divY := y0 + 3 + len(UpgradeCatalog)
	for x := x0 + 1; x < x0+boxW-1; x++ {
		gd.Set(gruid.Point{X: x, Y: divY}, gruid.Cell{Rune: '-', Style: bg})
	}

	// Selected description
	if ui.Cursor >= 0 && ui.Cursor < len(UpgradeCatalog) {
		writeAt(x0+2, divY+1, UpgradeCatalog[ui.Cursor].Description, bg, x0+boxW)
	}

	// Feedback or footer
	footer := ui.Feedback
	if footer == "" {
		footer = "[j/k] navigate   [Enter] buy   [Esc] close"
	}
	writeAt(x0+2, y0+boxH-2, footer, bg, x0+boxW)
}

func drawOverworld(gd gruid.Grid, mapgd rl.Grid, npcs []*NPC, playerPos gruid.Point, cam gruid.Point) {
	gridSz := gd.Size()
	viewW := gridSz.X
	viewH := gridSz.Y - 2
	if viewW < 1 || viewH < 1 {
		return
	}

	mapSz := mapgd.Size()
	startX := max(0, cam.X)
	startY := max(0, cam.Y)
	endX := min(mapSz.X, startX+viewW)
	endY := min(mapSz.Y, startY+viewH)

	bg := gruid.Style{}

	for y := startY; y < endY; y++ {
		for x := startX; x < endX; x++ {
			p := gruid.Point{X: x, Y: y}
			screenP := mapToScreen(p, cam)
			cell := utils.Cell(mapgd.At(p))

			switch {
			case p == playerPos:
				gd.Set(screenP, gruid.Cell{Rune: '@', Style: bg.WithFg(constants.ColorPlayer)})
			case cell == constants.Wall:
				if isStoneZone(p) {
					gd.Set(screenP, gruid.Cell{Rune: '#', Style: bg.WithFg(constants.ColorStone)})
				} else {
					gd.Set(screenP, gruid.Cell{Rune: 'T', Style: bg.WithFg(constants.ColorTree)})
				}
			case cell == constants.DungeonEntrance:
				gd.Set(screenP, gruid.Cell{Rune: '>', Style: bg.WithFg(constants.ColorDungeonEnt)})
			default:
				gd.Set(screenP, gruid.Cell{Rune: '.', Style: bg.WithFg(constants.ColorGrass)})
			}
		}
	}

	// Draw overworld NPCs (no FOV check — everything visible).
	for _, npc := range npcs {
		screenP := mapToScreen(npc.Pos, cam)
		if !gd.Contains(screenP) {
			continue
		}
		gd.Set(screenP, gruid.Cell{Rune: npc.Glyph, Style: bg.WithFg(constants.ColorNPC)})
	}
}

func drawStashUI(gd gruid.Grid, stashItems []*Item, p *Player, ui *StashUI) {
	sz := gd.Size()

	const boxW = 80
	const boxH = 20
	x0 := (sz.X - boxW) / 2
	y0 := (sz.Y - boxH) / 2

	bg := gruid.Style{}.WithBg(constants.ColorDark)
	hl := bg.WithFg(constants.ColorPlayer)
	dim := bg

	for y := y0; y < y0+boxH; y++ {
		for x := x0; x < x0+boxW; x++ {
			gd.Set(gruid.Point{X: x, Y: y}, gruid.Cell{Rune: ' ', Style: bg})
		}
	}
	for x := x0 + 1; x < x0+boxW-1; x++ {
		gd.Set(gruid.Point{X: x, Y: y0}, gruid.Cell{Rune: '-', Style: bg})
		gd.Set(gruid.Point{X: x, Y: y0 + boxH - 1}, gruid.Cell{Rune: '-', Style: bg})
	}
	for y := y0 + 1; y < y0+boxH-1; y++ {
		gd.Set(gruid.Point{X: x0, Y: y}, gruid.Cell{Rune: '|', Style: bg})
		gd.Set(gruid.Point{X: x0 + boxW - 1, Y: y}, gruid.Cell{Rune: '|', Style: bg})
	}
	for _, c := range []gruid.Point{
		{X: x0, Y: y0}, {X: x0 + boxW - 1, Y: y0},
		{X: x0, Y: y0 + boxH - 1}, {X: x0 + boxW - 1, Y: y0 + boxH - 1},
	} {
		gd.Set(c, gruid.Cell{Rune: '+', Style: bg})
	}

	// Vertical divider in the middle.
	midX := x0 + boxW/2
	for y := y0 + 1; y < y0+boxH-1; y++ {
		gd.Set(gruid.Point{X: midX, Y: y}, gruid.Cell{Rune: '|', Style: bg})
	}
	gd.Set(gruid.Point{X: midX, Y: y0}, gruid.Cell{Rune: '+', Style: bg})
	gd.Set(gruid.Point{X: midX, Y: y0 + boxH - 1}, gruid.Cell{Rune: '+', Style: bg})

	writeAt := func(x, y int, text string, st gruid.Style, maxX int) {
		for _, r := range text {
			if x >= maxX {
				break
			}
			gd.Set(gruid.Point{X: x, Y: y}, gruid.Cell{Rune: r, Style: st})
			x++
		}
	}

	// --- LEFT PANEL: Stash ---
	leftMaxX := midX - 1
	stashHeaderSt := dim
	if ui.FocusStash {
		stashHeaderSt = hl
	}
	writeAt(x0+2, y0+1, fmt.Sprintf("[ Stash %d/%d ]", len(stashItems), constants.MaxStashSize), stashHeaderSt, leftMaxX)

	itemStartY := y0 + 3
	visibleStash := min(len(stashItems), constants.MaxVisibleStashItems)
	if len(stashItems) == 0 {
		writeAt(x0+2, itemStartY, "(empty)", dim, leftMaxX)
	}
	for vi := 0; vi < visibleStash; vi++ {
		ii := ui.StashScroll + vi
		if ii >= len(stashItems) {
			break
		}
		item := stashItems[ii]
		cur := " "
		rowSt := bg.WithFg(item.Color)
		if ui.FocusStash && ui.StashCursor == ii {
			cur = ">"
			rowSt = hl
		}
		writeAt(x0+1, itemStartY+vi, fmt.Sprintf("%s %-30s", cur, item.Name), rowSt, leftMaxX)
	}

	// --- RIGHT PANEL: Bag ---
	rightX0 := midX + 2
	rightMaxX := x0 + boxW - 1
	bagHeaderSt := dim
	if !ui.FocusStash {
		bagHeaderSt = hl
	}
	writeAt(rightX0, y0+1, fmt.Sprintf("[ Bag %d/%d ]", len(p.Inventory), constants.MaxInventorySize), bagHeaderSt, rightMaxX)

	visibleBag := min(len(p.Inventory), constants.MaxVisibleStashItems)
	if len(p.Inventory) == 0 {
		writeAt(rightX0, itemStartY, "(empty)", dim, rightMaxX)
	}
	for vi := 0; vi < visibleBag; vi++ {
		ii := ui.BagScroll + vi
		if ii >= len(p.Inventory) {
			break
		}
		item := p.Inventory[ii]
		cur := " "
		rowSt := bg.WithFg(item.Color)
		if !ui.FocusStash && ui.BagCursor == ii {
			cur = ">"
			rowSt = hl
		}
		writeAt(rightX0-1, itemStartY+vi, fmt.Sprintf("%s %-30s", cur, item.Name), rowSt, rightMaxX)
	}

	writeAt(x0+2, y0+boxH-2, "[j/k] nav  [Enter] transfer  [Tab] switch panel  [Esc] close", dim, x0+boxW-1)
}

func drawClassSwitchPrompt(gd gruid.Grid, target CharacterClass) {
	sz := gd.Size()
	const boxW = 54
	const boxH = 7
	x0 := (sz.X - boxW) / 2
	y0 := (sz.Y - boxH) / 2

	bg := gruid.Style{}.WithBg(constants.ColorDark)
	hl := bg.WithFg(constants.ColorPlayer)

	for y := y0; y < y0+boxH; y++ {
		for x := x0; x < x0+boxW; x++ {
			gd.Set(gruid.Point{X: x, Y: y}, gruid.Cell{Rune: ' ', Style: bg})
		}
	}
	for x := x0 + 1; x < x0+boxW-1; x++ {
		gd.Set(gruid.Point{X: x, Y: y0}, gruid.Cell{Rune: '-', Style: bg})
		gd.Set(gruid.Point{X: x, Y: y0 + boxH - 1}, gruid.Cell{Rune: '-', Style: bg})
	}
	for y := y0 + 1; y < y0+boxH-1; y++ {
		gd.Set(gruid.Point{X: x0, Y: y}, gruid.Cell{Rune: '|', Style: bg})
		gd.Set(gruid.Point{X: x0 + boxW - 1, Y: y}, gruid.Cell{Rune: '|', Style: bg})
	}
	for _, c := range []gruid.Point{
		{X: x0, Y: y0}, {X: x0 + boxW - 1, Y: y0},
		{X: x0, Y: y0 + boxH - 1}, {X: x0 + boxW - 1, Y: y0 + boxH - 1},
	} {
		gd.Set(c, gruid.Cell{Rune: '+', Style: bg})
	}

	writeRow := func(row int, text string, st gruid.Style) {
		cx := x0 + (boxW-len(text))/2
		for _, r := range text {
			if cx >= x0+boxW-1 {
				break
			}
			gd.Set(gruid.Point{X: cx, Y: y0 + row}, gruid.Cell{Rune: r, Style: st})
			cx++
		}
	}
	writeRow(1, fmt.Sprintf("%s: \"Lead the party?\"", target), hl)
	writeRow(3, "Your progress will be saved.", bg)
	writeRow(5, "[ Y ] Switch      [ N ] Stay", bg)
}

func drawDungeonEntrancePrompt(gd gruid.Grid) {
	sz := gd.Size()
	const boxW = 54
	const boxH = 7
	x0 := (sz.X - boxW) / 2
	y0 := (sz.Y - boxH) / 2

	bg := gruid.Style{}.WithBg(constants.ColorDark)
	hl := bg.WithFg(constants.ColorPlayer)

	for y := y0; y < y0+boxH; y++ {
		for x := x0; x < x0+boxW; x++ {
			gd.Set(gruid.Point{X: x, Y: y}, gruid.Cell{Rune: ' ', Style: bg})
		}
	}
	for x := x0 + 1; x < x0+boxW-1; x++ {
		gd.Set(gruid.Point{X: x, Y: y0}, gruid.Cell{Rune: '-', Style: bg})
		gd.Set(gruid.Point{X: x, Y: y0 + boxH - 1}, gruid.Cell{Rune: '-', Style: bg})
	}
	for y := y0 + 1; y < y0+boxH-1; y++ {
		gd.Set(gruid.Point{X: x0, Y: y}, gruid.Cell{Rune: '|', Style: bg})
		gd.Set(gruid.Point{X: x0 + boxW - 1, Y: y}, gruid.Cell{Rune: '|', Style: bg})
	}
	for _, c := range []gruid.Point{
		{X: x0, Y: y0}, {X: x0 + boxW - 1, Y: y0},
		{X: x0, Y: y0 + boxH - 1}, {X: x0 + boxW - 1, Y: y0 + boxH - 1},
	} {
		gd.Set(c, gruid.Cell{Rune: '+', Style: bg})
	}

	writeRow := func(row int, text string, st gruid.Style) {
		cx := x0 + (boxW-len(text))/2
		for _, r := range text {
			if cx >= x0+boxW-1 {
				break
			}
			gd.Set(gruid.Point{X: cx, Y: y0 + row}, gruid.Cell{Rune: r, Style: st})
			cx++
		}
	}
	writeRow(1, "Enter the Dungeon?", hl)
	writeRow(3, "The depths await...", bg)
	writeRow(5, "[ Y ] Descend      [ N ] Stay", bg)
}

func drawShopMenu(gd gruid.Grid, p *Player, shop ShopUI) {
	if shop.Merchant == nil {
		return
	}
	sz := gd.Size()
	stock := shop.Merchant.Stock

	const boxW = 60
	boxH := len(stock) + 6
	if boxH < 8 {
		boxH = 8
	}
	x0 := (sz.X - boxW) / 2
	y0 := (sz.Y - boxH) / 2

	bg := gruid.Style{}.WithBg(constants.ColorDark)
	hl := bg.WithFg(constants.ColorPlayer)
	sold := bg.WithFg(constants.ColorLOS)

	writeAt := func(x, y int, text string, st gruid.Style) {
		for _, r := range text {
			if x >= x0+boxW-1 {
				break
			}
			gd.Set(gruid.Point{X: x, Y: y}, gruid.Cell{Rune: r, Style: st})
			x++
		}
	}

	for y := y0; y < y0+boxH; y++ {
		for x := x0; x < x0+boxW; x++ {
			gd.Set(gruid.Point{X: x, Y: y}, gruid.Cell{Rune: ' ', Style: bg})
		}
	}
	for x := x0 + 1; x < x0+boxW-1; x++ {
		gd.Set(gruid.Point{X: x, Y: y0}, gruid.Cell{Rune: '-', Style: bg})
		gd.Set(gruid.Point{X: x, Y: y0+boxH-1}, gruid.Cell{Rune: '-', Style: bg})
	}
	for y := y0 + 1; y < y0+boxH-1; y++ {
		gd.Set(gruid.Point{X: x0, Y: y}, gruid.Cell{Rune: '|', Style: bg})
		gd.Set(gruid.Point{X: x0 + boxW - 1, Y: y}, gruid.Cell{Rune: '|', Style: bg})
	}
	for _, c := range []gruid.Point{
		{X: x0, Y: y0}, {X: x0 + boxW - 1, Y: y0},
		{X: x0, Y: y0 + boxH - 1}, {X: x0 + boxW - 1, Y: y0 + boxH - 1},
	} {
		gd.Set(c, gruid.Cell{Rune: '+', Style: bg})
	}

	writeAt(x0+2, y0+1, "Merchant's Wares", hl)
	goldStr := fmt.Sprintf("Gold: %d g", p.Gold)
	writeAt(x0+boxW-2-len(goldStr), y0+1, goldStr, hl)

	for x := x0 + 1; x < x0+boxW-1; x++ {
		gd.Set(gruid.Point{X: x, Y: y0 + 2}, gruid.Cell{Rune: '-', Style: bg})
	}

	for i, entry := range stock {
		y := y0 + 3 + i
		cur := "  "
		rowSt := bg
		if i == shop.Cursor {
			cur = "> "
			rowSt = hl
		}
		if entry.Sold {
			rowSt = sold
			cur = "  "
		}
		priceStr := fmt.Sprintf("%d g", entry.Price)
		if entry.Sold {
			priceStr = "[sold]"
		}
		line := fmt.Sprintf("%s%-34s %s", cur, entry.Name, priceStr)
		writeAt(x0+1, y, line, rowSt)
	}

	writeAt(x0+2, y0+boxH-2, "[j/k] navigate   [Enter] buy   [Esc] close", bg)
}

func (m *Game) updateCamera() {
	sz := m.Grid.Size()
	viewW := sz.X
	viewH := sz.Y - 2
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

func (m *Game) screenToMapPoint(p gruid.Point) (gruid.Point, bool) {
	sz := m.Grid.Size()
	if p.Y == 0 || p.Y == sz.Y-1 {
		return gruid.Point{}, false
	}
	mp := gruid.Point{X: p.X + m.Cam.X, Y: p.Y - 1 + m.Cam.Y}
	return mp, m.Mapgd.Contains(mp)
}
