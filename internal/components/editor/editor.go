package editor

import (
	"strings"

	"github.com/atotto/clipboard"
	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/textarea"
	tea "github.com/charmbracelet/bubbletea"
)

// SaveRequestMsg is emitted when the user presses Ctrl+S.
type SaveRequestMsg struct {
	Content string
}

// ExitEditMsg is emitted when the user wants to leave edit mode.
type ExitEditMsg struct {
	Content  string
	Modified bool
}

// Model is the markdown editor component.
type Model struct {
	textarea     textarea.Model
	width        int
	height       int
	focused      bool
	modified     bool
	savedContent string
}

// New creates a new editor model.
func New() Model {
	ta := textarea.New()
	ta.Prompt = ""
	ta.ShowLineNumbers = true
	ta.CharLimit = 0

	// Override key bindings that conflict with app globals.
	km := ta.KeyMap
	km.LineEnd = key.NewBinding(key.WithKeys("end"))
	km.LineNext = key.NewBinding(key.WithKeys("down"))
	km.CharacterBackward = key.NewBinding(key.WithKeys("left"))
	km.TransposeCharacterBackward = key.NewBinding()
	ta.KeyMap = km

	return Model{
		textarea: ta,
	}
}

// SetContent loads content into the editor.
func (m *Model) SetContent(content string) {
	m.textarea.SetValue(content)
	m.savedContent = content
	m.modified = false
}

// Content returns the current editor content.
func (m Model) Content() string {
	return m.textarea.Value()
}

// Modified returns whether the content has unsaved changes.
func (m Model) Modified() bool {
	return m.modified
}

// MarkSaved records the current content as saved.
func (m *Model) MarkSaved() {
	m.savedContent = m.textarea.Value()
	m.modified = false
}

// SetSize updates the editor dimensions.
func (m *Model) SetSize(width, height int) {
	m.width = width
	m.height = height
	m.textarea.SetWidth(width)
	m.textarea.SetHeight(height)
}

// Focus activates the editor for input.
func (m *Model) Focus() tea.Cmd {
	m.focused = true
	return m.textarea.Focus()
}

// Blur deactivates the editor.
func (m *Model) Blur() {
	m.focused = false
	m.textarea.Blur()
}

// Update handles messages for the editor.
func (m Model) Update(msg tea.Msg) (Model, tea.Cmd) {
	if !m.focused {
		return m, nil
	}

	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+s":
			content := m.textarea.Value()
			return m, func() tea.Msg {
				return SaveRequestMsg{Content: content}
			}
		case "ctrl+e", "esc":
			content := m.textarea.Value()
			modified := m.modified
			return m, func() tea.Msg {
				return ExitEditMsg{Content: content, Modified: modified}
			}
		case "ctrl+c":
			m.copyCurrentLine()
			return m, nil
		case "ctrl+x":
			m.cutCurrentLine()
			return m, nil
		}
	}

	var cmd tea.Cmd
	m.textarea, cmd = m.textarea.Update(msg)
	m.modified = m.textarea.Value() != m.savedContent

	return m, cmd
}

// View renders the editor.
func (m Model) View() string {
	return m.textarea.View()
}

func (m *Model) copyCurrentLine() {
	lines := strings.Split(m.textarea.Value(), "\n")
	row := m.textarea.Line()
	if row >= 0 && row < len(lines) {
		_ = clipboard.WriteAll(lines[row])
	}
}

func (m *Model) cutCurrentLine() {
	lines := strings.Split(m.textarea.Value(), "\n")
	row := m.textarea.Line()
	if row < 0 || row >= len(lines) {
		return
	}
	_ = clipboard.WriteAll(lines[row])
	newLines := append(lines[:row], lines[row+1:]...)
	m.textarea.SetValue(strings.Join(newLines, "\n"))
	m.modified = m.textarea.Value() != m.savedContent
}
