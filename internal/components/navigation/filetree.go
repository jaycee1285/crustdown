package navigation

import (
	"os"
	"path/filepath"
	"sort"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"crustdown/internal/location"
	"crustdown/internal/style"
)

// FileSelectMsg is emitted when a file is selected.
type FileSelectMsg struct {
	Path string
}

// FileNewRequestMsg is emitted when user wants to create a new file.
type FileNewRequestMsg struct {
	Dir string // directory to create the file in
}

// FolderNewRequestMsg is emitted when user wants to create a new folder.
type FolderNewRequestMsg struct {
	Dir string // directory to create the folder in
}

// FileDeleteRequestMsg is emitted when user wants to delete a file or folder.
type FileDeleteRequestMsg struct {
	Path  string
	IsDir bool
	Name  string
}

// FileRenameRequestMsg is emitted when user wants to rename a file or folder.
type FileRenameRequestMsg struct {
	Path    string
	OldName string
	IsDir   bool
}

// FilePasteRequestMsg is emitted when user wants to paste a copied/cut file.
type FilePasteRequestMsg struct {
	SourcePath string
	DestDir    string
	IsCut      bool // true = move, false = copy
}

// ClipboardMode indicates whether the clipboard contains a copy or cut operation.
type ClipboardMode int

const (
	ClipboardEmpty ClipboardMode = iota
	ClipboardCopy
	ClipboardCut
)

// FileTreeNode represents a node in the file tree.
type FileTreeNode struct {
	Name     string
	Path     string
	IsDir    bool
	Expanded bool
	Depth    int
	Children []FileTreeNode
}

// FileTreeModel is a hierarchical file browser filtered to markdown files.
type FileTreeModel struct {
	root    string
	nodes   []FileTreeNode // flattened visible nodes
	cursor  int
	offset  int
	width   int
	height  int
	focused bool

	markdownExts []string

	// Clipboard for copy/cut operations
	clipboardPath string
	clipboardMode ClipboardMode

	selectedStyle lipgloss.Style
	dirStyle      lipgloss.Style
	fileStyle     lipgloss.Style
	cutStyle      lipgloss.Style // dimmed style for cut items
}

// NewFileTreeModel creates a new file tree.
func NewFileTreeModel(root string, exts []string) FileTreeModel {
	if root == "" {
		home, _ := os.UserHomeDir()
		root = home
	}

	m := FileTreeModel{
		root:         root,
		markdownExts: exts,
		selectedStyle: lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("230")).
			Background(lipgloss.Color("63")),
		dirStyle: lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("33")),
		fileStyle: lipgloss.NewStyle(),
		cutStyle: lipgloss.NewStyle().
			Foreground(style.GetTerminalColors().Red).
			Strikethrough(true),
	}
	m.refresh()
	return m
}

// SetRoot changes the root directory.
func (m *FileTreeModel) SetRoot(root string) {
	m.root = root
	m.cursor = 0
	m.offset = 0
	m.refresh()
}

// SetSize updates the dimensions.
func (m *FileTreeModel) SetSize(width, height int) {
	m.width = width
	m.height = height
}

// SetFocused sets the focus state.
func (m *FileTreeModel) SetFocused(focused bool) {
	m.focused = focused
}

// refresh rebuilds the flattened node list from the filesystem.
func (m *FileTreeModel) refresh() {
	m.nodes = m.buildNodes(m.root, 0, nil)
}

