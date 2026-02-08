package viewer

import (
	"strings"

	"crustdown/internal/location"

	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// LinkFollowedMsg is emitted when a link is selected via hint mode.
type LinkFollowedMsg struct {
	URL string
}

// Model is the markdown viewer component.
type Model struct {
	viewport viewport.Model
	location location.Location
	ready    bool
	focused  bool
	darkMode bool
	width    int
	height   int

	// Extracted from last render
	headings []Heading
	links    []ExtractedLink

	// Raw markdown source (for re-rendering on resize)
	rawSource string

	// Link hint mode
	hintState *LinkHintState
	hintStyle lipgloss.Style
}

// New creates a new viewer model.
func New(darkMode bool) Model {
	return Model{
		darkMode: darkMode,
		hintStyle: lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("230")).
			Background(lipgloss.Color("63")),
	}
}

// SetSize updates the viewer dimensions.
func (m *Model) SetSize(width, height int) {
	m.width = width
	m.height = height
	if m.ready {
		m.viewport.Width = width
		m.viewport.Height = height
		if m.rawSource != "" {
			result := RenderMarkdown(m.rawSource, width-2, m.darkMode)
			m.viewport.SetContent(result.Content)
			m.headings = result.Headings
			m.links = result.Links
		}
	}
}

// SetContent loads new markdown content into the viewer.
func (m *Model) SetContent(source string, loc location.Location) {
	m.rawSource = source
	m.location = loc
	m.hintState = nil // exit hint mode on new content

	if !m.ready {
		m.viewport = viewport.New(m.width, m.height)
		m.viewport.Style = lipgloss.NewStyle()
		m.ready = true
	}

	result := RenderMarkdown(source, m.width-2, m.darkMode)
	m.viewport.SetContent(result.Content)
	m.viewport.GotoTop()
	m.headings = result.Headings
	m.links = result.Links
}

// SetDarkMode changes the theme and re-renders.
func (m *Model) SetDarkMode(dark bool) {
	m.darkMode = dark
	if m.rawSource != "" {
		result := RenderMarkdown(m.rawSource, m.width-2, m.darkMode)
		m.viewport.SetContent(result.Content)
		m.headings = result.Headings
		m.links = result.Links
	}
}

// Location returns the current document location.
func (m Model) Location() location.Location {
	return m.location
}

// Headings returns the headings from the current document.
func (m Model) Headings() []Heading {
	return m.headings
}

// Links returns the links from the current document.
func (m Model) Links() []ExtractedLink {
	return m.links
}

// RawSource returns the raw markdown source for editing.
func (m Model) RawSource() string {
	return m.rawSource
}

// SetFocused sets the focus state.
func (m *Model) SetFocused(focused bool) {
	m.focused = focused
}

// EnterHintMode activates link hint mode.
func (m *Model) EnterHintMode() {
	if len(m.links) > 0 {
		state := NewLinkHintState(m.links)
		m.hintState = &state
	}
}

// InHintMode returns true if link hint mode is active.
func (m Model) InHintMode() bool {
	return m.hintState != nil && m.hintState.Active
}

// ScrollToHeading scrolls the viewport to a heading by its slug ID.
func (m *Model) ScrollToHeading(id string) {
	if !m.ready {
		return
	}
	for _, h := range m.headings {
		if h.ID == id {
			totalSourceLines := strings.Count(m.rawSource, "\n") + 1
			if totalSourceLines == 0 {
				return
			}
			totalRenderedLines := m.viewport.TotalLineCount()
			targetLine := (h.Line * totalRenderedLines) / totalSourceLines
			m.viewport.SetYOffset(targetLine)
			return
		}
	}
}

// Update handles messages for the viewer.
func (m Model) Update(msg tea.Msg) (Model, tea.Cmd) {
	if !m.ready {
		return m, nil
	}

	switch msg := msg.(type) {
	case tea.KeyMsg:
		if !m.focused {
			return m, nil
		}

		// Link hint mode intercepts all keys
		if m.InHintMode() {
			url, exit := m.hintState.HandleKey(msg.String())
			if exit {
				m.hintState = nil
				if url != "" {
					return m, func() tea.Msg { return LinkFollowedMsg{URL: url} }
				}
			}
			return m, nil
		}

		switch msg.String() {
		case "w", "k":
			m.viewport.LineUp(3)
			return m, nil
		case "s", "j":
			m.viewport.LineDown(3)
			return m, nil
		case " ":
			m.viewport.HalfViewDown()
			return m, nil
		case "b":
			m.viewport.HalfViewUp()
			return m, nil
		}
	}

	var cmd tea.Cmd
	m.viewport, cmd = m.viewport.Update(msg)
	return m, cmd
}

// View renders the viewer.
func (m Model) View() string {
	if !m.ready {
		return "Loading..."
	}

	content := m.viewport.View()

	// Overlay link hints if active
	if m.InHintMode() {
		filtered := m.hintState.FilteredLabels()
		content = RenderOverlay(
			content,
			m.links,
			filtered,
			m.hintStyle,
			m.viewport.YOffset,
			m.viewport.Height,
		)
	}

	return content
}
