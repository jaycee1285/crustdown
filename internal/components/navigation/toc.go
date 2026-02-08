package navigation

import (
	"fmt"
	"strings"

	"crustdown/internal/components/viewer"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// TOCSelectMsg is emitted when a TOC heading is selected.
type TOCSelectMsg struct {
	HeadingID string
}

// TOCModel displays the table of contents.
type TOCModel struct {
	headings []viewer.Heading
	cursor   int
	offset   int
	width    int
	height   int
	focused  bool

	selectedStyle lipgloss.Style
	normalStyle   lipgloss.Style
}

// NewTOCModel creates a new TOC model.
func NewTOCModel() TOCModel {
	return TOCModel{
		selectedStyle: lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("230")).
			Background(lipgloss.Color("63")),
		normalStyle: lipgloss.NewStyle(),
	}
}

// SetHeadings updates the displayed headings.
func (m *TOCModel) SetHeadings(headings []viewer.Heading) {
	m.headings = headings
	m.cursor = 0
	m.offset = 0
}

// SetSize updates the dimensions.
func (m *TOCModel) SetSize(width, height int) {
	m.width = width
	m.height = height
}

// SetFocused sets the focus state.
func (m *TOCModel) SetFocused(focused bool) {
	m.focused = focused
}

// Update handles messages.
func (m TOCModel) Update(msg tea.Msg) (TOCModel, tea.Cmd) {
	if !m.focused || len(m.headings) == 0 {
		return m, nil
	}

	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "up", "k":
			if m.cursor > 0 {
				m.cursor--
				m.ensureVisible()
			}
		case "down", "j":
			if m.cursor < len(m.headings)-1 {
				m.cursor++
				m.ensureVisible()
			}
		case "enter":
			if m.cursor < len(m.headings) {
				h := m.headings[m.cursor]
				return m, func() tea.Msg { return TOCSelectMsg{HeadingID: h.ID} }
			}
		}
	}
	return m, nil
}

func (m *TOCModel) ensureVisible() {
	if m.cursor < m.offset {
		m.offset = m.cursor
	}
	if m.cursor >= m.offset+m.height {
		m.offset = m.cursor - m.height + 1
	}
}

// View renders the TOC.
func (m TOCModel) View() string {
	if len(m.headings) == 0 {
		return lipgloss.NewStyle().
			Faint(true).
			Width(m.width).
			Render("No headings")
	}

	var lines []string
	end := m.offset + m.height
	if end > len(m.headings) {
		end = len(m.headings)
	}

	for i := m.offset; i < end; i++ {
		h := m.headings[i]
		indent := strings.Repeat("  ", h.Level-1)
		text := fmt.Sprintf("%s%s", indent, h.Text)

		// Truncate to width
		if len(text) > m.width-1 {
			text = text[:m.width-4] + "..."
		}

		if i == m.cursor && m.focused {
			lines = append(lines, m.selectedStyle.Width(m.width).Render(text))
		} else {
			lines = append(lines, m.normalStyle.Width(m.width).Render(text))
		}
	}

	// Pad remaining lines
	for len(lines) < m.height {
		lines = append(lines, strings.Repeat(" ", m.width))
	}

	return strings.Join(lines, "\n")
}
