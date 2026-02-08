package navigation

import (
	"strings"

	"crustdown/internal/components/viewer"
	"crustdown/internal/data"
	"crustdown/internal/location"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// Tab identifies a navigation tab.
type Tab int

const (
	TabContents Tab = iota
	TabLocal
	TabBookmarks
	TabHistory
	NumTabs = 4
)

var tabNames = [NumTabs]string{"Contents", "Local", "Bookmarks", "History"}

// Model is the navigation sidebar container.
type Model struct {
	activeTab Tab
	toc       TOCModel
	fileTree  FileTreeModel
	bookmarks BookmarksModel
	history   HistoryModel

	visible bool
	width   int
	height  int
	focused bool

	borderStyle    lipgloss.Style
	tabActiveStyle lipgloss.Style
	tabStyle       lipgloss.Style
}

// New creates a new navigation model.
func New(
	root string,
	exts []string,
	borderStyle lipgloss.Style,
	tabActiveStyle lipgloss.Style,
	tabStyle lipgloss.Style,
) Model {
	return Model{
		activeTab:      TabContents,
		toc:            NewTOCModel(),
		fileTree:       NewFileTreeModel(root, exts),
		bookmarks:      NewBookmarksModel(),
		history:         NewHistoryModel(),
		visible:        true,
		borderStyle:    borderStyle,
		tabActiveStyle: tabActiveStyle,
		tabStyle:       tabStyle,
	}
}

// SetSize updates the sidebar dimensions.
func (m *Model) SetSize(width, height int) {
	m.width = width
	m.height = height
	tabBarHeight := 2 // tab bar + separator
	paneHeight := height - tabBarHeight
	paneWidth := width - 2 // border

	m.toc.SetSize(paneWidth, paneHeight)
	m.fileTree.SetSize(paneWidth, paneHeight)
	m.bookmarks.SetSize(paneWidth, paneHeight)
	m.history.SetSize(paneWidth, paneHeight)
}

// SetVisible shows or hides the sidebar.
func (m *Model) SetVisible(visible bool) {
	m.visible = visible
}

// Visible returns whether the sidebar is visible.
func (m Model) Visible() bool {
	return m.visible
}

// Toggle toggles the sidebar visibility.
func (m *Model) Toggle() {
	m.visible = !m.visible
}

// SetFocused sets the focus state.
func (m *Model) SetFocused(focused bool) {
	m.focused = focused
	m.updatePaneFocus()
}

// Focused returns whether the sidebar is focused.
func (m Model) Focused() bool {
	return m.focused
}

// SetActiveTab switches to the specified tab.
func (m *Model) SetActiveTab(tab Tab) {
	m.activeTab = tab
	m.updatePaneFocus()
}

// ActiveTab returns the current tab.
func (m Model) ActiveTab() Tab {
	return m.activeTab
}

func (m *Model) updatePaneFocus() {
	m.toc.SetFocused(m.focused && m.activeTab == TabContents)
	m.fileTree.SetFocused(m.focused && m.activeTab == TabLocal)
	m.bookmarks.SetFocused(m.focused && m.activeTab == TabBookmarks)
	m.history.SetFocused(m.focused && m.activeTab == TabHistory)
}

// SetHeadings updates the TOC headings.
func (m *Model) SetHeadings(headings []viewer.Heading) {
	m.toc.SetHeadings(headings)
}

// SetFileRoot changes the file tree root directory.
func (m *Model) SetFileRoot(root string) {
	m.fileTree.SetRoot(root)
}

// SetBookmarks updates the displayed bookmarks.
func (m *Model) SetBookmarks(bookmarks []data.Bookmark) {
	m.bookmarks.SetBookmarks(bookmarks)
}

// SetHistory updates the displayed history.
func (m *Model) SetHistory(locs []location.Location) {
	m.history.SetLocations(locs)
}

// RefreshFileTree reloads the file tree from disk.
func (m *Model) RefreshFileTree() {
	m.fileTree.Refresh()
}

// ClearFileTreeClipboard clears the file tree clipboard after a paste.
func (m *Model) ClearFileTreeClipboard() {
	m.fileTree.ClearClipboard()
}

// Update handles messages.
func (m Model) Update(msg tea.Msg) (Model, tea.Cmd) {
	if !m.visible || !m.focused {
		return m, nil
	}

	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case ",", "shift+left":
			m.activeTab = (m.activeTab - 1 + NumTabs) % NumTabs
			m.updatePaneFocus()
			return m, nil
		case ".", "shift+right":
			m.activeTab = (m.activeTab + 1) % NumTabs
			m.updatePaneFocus()
			return m, nil
		}
	}

	// Dispatch to active pane
	var cmd tea.Cmd
	switch m.activeTab {
	case TabContents:
		m.toc, cmd = m.toc.Update(msg)
	case TabLocal:
		m.fileTree, cmd = m.fileTree.Update(msg)
	case TabBookmarks:
		m.bookmarks, cmd = m.bookmarks.Update(msg)
	case TabHistory:
		m.history, cmd = m.history.Update(msg)
	}

	return m, cmd
}

// View renders the navigation sidebar.
func (m Model) View() string {
	if !m.visible {
		return ""
	}

	// Tab bar
	var tabs []string
	for i := Tab(0); i < NumTabs; i++ {
		name := tabNames[i]
		if i == m.activeTab {
			tabs = append(tabs, m.tabActiveStyle.Render(name))
		} else {
			tabs = append(tabs, m.tabStyle.Render(name))
		}
	}
	tabBar := strings.Join(tabs, " ")
	separator := strings.Repeat("─", m.width-2)

	// Active pane content
	var paneContent string
	switch m.activeTab {
	case TabContents:
		paneContent = m.toc.View()
	case TabLocal:
		paneContent = m.fileTree.View()
	case TabBookmarks:
		paneContent = m.bookmarks.View()
	case TabHistory:
		paneContent = m.history.View()
	}

	content := tabBar + "\n" + separator + "\n" + paneContent

	return m.borderStyle.
		Width(m.width - 2).
		Height(m.height).
		Render(content)
}
