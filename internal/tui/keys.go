package tui

import "github.com/charmbracelet/bubbles/key"

// KeyMap holds the custom keys of the picker. Navigation, help and quit keep
// the bubbles/list defaults.
type KeyMap struct {
	SelectItem   key.Binding
	NextItem     key.Binding
	PreviousItem key.Binding
}

// AppKeys returns the custom bindings shown in the help.
func (k KeyMap) AppKeys() []key.Binding {
	return []key.Binding{k.SelectItem, k.NextItem, k.PreviousItem}
}

// Keys is the default key map.
var Keys = KeyMap{
	SelectItem: key.NewBinding(
		key.WithKeys("enter"),
		key.WithHelp("enter", "use profile"),
	),
	NextItem: key.NewBinding(
		key.WithKeys("tab"),
		key.WithHelp("tab", "next item"),
	),
	PreviousItem: key.NewBinding(
		key.WithKeys("shift+tab"),
		key.WithHelp("shift+tab", "previous item"),
	),
}
