package models

import (
	"strings"

	"codeberg.org/anaseto/gruid"
	"github.com/Momopeach1/cornball-go/game/constants"
)

func (m *Game) updateMsgKeyDown(msg gruid.MsgKeyDown) gruid.Effect {
	if m.PromptTransition {
		switch msg.Key {
		case "y", "Y", gruid.KeyEnter:
			if m.PromptDelta > 0 {
				m.descendFloor(m.PromptStairPos)
			} else if m.PromptDelta < 0 {
				m.ascendFloor(m.PromptStairPos)
			}
		case "n", "N", gruid.KeyEscape:
			m.PromptTransition = false
			m.PromptDelta = 0
			m.PromptStairPos = gruid.Point{}
			m.AddMessage("You stay on floor %d.", m.Floor)
		}
		return nil
	}

	// When dead only allow restart or quit.
	if m.Player.Dead {
		switch msg.Key {
		case "r", "R":
			m.restart()
		case "Q", "q", gruid.KeyEscape:
			return gruid.End()
		}
		return nil
	}

	// When inventory is open, handle inventory navigation only.
	if m.ShowInventory {
		totalCursor := len(equipSlotOrder) + len(m.Player.Inventory)
		switch msg.Key {
		case gruid.KeyEscape, "i", "I":
			m.ShowInventory = false
		case gruid.KeyArrowUp, "k":
			if m.InvCursor > 0 {
				m.InvCursor--
				bagIdx := m.InvCursor - len(equipSlotOrder)
				if bagIdx >= 0 && bagIdx < m.InvScroll {
					m.InvScroll = bagIdx
				}
			}
		case gruid.KeyArrowDown, "j":
			if m.InvCursor < totalCursor-1 {
				m.InvCursor++
				bagIdx := m.InvCursor - len(equipSlotOrder)
				if bagIdx >= 0 && bagIdx >= m.InvScroll+constants.MaxVisibleBagItems {
					m.InvScroll = bagIdx - constants.MaxVisibleBagItems + 1
				}
			}
		case gruid.KeyEnter:
			m.Player.UseItemCursor(m.InvCursor, m)
		case "d", "D":
			m.Player.DropItem(m.InvCursor, m)
		case "x", "X":
			m.Player.DestroyItem(m.InvCursor, m)
		}
		return nil
	}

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
	case "r", "R":
		m.Player.Rest(m)
		return nil
	case "g", "G":
		m.Player.PickUp(m)
		return nil
	case "i", "I":
		m.stopAuto()
		m.InvCursor = 0
		m.InvScroll = 0
		m.ShowInventory = true
		return nil
	case "Q", "q", gruid.KeyEscape:
		return gruid.End()
	}
	if pdelta.X != 0 || pdelta.Y != 0 {
		np := m.Player.Pos.Add(pdelta)
		if m.playerCanActAt(np) {
			m.Player.MovePlayer(np, m)
			m.updateCamera()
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

	// Handle wheel scroll on the log bar before any map coordinate conversion.
	if msg.P.Y == 0 {
		switch msg.Action {
		case gruid.MouseWheelUp:
			m.LogPanel.scrollLogUp(m, 1)
		case gruid.MouseWheelDown:
			m.LogPanel.scrollLogDown(m, 1)
		}
		return nil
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
			m.updateCamera()
			// continue automatic movement in the same direction
			return AutomoveCmd(msg.Delta)
		}
	}
	m.stopAuto()
	return nil
}
