package navigation

import (
	"fmt"
	"strings"

	"crustdown/internal/location"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// HistorySelectMsg is emitted when a history entry is selected.
type HistorySelectMsg struct {
	Location location.Location
}

// HistoryDeleteMsg requests deletion of a history entry.
type HistoryDeleteMsg struct {
	Index int
}

// HistoryClearMsg requests clearing all history.
type HistoryClearMsg struct{}

// HistoryModel displays browsing history.
type HistoryModel struct {
	locations []location.Location
	cursor    int
	offset    int
	width     int
	height    int
	focused   bool

	selectedStyle lipgloss.Style
	titleStyle    lipgloss.Style
	locStyle      lipgloss.Style
}

// NewHistoryModel creates a new history model.
func NewHistoryModel() HistoryModel {
	return HistoryModel{
		selectedStyle: lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("230")).
			Background(lipgloss.Color("63")),
		titleStyle: lipgloss.NewStyle().Bold(true),
		locStyle:   lipgloss.NewStyle().Faint(true),
	}
}

// SetLocations updates the displayed history (expects newest-first order).
func (m *HistoryModel) SetLocations(locs []location.Location) {
	// Reverse so newest is first
	m.locations = make([]location.Location, len(locs))
	for i, loc := range locs {
		m.locations[len(locs)-1-i] = loc
	}
	if m.cursor >= len(m.locations) {
		m.cursor = len(m.locations) - 1
	}
	if m.cursor < 0 {
		m.cursor = 0
	}
}

// SetSize updates the dimensions.
func (m *HistoryModel) SetSize(width, height int) {
	m.width = width
	m.height = height
}

// SetFocused sets the focus state.
func (m *HistoryModel) SetFocused(focused bool) {
	m.focused = focused
}

// Update handles messages.
func (m HistoryModel) Update(msg tea.Msg) (HistoryModel, tea.Cmd) {
	if !m.focused || len(m.locations) == 0 {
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
			if m.cursor < len(m.locations)-1 {
				m.cursor++
				m.ensureVisible()
			}
		case "enter":
			if m.cursor < len(m.locations) {
				loc := m.locations[m.cursor]
				return m, func() tea.Msg { return HistorySelectMsg{Location: loc} }
			}
		case "delete", "x":
			if m.cursor < len(m.locations) {
				// Map reversed cursor back to original index
				idx := len(m.locations) - 1 - m.cursor
				return m, func() tea.Msg { return HistoryDeleteMsg{Index: idx} }
			}
		case "backspace":
			return m, func() tea.Msg { return HistoryClearMsg{} }
		}
	}
	return m, nil
}

func (m *HistoryModel) ensureVisible() {
	rowsPerItem := 2
	visibleItems := m.height / rowsPerItem
	if m.cursor < m.offset {
		m.offset = m.cursor
	}
	if m.cursor >= m.offset+visibleItems {
		m.offset = m.cursor - visibleItems + 1
	}
}

// View renders the history list.
func (m HistoryModel) View() string {
	if len(m.locations) == 0 {
		return lipgloss.NewStyle().
			Faint(true).
			Width(m.width).
			Render("No history")
	}

	var lines []string
	rowsPerItem := 2
	visibleItems := m.height / rowsPerItem
	end := m.offset + visibleItems
	if end > len(m.locations) {
		end = len(m.locations)
	}

	for i := m.offset; i < end; i++ {
		loc := m.locations[i]
		icon := "# "
		if loc.IsRemote() {
			icon = "@ "
		}

		title := fmt.Sprintf("%s%s", icon, loc.Name())
		parent := loc.Dir()

		if len(title) > m.width {
			title = title[:m.width-3] + "..."
		}
		if len(parent) > m.width {
			parent = parent[:m.width-3] + "..."
		}

		if i == m.cursor && m.focused {
			lines = append(lines, m.selectedStyle.Width(m.width).Render(title))
			lines = append(lines, m.selectedStyle.Width(m.width).Render(parent))
		} else {
			lines = append(lines, m.titleStyle.Width(m.width).Render(title))
			lines = append(lines, m.locStyle.Width(m.width).Render(parent))
		}
	}

	for len(lines) < m.height {
		lines = append(lines, strings.Repeat(" ", m.width))
	}

	return strings.Join(lines, "\n")
}
