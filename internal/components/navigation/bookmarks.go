package navigation

import (
	"fmt"
	"strings"

	"crustdown/internal/data"
	"crustdown/internal/location"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// BookmarkSelectMsg is emitted when a bookmark is selected.
type BookmarkSelectMsg struct {
	Location location.Location
}

// BookmarkDeleteMsg requests deletion of a bookmark (with confirmation).
type BookmarkDeleteMsg struct {
	Index int
	Title string
}

// BookmarkRenameMsg requests renaming a bookmark (shows input dialog).
type BookmarkRenameMsg struct {
	Index    int
	OldTitle string
}

// BookmarksModel displays and manages bookmarks.
type BookmarksModel struct {
	bookmarks []data.Bookmark
	cursor    int
	offset    int
	width     int
	height    int
	focused   bool

	selectedStyle lipgloss.Style
	titleStyle    lipgloss.Style
	locStyle      lipgloss.Style
}

// NewBookmarksModel creates a new bookmarks model.
func NewBookmarksModel() BookmarksModel {
	return BookmarksModel{
		selectedStyle: lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("230")).
			Background(lipgloss.Color("63")),
		titleStyle: lipgloss.NewStyle().Bold(true),
		locStyle:   lipgloss.NewStyle().Faint(true),
	}
}

// SetBookmarks updates the displayed bookmarks.
func (m *BookmarksModel) SetBookmarks(bookmarks []data.Bookmark) {
	m.bookmarks = bookmarks
	if m.cursor >= len(m.bookmarks) {
		m.cursor = len(m.bookmarks) - 1
	}
	if m.cursor < 0 {
		m.cursor = 0
	}
}

// SetSize updates the dimensions.
func (m *BookmarksModel) SetSize(width, height int) {
	m.width = width
	m.height = height
}

// SetFocused sets the focus state.
func (m *BookmarksModel) SetFocused(focused bool) {
	m.focused = focused
}

// Update handles messages.
func (m BookmarksModel) Update(msg tea.Msg) (BookmarksModel, tea.Cmd) {
	if !m.focused || len(m.bookmarks) == 0 {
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
			if m.cursor < len(m.bookmarks)-1 {
				m.cursor++
				m.ensureVisible()
			}
		case "enter":
			if m.cursor < len(m.bookmarks) {
				bm := m.bookmarks[m.cursor]
				return m, func() tea.Msg { return BookmarkSelectMsg{Location: bm.Location} }
			}
		case "delete", "x":
			if m.cursor < len(m.bookmarks) {
				idx := m.cursor
				title := m.bookmarks[idx].Title
				return m, func() tea.Msg { return BookmarkDeleteMsg{Index: idx, Title: title} }
			}
		case "r":
			if m.cursor < len(m.bookmarks) {
				idx := m.cursor
				title := m.bookmarks[idx].Title
				return m, func() tea.Msg { return BookmarkRenameMsg{Index: idx, OldTitle: title} }
			}
		}
	}
	return m, nil
}

func (m *BookmarksModel) ensureVisible() {
	rowsPerItem := 2
	visibleItems := m.height / rowsPerItem
	if m.cursor < m.offset {
		m.offset = m.cursor
	}
	if m.cursor >= m.offset+visibleItems {
		m.offset = m.cursor - visibleItems + 1
	}
}

// View renders the bookmarks list.
func (m BookmarksModel) View() string {
	if len(m.bookmarks) == 0 {
		return lipgloss.NewStyle().
			Faint(true).
			Width(m.width).
			Render("No bookmarks\nPress Ctrl+D to bookmark")
	}

	var lines []string
	rowsPerItem := 2
	visibleItems := m.height / rowsPerItem
	end := m.offset + visibleItems
	if end > len(m.bookmarks) {
		end = len(m.bookmarks)
	}

	for i := m.offset; i < end; i++ {
		bm := m.bookmarks[i]
		icon := "# "
		if bm.Location.IsRemote() {
			icon = "@ "
		}

		title := fmt.Sprintf("%s%s", icon, bm.Title)
		loc := bm.Location.String()

		if len(title) > m.width {
			title = title[:m.width-3] + "..."
		}
		if len(loc) > m.width {
			loc = loc[:m.width-3] + "..."
		}

		if i == m.cursor && m.focused {
			lines = append(lines, m.selectedStyle.Width(m.width).Render(title))
			lines = append(lines, m.selectedStyle.Width(m.width).Render(loc))
		} else {
			lines = append(lines, m.titleStyle.Width(m.width).Render(title))
			lines = append(lines, m.locStyle.Width(m.width).Render(loc))
		}
	}

	for len(lines) < m.height {
		lines = append(lines, strings.Repeat(" ", m.width))
	}

	return strings.Join(lines, "\n")
}