// buildNodes reads a directory and builds the node list, preserving expanded state.
func (m *FileTreeModel) buildNodes(dir string, depth int, oldNodes []FileTreeNode) []FileTreeNode {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}

	// Build expanded map from old nodes
	expandedMap := make(map[string]bool)
	for _, n := range oldNodes {
		if n.Expanded {
			expandedMap[n.Path] = true
		}
	}

	var nodes []FileTreeNode

	// Separate dirs and files, sort each
	var dirs, files []os.DirEntry
	for _, e := range entries {
		name := e.Name()
		if strings.HasPrefix(name, ".") {
			continue
		}
		if e.IsDir() {
			dirs = append(dirs, e)
		} else if m.isMarkdown(name) {
			files = append(files, e)
		}
	}

	sort.Slice(dirs, func(i, j int) bool {
		return strings.ToLower(dirs[i].Name()) < strings.ToLower(dirs[j].Name())
	})
	sort.Slice(files, func(i, j int) bool {
		return strings.ToLower(files[i].Name()) < strings.ToLower(files[j].Name())
	})

	for _, e := range dirs {
		path := filepath.Join(dir, e.Name())
		expanded := expandedMap[path]
		node := FileTreeNode{
			Name:     e.Name(),
			Path:     path,
			IsDir:    true,
			Expanded: expanded,
			Depth:    depth,
		}
		nodes = append(nodes, node)
		if expanded {
			children := m.buildNodes(path, depth+1, oldNodes)
			nodes = append(nodes, children...)
		}
	}

	for _, e := range files {
		path := filepath.Join(dir, e.Name())
		nodes = append(nodes, FileTreeNode{
			Name:  e.Name(),
			Path:  path,
			IsDir: false,
			Depth: depth,
		})
	}

	return nodes
}

func (m *FileTreeModel) isMarkdown(name string) bool {
	return location.IsMaybeMarkdown(name)
}

// Refresh reloads the file tree from disk.
func (m *FileTreeModel) Refresh() {
	oldNodes := m.nodes
	m.nodes = m.buildNodes(m.root, 0, oldNodes)
	if m.cursor >= len(m.nodes) {
		m.cursor = len(m.nodes) - 1
	}
	if m.cursor < 0 {
		m.cursor = 0
	}
}

// ClearClipboard clears the clipboard after a successful paste.
func (m *FileTreeModel) ClearClipboard() {
	m.clipboardPath = ""
	m.clipboardMode = ClipboardEmpty
}

// contextDir returns the directory for creating new items.
// If cursor is on a directory, returns that directory.
// If cursor is on a file, returns the file's parent directory.
func (m *FileTreeModel) contextDir() string {
	if m.cursor < 0 || m.cursor >= len(m.nodes) {
		return m.root
	}
	node := m.nodes[m.cursor]
	if node.IsDir {
		return node.Path
	}
	return filepath.Dir(node.Path)
}

// selectedNode returns the currently selected node, or nil if none.
func (m *FileTreeModel) selectedNode() *FileTreeNode {
	if m.cursor < 0 || m.cursor >= len(m.nodes) {
		return nil
	}
	return &m.nodes[m.cursor]
}

// toggleExpand expands or collapses the current directory node.
func (m *FileTreeModel) toggleExpand() {
	if m.cursor < 0 || m.cursor >= len(m.nodes) {
		return
	}
	node := &m.nodes[m.cursor]
	if !node.IsDir {
		return
	}
	node.Expanded = !node.Expanded

	// Rebuild flattened list preserving expanded states
	oldNodes := m.nodes
	m.nodes = m.buildNodes(m.root, 0, oldNodes)

	// Clamp cursor
	if m.cursor >= len(m.nodes) {
		m.cursor = len(m.nodes) - 1
	}
}

