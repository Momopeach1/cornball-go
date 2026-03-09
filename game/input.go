package game

import "codeberg.org/anaseto/gruid"

// InputHandler manages all input-related logic
type InputHandler struct {
	keyBindings map[gruid.Key]string
}

// NewInputHandler creates a new input handler
func NewInputHandler() *InputHandler {
	return &InputHandler{
		keyBindings: map[gruid.Key]string{
			gruid.KeyArrowUp:    "move_up",
			gruid.KeyArrowDown:  "move_down",
			gruid.KeyArrowLeft:  "move_left",
			gruid.KeyArrowRight: "move_right",
			gruid.KeyEscape:     "quit",
		},
	}
}

// GetAction returns the action for a given key
func (ih *InputHandler) GetAction(key gruid.Key) string {
	if action, ok := ih.keyBindings[key]; ok {
		return action
	}
	return ""
}
