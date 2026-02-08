package app

import "github.com/charmbracelet/bubbles/key"

// KeyMap defines all application key bindings.
type KeyMap struct {
	Quit        key.Binding
	Omnibox     key.Binding
	Escape      key.Binding
	ToggleTheme key.Binding

	// Editor
	EditMode key.Binding

	// Viewer scroll (only active when viewer focused)
	ScrollUp   key.Binding
	ScrollDown key.Binding
	PageDown   key.Binding
	PageUp     key.Binding
}

// DefaultKeyMap returns the default key bindings.
func DefaultKeyMap() KeyMap {
	return KeyMap{
		Quit: key.NewBinding(
			key.WithKeys("ctrl+q"),
			key.WithHelp("ctrl+q", "quit"),
		),
		Omnibox: key.NewBinding(
			key.WithKeys("/", ":"),
			key.WithHelp("/", "omnibox"),
		),
		Escape: key.NewBinding(
			key.WithKeys("esc"),
			key.WithHelp("esc", "escape"),
		),
		ToggleTheme: key.NewBinding(
			key.WithKeys("f10"),
			key.WithHelp("f10", "theme"),
		),
		EditMode: key.NewBinding(
			key.WithKeys("ctrl+e"),
			key.WithHelp("ctrl+e", "edit"),
		),
		ScrollUp: key.NewBinding(
			key.WithKeys("w", "k"),
			key.WithHelp("w/k", "scroll up"),
		),
		ScrollDown: key.NewBinding(
			key.WithKeys("s", "j"),
			key.WithHelp("s/j", "scroll down"),
		),
		PageDown: key.NewBinding(
			key.WithKeys(" "),
			key.WithHelp("space", "page down"),
		),
		PageUp: key.NewBinding(
			key.WithKeys("b"),
			key.WithHelp("b", "page up"),
		),
	}
}
