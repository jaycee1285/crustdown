package dialog

import (
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// Kind identifies the type of dialog.
type Kind int

const (
	KindError Kind = iota
	KindConfirm
	KindInput
)

// ResultMsg is sent when a dialog is dismissed.
type ResultMsg struct {
	Kind      Kind
	Confirmed bool
	Value     string
	Tag       string // opaque identifier for matching results to requests
}

// Model represents an active dialog overlay.
type Model struct {
	kind    Kind
	title   string
	message string
	tag     string

	// For confirm dialogs
	confirmFocus int // 0 = yes, 1 = no

	// For input dialogs
	inputValue  string
	inputCursor int
	inputPrompt string

	// Styling
	boxStyle   lipgloss.Style
	titleStyle lipgloss.Style
	errorColor lipgloss.Color

	width  int
	height int
}

// NewError creates an error dialog.
func NewError(title, message string, boxStyle lipgloss.Style, titleStyle lipgloss.Style, errorColor lipgloss.Color) Model {
	return Model{
		kind:       KindError,
		title:      title,
		message:    message,
		boxStyle:   boxStyle,
		titleStyle: titleStyle,
		errorColor: errorColor,
	}
}

// NewConfirm creates a yes/no confirmation dialog.
func NewConfirm(title, message, tag string, boxStyle lipgloss.Style, titleStyle lipgloss.Style) Model {
	return Model{
		kind:       KindConfirm,
		title:      title,
		message:    message,
		tag:        tag,
		boxStyle:   boxStyle,
		titleStyle: titleStyle,
	}
}

// NewInput creates a text input dialog.
func NewInput(prompt, initial, tag string, boxStyle lipgloss.Style, titleStyle lipgloss.Style) Model {
	return Model{
		kind:        KindInput,
		title:       prompt,
		inputPrompt: prompt,
		inputValue:  initial,
		inputCursor: len(initial),
		tag:         tag,
		boxStyle:    boxStyle,
		titleStyle:  titleStyle,
	}
}

// SetSize updates the overlay dimensions.
func (m *Model) SetSize(width, height int) {
	m.width = width
	m.height = height
}

// Update handles messages for the dialog.
func (m Model) Update(msg tea.Msg) (Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch m.kind {
		case KindError:
			switch msg.String() {
			case "enter", "esc":
				return m, func() tea.Msg { return ResultMsg{Kind: KindError} }
			}

		case KindConfirm:
			switch msg.String() {
			case "left", "h":
				m.confirmFocus = 0
			case "right", "l":
				m.confirmFocus = 1
			case "y":
				return m, func() tea.Msg {
					return ResultMsg{Kind: KindConfirm, Confirmed: true, Tag: m.tag}
				}
			case "n", "esc":
				return m, func() tea.Msg {
					return ResultMsg{Kind: KindConfirm, Confirmed: false, Tag: m.tag}
				}
			case "enter":
				confirmed := m.confirmFocus == 0
				return m, func() tea.Msg {
					return ResultMsg{Kind: KindConfirm, Confirmed: confirmed, Tag: m.tag}
				}
			}

		case KindInput:
			switch msg.String() {
			case "esc":
				return m, func() tea.Msg {
					return ResultMsg{Kind: KindInput, Confirmed: false, Tag: m.tag}
				}
			case "enter":
				value := strings.TrimSpace(m.inputValue)
				if value != "" {
					return m, func() tea.Msg {
						return ResultMsg{Kind: KindInput, Confirmed: true, Value: value, Tag: m.tag}
					}
				}
			case "backspace":
				if len(m.inputValue) > 0 {
					m.inputValue = m.inputValue[:len(m.inputValue)-1]
					m.inputCursor = len(m.inputValue)
				}
			default:
				if len(msg.String()) == 1 {
					m.inputValue += msg.String()
					m.inputCursor = len(m.inputValue)
				}
			}
		}
	}
	return m, nil
}

// View renders the dialog.
func (m Model) View() string {
	var content string

	switch m.kind {
	case KindError:
		title := m.titleStyle.Foreground(m.errorColor).Render(m.title)
		content = title + "\n\n" + m.message + "\n\n" +
			lipgloss.NewStyle().Bold(true).Render("[OK]")

	case KindConfirm:
		title := m.titleStyle.Render(m.title)
		yesStyle := lipgloss.NewStyle()
		noStyle := lipgloss.NewStyle()
		if m.confirmFocus == 0 {
			yesStyle = yesStyle.Bold(true).Underline(true)
		} else {
			noStyle = noStyle.Bold(true).Underline(true)
		}
		content = title + "\n\n" + m.message + "\n\n" +
			yesStyle.Render("[Yes]") + "  " + noStyle.Render("[No]")

	case KindInput:
		title := m.titleStyle.Render(m.inputPrompt)
		inputLine := m.inputValue + "█"
		content = title + "\n\n" + inputLine + "\n\n" +
			lipgloss.NewStyle().Faint(true).Render("enter to confirm, esc to cancel")
	}

	dialogWidth := 50
	if dialogWidth > m.width-4 {
		dialogWidth = m.width - 4
	}

	box := m.boxStyle.Width(dialogWidth).Render(content)
	return box
}

// Overlay renders the dialog centered over the existing view.
func (m Model) Overlay(bg string, width, height int) string {
	dialog := m.View()
	dialogLines := strings.Split(dialog, "\n")
	bgLines := strings.Split(bg, "\n")

	// Pad background to full height
	for len(bgLines) < height {
		bgLines = append(bgLines, strings.Repeat(" ", width))
	}

	// Calculate centering
	dialogHeight := len(dialogLines)
	dialogWidth := lipgloss.Width(dialog)
	startRow := (height - dialogHeight) / 2
	startCol := (width - dialogWidth) / 2

	if startRow < 0 {
		startRow = 0
	}
	if startCol < 0 {
		startCol = 0
	}

	// Overlay dialog lines onto background
	for i, line := range dialogLines {
		row := startRow + i
		if row >= len(bgLines) {
			break
		}
		bgLine := bgLines[row]
		bgRunes := []rune(bgLine)

		// Pad background line if needed
		for len(bgRunes) < startCol+lipgloss.Width(line) {
			bgRunes = append(bgRunes, ' ')
		}

		// Build new line: bg prefix + dialog line + bg suffix
		prefix := string(bgRunes[:startCol])
		suffix := ""
		endCol := startCol + lipgloss.Width(line)
		if endCol < len(bgRunes) {
			suffix = string(bgRunes[endCol:])
		}
		bgLines[row] = prefix + line + suffix
	}

	return strings.Join(bgLines[:height], "\n")
}
