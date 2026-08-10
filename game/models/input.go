package models

import (
	"fmt"
	"strings"

	"codeberg.org/anaseto/gruid"
	"github.com/Momopeach1/cornball-go/game/constants"
)

func (m *Game) updateMsgKeyDown(msg gruid.MsgKeyDown) gruid.Effect {
	if m.Pause.QuitConfirm {
		switch msg.Key {
		case "y", "Y", gruid.KeyEnter:
			m.Pause.QuitConfirm = false
			m.Pause.FromPause = false
			return m.performQuitAction()
		case "n", "N", gruid.KeyEscape:
			m.Pause.QuitConfirm = false
			if m.Pause.FromPause {
				m.Pause.Open = true
			}
			m.Pause.FromPause = false
		}
		return nil
	}

	if m.Mode == GameModeOverworld {
		if m.ClassSwitchPrompt {
			switch msg.Key {
			case "y", "Y", gruid.KeyEnter:
				m.switchToClass(m.ClassSwitchTarget)
			case "n", "N", gruid.KeyEscape:
				m.ClassSwitchPrompt = false
				m.AddMessage("You stay as %s.", m.Player.Class)
			}
			return nil
		}
		if m.PromptEnterDungeon {
			switch msg.Key {
			case "y", "Y", gruid.KeyEnter:
				m.PromptEnterDungeon = false
				m.startDungeonRun()
			case "n", "N", gruid.KeyEscape:
				m.PromptEnterDungeon = false
				m.AddMessage("You step back from the entrance.")
			}
			return nil
		}
		if m.Pause.QuitConfirm {
			switch msg.Key {
			case "y", "Y", gruid.KeyEnter:
				m.Pause.QuitConfirm = false
				return m.performQuitAction()
			case "n", "N", gruid.KeyEscape:
				m.Pause.QuitConfirm = false
				if m.Pause.FromPause {
					m.Pause.Open = true
				}
			}
			return nil
		}
		if m.Legacy.Open {
			switch msg.Key {
			case gruid.KeyEscape:
				m.Legacy.Open = false
				m.Legacy.Feedback = ""
			case gruid.KeyArrowUp, "k":
				if m.Legacy.Cursor > 0 {
					m.Legacy.Cursor--
					m.Legacy.Feedback = ""
				}
			case gruid.KeyArrowDown, "j":
				if m.Legacy.Cursor < len(UpgradeCatalog)-1 {
					m.Legacy.Cursor++
					m.Legacy.Feedback = ""
				}
			case gruid.KeyEnter:
				m.purchaseUpgrade()
			}
			return nil
		}
		if m.Stash.Open {
			stash := &m.Stash
			stashItems := m.Meta.Stash
			switch msg.Key {
			case gruid.KeyEscape:
				stash.Open = false
				SaveMeta(m.Meta)
			case gruid.KeyTab:
				stash.FocusStash = !stash.FocusStash
			case gruid.KeyArrowUp, "k":
				if stash.FocusStash {
					if stash.StashCursor > 0 {
						stash.StashCursor--
						if stash.StashCursor < stash.StashScroll {
							stash.StashScroll = stash.StashCursor
						}
					}
				} else {
					if stash.BagCursor > 0 {
						stash.BagCursor--
						if stash.BagCursor < stash.BagScroll {
							stash.BagScroll = stash.BagCursor
						}
					}
				}
			case gruid.KeyArrowDown, "j":
				if stash.FocusStash {
					if stash.StashCursor < len(stashItems)-1 {
						stash.StashCursor++
						if stash.StashCursor >= stash.StashScroll+constants.MaxVisibleStashItems {
							stash.StashScroll = stash.StashCursor - constants.MaxVisibleStashItems + 1
						}
					}
				} else {
					if stash.BagCursor < len(m.Player.Inventory)-1 {
						stash.BagCursor++
						if stash.BagCursor >= stash.BagScroll+constants.MaxVisibleStashItems {
							stash.BagScroll = stash.BagCursor - constants.MaxVisibleStashItems + 1
						}
					}
				}
			case gruid.KeyEnter:
				if stash.FocusStash {
					// Withdraw from stash into bag.
					if len(stashItems) == 0 {
						break
					}
					if stash.StashCursor >= len(stashItems) {
						break
					}
					if len(m.Player.Inventory) >= constants.MaxInventorySize {
						m.AddMessage("Your bag is full.")
						break
					}
					item := stashItems[stash.StashCursor]
					m.Meta.Stash = append(stashItems[:stash.StashCursor], stashItems[stash.StashCursor+1:]...)
					m.Player.Inventory = append(m.Player.Inventory, item)
					if stash.StashCursor >= len(m.Meta.Stash) && stash.StashCursor > 0 {
						stash.StashCursor--
					}
					m.AddMessage("Withdrew %s from stash.", item.Name)
				} else {
					// Deposit from bag into stash.
					if len(m.Player.Inventory) == 0 {
						break
					}
					if stash.BagCursor >= len(m.Player.Inventory) {
						break
					}
					if len(m.Meta.Stash) >= constants.MaxStashSize {
						m.AddMessage("The stash is full.")
						break
					}
					item := m.Player.Inventory[stash.BagCursor]
					m.Player.Inventory = append(m.Player.Inventory[:stash.BagCursor], m.Player.Inventory[stash.BagCursor+1:]...)
					m.Meta.Stash = append(m.Meta.Stash, item)
					if stash.BagCursor >= len(m.Player.Inventory) && stash.BagCursor > 0 {
						stash.BagCursor--
					}
					m.AddMessage("Deposited %s in stash.", item.Name)
				}
			}
			return nil
		}
		if m.Pause.Open {
			switch msg.Key {
			case gruid.KeyEscape:
				m.Pause.Open = false
			case gruid.KeyArrowUp, "k":
				if m.Pause.Cursor > 0 {
					m.Pause.Cursor--
				}
			case gruid.KeyArrowDown, "j":
				if m.Pause.Cursor < len(pauseMenuEntries)-1 {
					m.Pause.Cursor++
				}
			case gruid.KeyEnter:
				switch m.Pause.Cursor {
				case 0: // Resume
					m.Pause.Open = false
				case 1: // Save
					if m.Meta != nil {
						m.Meta.InOverworld = true
						m.Meta.OverworldPlayerPos = m.Player.Pos
						if err := SaveMeta(m.Meta); err != nil {
							m.AddMessage("Save failed: %v", err)
						} else {
							m.AddMessage("Progress saved.")
						}
					}
				case 2: // Save and Quit
					m.requestQuitConfirm(QuitActionSaveAndQuit, true)
				case 3: // Quit to Title
					m.requestQuitConfirm(QuitActionQuitToTitle, true)
				}
			}
			return nil
		}
		// Inventory open.
		if m.Inv.Open {
			totalCursor := len(equipSlotOrder) + len(m.Player.Inventory)
			switch msg.Key {
			case gruid.KeyEscape, "i", "I":
				m.Inv.Open = false
			case gruid.KeyArrowUp, "k":
				if m.Inv.Cursor > 0 {
					m.Inv.Cursor--
					bagIdx := m.Inv.Cursor - len(equipSlotOrder)
					if bagIdx >= 0 && bagIdx < m.Inv.Scroll {
						m.Inv.Scroll = bagIdx
					}
				}
			case gruid.KeyArrowDown, "j":
				if m.Inv.Cursor < totalCursor-1 {
					m.Inv.Cursor++
					bagIdx := m.Inv.Cursor - len(equipSlotOrder)
					if bagIdx >= 0 && bagIdx >= m.Inv.Scroll+constants.MaxVisibleBagItems {
						m.Inv.Scroll = bagIdx - constants.MaxVisibleBagItems + 1
					}
				}
			case gruid.KeyEnter:
				m.Player.UseItemCursor(m.Inv.Cursor, m)
			case "d", "D":
				m.Player.DropItem(m.Inv.Cursor, m)
			case "x", "X":
				m.Player.DestroyItem(m.Inv.Cursor, m)
			}
			return nil
		}

		// Character screen open.
		if m.CharScreen {
			switch msg.Key {
			case gruid.KeyEscape, "c", "C":
				m.CharScreen = false
			}
			return nil
		}

		// Spell menu open.
		if m.Target.SpellMenuOpen {
			spells := m.Player.KnownSpells
			switch msg.Key {
			case gruid.KeyEscape, "z", "Z":
				m.Target.SpellMenuOpen = false
			case gruid.KeyArrowUp, "k":
				if m.Target.SpellCursor > 0 {
					m.Target.SpellCursor--
				}
			case gruid.KeyArrowDown, "j":
				if m.Target.SpellCursor < len(spells)-1 {
					m.Target.SpellCursor++
				}
			}
			return nil
		}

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
		case "i", "I":
			m.Inv.Cursor = 0
			m.Inv.Scroll = 0
			m.Inv.Open = true
		case "c", "C":
			m.CharScreen = true
		case "z", "Z":
			if len(m.Player.KnownSpells) > 0 {
				m.Target.SpellMenuOpen = true
				m.Target.SpellCursor = 0
			} else {
				m.AddMessage("You don't know any spells.")
			}
		case "r", "R":
			recover := 1 + m.Player.VIT/3
			m.Player.HP = min(m.Player.HP+recover, m.Player.MaxHP)
			msg := fmt.Sprintf("You rest and recover %d HP.", recover)
			if m.Player.MaxMana > 0 && m.Player.Mana < m.Player.MaxMana {
				manaRecover := 1 + m.Player.INT/3
				m.Player.Mana = min(m.Player.Mana+manaRecover, m.Player.MaxMana)
				msg += fmt.Sprintf(" (%d/%d HP, %d/%d MP)", m.Player.HP, m.Player.MaxHP, m.Player.Mana, m.Player.MaxMana)
			} else {
				msg += fmt.Sprintf(" (HP: %d/%d)", m.Player.HP, m.Player.MaxHP)
			}
			m.AddMessage("%s", msg)
		case "Q", "q", gruid.KeyEscape:
			m.openPauseMenu()
		}
		if pdelta.X != 0 || pdelta.Y != 0 {
			np := m.Player.Pos.Add(pdelta)
			if m.playerCanActAt(np) {
				m.Player.MovePlayer(np, m)
				m.updateCamera()
				if m.Meta != nil {
					m.Meta.OverworldPlayerPos = m.Player.Pos
				}
			}
		}
		return nil
	}

	if m.Shop.Open {
		stock := m.Shop.Merchant.Stock
		switch msg.Key {
		case gruid.KeyEscape:
			m.Shop.Open = false
			m.Shop.Merchant = nil
		case gruid.KeyArrowUp, "k":
			if m.Shop.Cursor > 0 {
				m.Shop.Cursor--
			}
		case gruid.KeyArrowDown, "j":
			if m.Shop.Cursor < len(stock)-1 {
				m.Shop.Cursor++
			}
		case gruid.KeyEnter:
			m.buyShopItem()
		}
		return nil
	}

	if m.Legacy.Open {
		switch msg.Key {
		case gruid.KeyEscape:
			m.Legacy.Open = false
			m.Legacy.Feedback = ""
		case gruid.KeyArrowUp, "k":
			if m.Legacy.Cursor > 0 {
				m.Legacy.Cursor--
				m.Legacy.Feedback = ""
			}
		case gruid.KeyArrowDown, "j":
			if m.Legacy.Cursor < len(UpgradeCatalog)-1 {
				m.Legacy.Cursor++
				m.Legacy.Feedback = ""
			}
		case gruid.KeyEnter:
			m.purchaseUpgrade()
		}
		return nil
	}

	if m.Mode == GameModeTitle {
		switch msg.Key {
		case gruid.KeyArrowUp, "k":
			if m.TitleCursor > 0 {
				m.TitleCursor--
			}
		case gruid.KeyArrowDown, "j":
			if m.TitleCursor < len(titleMenuEntries)-1 {
				m.TitleCursor++
			}
		case gruid.KeyEnter:
			switch m.TitleCursor {
			case 0: // New Game
				m.beginCharacterCreation()
			case 1: // Load Game
				if RunSaveExists() {
					if err := LoadRun(m); err != nil {
						m.AddMessage("Load failed: %v", err)
					}
				} else if m.Meta != nil && m.Meta.InOverworld {
					m.enterOverworld()
				} else {
					m.AddMessage("No saved game found.")
				}
			case 2: // Options
				m.AddMessage("Options are not implemented yet.")
			case 3: // Quit
				m.requestQuitConfirm(QuitActionExitGame, false)
			}
		case gruid.KeyEscape, "q", "Q":
			m.requestQuitConfirm(QuitActionExitGame, false)
		}
		return nil
	}

	if m.Mode == GameModeCharacterCreation {
		if m.Creation.StepIdx >= len(m.Creation.Steps) {
			return nil
		}
		step := m.Creation.Steps[m.Creation.StepIdx]
		switch msg.Key {
		case gruid.KeyArrowUp, "k":
			if m.Creation.Cursor > 0 {
				m.Creation.Cursor--
			}
		case gruid.KeyArrowDown, "j":
			if m.Creation.Cursor < len(step.Options)-1 {
				m.Creation.Cursor++
			}
		case gruid.KeyEnter:
			m.advanceCharacterCreation()
		case gruid.KeyEscape:
			if m.Creation.StepIdx == 0 {
				m.enterTitleScreen()
			} else {
				m.Creation.StepIdx--
				prev := m.Creation.Steps[m.Creation.StepIdx]
				m.Creation.Cursor = m.Creation.Choices[prev.ID]
			}
		}
		return nil
	}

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

	// When dead, any key returns to the overworld camp.
	if m.Player.Dead {
		switch msg.Key {
		case "Q", "q":
			m.requestQuitConfirm(QuitActionExitGame, false)
		default:
			m.returnToOverworldAfterDeath()
			m.AddMessage("You return to camp, bruised but alive.")
		}
		return nil
	}

	if m.Pause.Open {
		switch msg.Key {
		case gruid.KeyEscape:
			m.Pause.Open = false
		case gruid.KeyArrowUp, "k":
			if m.Pause.Cursor > 0 {
				m.Pause.Cursor--
			}
		case gruid.KeyArrowDown, "j":
			if m.Pause.Cursor < len(pauseMenuEntries)-1 {
				m.Pause.Cursor++
			}
		case gruid.KeyEnter:
			switch m.Pause.Cursor {
			case 0: // Resume
				m.Pause.Open = false
			case 1: // Save
				m.saveRun()
			case 2: // Save and Quit
				m.requestQuitConfirm(QuitActionSaveAndQuit, true)
			case 3: // Quit to Title
				m.requestQuitConfirm(QuitActionQuitToTitle, true)
			}
		}
		return nil
	}

	// When character screen is open, any key closes it.
	if m.CharScreen {
		switch msg.Key {
		case gruid.KeyEscape, "c", "C":
			m.CharScreen = false
		}
		return nil
	}

	// When inventory is open, handle inventory navigation only.
	if m.Inv.Open {
		totalCursor := len(equipSlotOrder) + len(m.Player.Inventory)
		switch msg.Key {
		case gruid.KeyEscape, "i", "I":
			m.Inv.Open = false
		case gruid.KeyArrowUp, "k":
			if m.Inv.Cursor > 0 {
				m.Inv.Cursor--
				bagIdx := m.Inv.Cursor - len(equipSlotOrder)
				if bagIdx >= 0 && bagIdx < m.Inv.Scroll {
					m.Inv.Scroll = bagIdx
				}
			}
		case gruid.KeyArrowDown, "j":
			if m.Inv.Cursor < totalCursor-1 {
				m.Inv.Cursor++
				bagIdx := m.Inv.Cursor - len(equipSlotOrder)
				if bagIdx >= 0 && bagIdx >= m.Inv.Scroll+constants.MaxVisibleBagItems {
					m.Inv.Scroll = bagIdx - constants.MaxVisibleBagItems + 1
				}
			}
		case gruid.KeyEnter:
			m.Player.UseItemCursor(m.Inv.Cursor, m)
		case "d", "D":
			m.Player.DropItem(m.Inv.Cursor, m)
		case "x", "X":
			m.Player.DestroyItem(m.Inv.Cursor, m)
		}
		return nil
	}

	// When in targeting mode, handle targeting navigation only.
	if m.Target.Active {
		switch msg.Key {
		case gruid.KeyEscape, "f", "F", "z", "Z":
			m.Target.Active = false
			m.Target.PendingSpell = ""
			m.AddMessage("Cancelled.")
		case gruid.KeyArrowUp, "k":
			next := m.Target.Cursor.Shift(0, -1)
			if m.Mapgd.Contains(next) {
				m.Target.Cursor = next
			}
		case gruid.KeyArrowDown, "j":
			next := m.Target.Cursor.Shift(0, 1)
			if m.Mapgd.Contains(next) {
				m.Target.Cursor = next
			}
		case gruid.KeyArrowLeft, "h":
			next := m.Target.Cursor.Shift(-1, 0)
			if m.Mapgd.Contains(next) {
				m.Target.Cursor = next
			}
		case gruid.KeyArrowRight, "l":
			next := m.Target.Cursor.Shift(1, 0)
			if m.Mapgd.Contains(next) {
				m.Target.Cursor = next
			}
		case gruid.KeyTab:
			m.CycleTarget()
		case gruid.KeyEnter:
			if m.Target.PendingSpell != "" {
				if m.Player.CastSpell(m.Target.PendingSpell, m) {
					m.Target.PendingSpell = ""
				}
			} else {
				m.Player.FireRanged(m)
			}
		}
		return nil
	}

	// When spell menu is open, handle spell selection only.
	if m.Target.SpellMenuOpen {
		spells := m.Player.KnownSpells
		switch msg.Key {
		case gruid.KeyEscape, "z", "Z":
			m.Target.SpellMenuOpen = false
			m.AddMessage("Spell menu closed.")
		case gruid.KeyArrowUp, "k":
			if m.Target.SpellCursor > 0 {
				m.Target.SpellCursor--
			}
		case gruid.KeyArrowDown, "j":
			if m.Target.SpellCursor < len(spells)-1 {
				m.Target.SpellCursor++
			}
		case gruid.KeyEnter:
			if len(spells) > 0 {
				m.Target.SpellMenuOpen = false
				m.Target.PendingSpell = spells[m.Target.SpellCursor]
				m.EnterTargetMode()
			}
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
		m.Inv.Cursor = 0
		m.Inv.Scroll = 0
		m.Inv.Open = true
		return nil
	case "c", "C":
		m.stopAuto()
		m.CharScreen = true
		return nil
	case "f", "F":
		if _, ok := m.Player.rangedWeapon(); !ok {
			m.AddMessage("You have no ranged weapon equipped.")
		} else {
			m.stopAuto()
			m.Path = nil
			m.EnterTargetMode()
		}
		return nil
	case "z", "Z":
		if len(m.Player.KnownSpells) == 0 {
			m.AddMessage("You don't know any spells.")
		} else {
			m.stopAuto()
			m.Path = nil
			m.Target.SpellMenuOpen = true
			m.Target.SpellCursor = 0
		}
		return nil
	case "Q", "q", gruid.KeyEscape:
		m.openPauseMenu()
		return nil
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
	if msg.Action == gruid.MouseMain && m.LogPanel.inTopLogBar(m.Grid.Size(), msg.P) {
		m.LogPanel.Expanded = !m.LogPanel.Expanded
		m.LogPanel.Scroll = 0
		m.stopAuto()
		m.Path = nil
		return nil
	}

	if m.LogPanel.Expanded {
		sz := m.Grid.Size()
		switch msg.Action {
		case gruid.MouseWheelUp:
			if m.LogPanel.inLogPanel(sz, msg.P) {
				m.LogPanel.scrollLogUp(sz, 1)
				return nil
			}
		case gruid.MouseWheelDown:
			if m.LogPanel.inLogPanel(sz, msg.P) {
				m.LogPanel.scrollLogDown(sz, 1)
				return nil
			}
		case gruid.MouseMain:
			if m.LogPanel.inLogPanel(sz, msg.P) {
				return nil
			}
		}
	}

	// Handle wheel scroll on the log bar before any map coordinate conversion.
	if msg.P.Y == 0 {
		sz := m.Grid.Size()
		switch msg.Action {
		case gruid.MouseWheelUp:
			m.LogPanel.scrollLogUp(sz, 1)
		case gruid.MouseWheelDown:
			m.LogPanel.scrollLogDown(sz, 1)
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
