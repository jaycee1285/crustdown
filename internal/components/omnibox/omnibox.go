package omnibox

import (
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// Model is the omnibox (address bar + command input).
type Model struct {
	input   textinput.Model
	focused bool
	width   int

	// Styles
	normalStyle  lipgloss.Style
	focusedStyle lipgloss.Style
}

// New creates a new omnibox model.
func New(normalStyle, focusedStyle lipgloss.Style) Model {
	ti := textinput.New()
	ti.Placeholder = "Enter path, URL, or command..."
	ti.CharLimit = 1024

	return Model{
		input:        ti,
		normalStyle:  normalStyle,
		focusedStyle: focusedStyle,
	}
}

// SetWidth updates the omnibox width.
func (m *Model) SetWidth(width int) {
	m.width = width
	// Account for border padding
	m.input.Width = width - 4
}

// SetFocused sets the focus state.
func (m *Model) SetFocused(focused bool) {
	m.focused = focused
	if focused {
		m.input.Focus()
	} else {
		m.input.Blur()
	}
}

// Focused returns whether the omnibox is focused.
func (m Model) Focused() bool {
	return m.focused
}

// SetValue sets the omnibox text without triggering a submit.
func (m *Model) SetValue(v string) {
	m.input.SetValue(v)
}

// Value returns the current text.
func (m Model) Value() string {
	return m.input.Value()
}

// Clear empties the omnibox.
func (m *Model) Clear() {
	m.input.SetValue("")
}

// Update handles messages.
func (m Model) Update(msg tea.Msg) (Model, tea.Cmd) {
	if !m.focused {
		return m, nil
	}

	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "enter":
			value := m.input.Value()
			if value == "" {
				return m, nil
			}
			return m, func() tea.Msg {
				return SubmitMsg{Value: value}
			}
		case "esc":
			// Escape handled by root model
			return m, nil
		}
	}

	var cmd tea.Cmd
	m.input, cmd = m.input.Update(msg)
	return m, cmd
}

// View renders the omnibox.
func (m Model) View() string {
	style := m.normalStyle
	if m.focused {
		style = m.focusedStyle
	}
	return style.Width(m.width - 2).Render(m.input.View())
}

// SubmitMsg is sent when the user presses Enter in the omnibox.
type SubmitMsg struct {
	Value string
}
