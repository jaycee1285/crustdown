package footer

import (
	"github.com/charmbracelet/lipgloss"
)

// FocusContext indicates what's currently focused for context-sensitive help.
type FocusContext int

const (
	FocusViewer FocusContext = iota
	FocusOmnibox
	FocusNavigation
	FocusEditor
)

// Model is the footer help bar.
type Model struct {
	width        int
	keyStyle     lipgloss.Style
	textStyle    lipgloss.Style
	focusContext FocusContext
}

// New creates a new footer model.
func New(keyStyle, textStyle lipgloss.Style) Model {
	return Model{
		keyStyle:  keyStyle,
		textStyle: textStyle,
	}
}

// SetWidth updates the footer width.
func (m *Model) SetWidth(width int) {
	m.width = width
}

// SetFocusContext updates the displayed help hints.
func (m *Model) SetFocusContext(ctx FocusContext) {
	m.focusContext = ctx
}

func (m Model) key(k string) string {
	return m.keyStyle.Render(k)
}

func (m Model) text(t string) string {
	return m.textStyle.Render(t)
}

// View renders the footer.
func (m Model) View() string {
	var items string

	switch m.focusContext {
	case FocusViewer:
		items = m.key("/") + m.text(" omnibox  ") +
			m.key("w/k") + m.text(" up  ") +
			m.key("s/j") + m.text(" down  ") +
			m.key("space") + m.text(" pgdn  ") +
			m.key("b") + m.text(" pgup  ") +
			m.key("ctrl+e") + m.text(" edit  ") +
			m.key("ctrl+n") + m.text(" nav  ") +
			m.key("ctrl+q") + m.text(" quit")
	case FocusOmnibox:
		items = m.key("enter") + m.text(" go  ") +
			m.key("esc") + m.text(" back  ") +
			m.key("ctrl+q") + m.text(" quit")
	case FocusNavigation:
		items = m.key("esc") + m.text(" viewer  ") +
			m.key(",/.") + m.text(" tabs  ") +
			m.key("ctrl+n") + m.text(" hide  ") +
			m.key("ctrl+q") + m.text(" quit")
	case FocusEditor:
		items = m.key("ctrl+s") + m.text(" save  ") +
			m.key("ctrl+c") + m.text(" copy line  ") +
			m.key("ctrl+x") + m.text(" cut line  ") +
			m.key("ctrl+v") + m.text(" paste  ") +
			m.key("esc") + m.text(" viewer  ") +
			m.key("ctrl+q") + m.text(" quit")
	}

	return m.textStyle.Width(m.width).Render(items)
}