// Update handles messages.
func (m FileTreeModel) Update(msg tea.Msg) (FileTreeModel, tea.Cmd) {
	if !m.focused || len(m.nodes) == 0 {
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
			if m.cursor < len(m.nodes)-1 {
				m.cursor++
				m.ensureVisible()
			}
		case "right", "l":
			if m.cursor < len(m.nodes) && m.nodes[m.cursor].IsDir && !m.nodes[m.cursor].Expanded {
				m.toggleExpand()
			}
		case "left", "h":
			if m.cursor < len(m.nodes) && m.nodes[m.cursor].IsDir && m.nodes[m.cursor].Expanded {
				m.toggleExpand()
			}
		case "enter":
			if m.cursor < len(m.nodes) {
				node := m.nodes[m.cursor]
				if node.IsDir {
					m.toggleExpand()
				} else {
					return m, func() tea.Msg { return FileSelectMsg{Path: node.Path} }
				}
			}
		case "n":
			dir := m.contextDir()
			return m, func() tea.Msg { return FileNewRequestMsg{Dir: dir} }
		case "N":
			dir := m.contextDir()
			return m, func() tea.Msg { return FolderNewRequestMsg{Dir: dir} }
		case "d":
			if node := m.selectedNode(); node != nil {
				return m, func() tea.Msg {
					return FileDeleteRequestMsg{
						Path:  node.Path,
						IsDir: node.IsDir,
						Name:  node.Name,
					}
				}
			}
		case "c", "y":
			if node := m.selectedNode(); node != nil {
				m.clipboardPath = node.Path
				m.clipboardMode = ClipboardCopy
			}
		case "x":
			if node := m.selectedNode(); node != nil {
				m.clipboardPath = node.Path
				m.clipboardMode = ClipboardCut
			}
		case "p":
			if m.clipboardMode != ClipboardEmpty && m.clipboardPath != "" {
				destDir := m.contextDir()
				srcPath := m.clipboardPath
				isCut := m.clipboardMode == ClipboardCut
				return m, func() tea.Msg {
					return FilePasteRequestMsg{
						SourcePath: srcPath,
						DestDir:    destDir,
						IsCut:      isCut,
					}
				}
			}
		case "r":
			if node := m.selectedNode(); node != nil {
				return m, func() tea.Msg {
					return FileRenameRequestMsg{
						Path:    node.Path,
						OldName: node.Name,
						IsDir:   node.IsDir,
					}
				}
			}
		}
	}
	return m, nil
}

func (m *FileTreeModel) ensureVisible() {
	if m.cursor < m.offset {
		m.offset = m.cursor
	}
	if m.cursor >= m.offset+m.height {
		m.offset = m.cursor - m.height + 1
	}
}

// View renders the file tree.
func (m FileTreeModel) View() string {
	if len(m.nodes) == 0 {
		return lipgloss.NewStyle().
			Faint(true).
			Width(m.width).
			Render("No files")
	}

	var lines []string
	end := m.offset + m.height
	if end > len(m.nodes) {
		end = len(m.nodes)
	}

	for i := m.offset; i < end; i++ {
		node := m.nodes[i]
		indent := strings.Repeat("  ", node.Depth)

		// Check if this node is marked for cut
		isCutItem := m.clipboardMode == ClipboardCut && m.clipboardPath == node.Path

		var icon, name string
		if node.IsDir {
			if node.Expanded {
				icon = "v "
			} else {
				icon = "> "
			}
			if isCutItem {
				name = m.cutStyle.Render(node.Name)
			} else {
				name = m.dirStyle.Render(node.Name)
			}
		} else {
			icon = "  "
			if isCutItem {
				name = m.cutStyle.Render(node.Name)
			} else {
				name = m.fileStyle.Render(node.Name)
			}
		}

		text := indent + icon + name

		// Measure visible width roughly
		visLen := lipgloss.Width(text)
		if visLen > m.width {
			text = indent + icon + node.Name
			if len(text) > m.width-1 {
				text = text[:m.width-4] + "..."
			}
		}

		if i == m.cursor && m.focused {
			lines = append(lines, m.selectedStyle.Width(m.width).Render(indent+icon+node.Name))
		} else {
			padded := text + strings.Repeat(" ", max(0, m.width-lipgloss.Width(text)))
			lines = append(lines, padded)
		}
	}

	for len(lines) < m.height {
		lines = append(lines, strings.Repeat(" ", m.width))
	}

	return strings.Join(lines, "\n")
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}
