package app

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"crustdown/internal/components/dialog"
	"crustdown/internal/components/editor"
	"crustdown/internal/components/footer"
	"crustdown/internal/components/navigation"
	"crustdown/internal/components/omnibox"
	"crustdown/internal/components/viewer"
	"crustdown/internal/data"
	"crustdown/internal/forge"
	"crustdown/internal/location"
	appstyle "crustdown/internal/style"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

const userAgent = "crustdown v0.1.0"
const navWidth = 44

// FocusTarget identifies which component has focus.
type FocusTarget int

const (
	FocusViewer FocusTarget = iota
	FocusOmnibox
	FocusNavigation
	FocusEditor
)

// Model is the root application model.
type Model struct {
	viewer     viewer.Model
	editor     editor.Model
	omnibox    omnibox.Model
	navigation navigation.Model
	footer     footer.Model
	config     data.Config
	theme      appstyle.Theme
	keys       KeyMap
	focus      FocusTarget
	editing    bool
	width      int
	height     int

	// Browsing history
	history *data.BrowsingHistory

	// Bookmarks
	bookmarks []data.Bookmark

	// Dialog overlay (nil pointer means no dialog)
	activeDialog *dialog.Model

	// Initial file to load on startup
	initialFile string

	// Whether we've done initial setup
	initialized bool
}

// New creates a new application model.
func New(initialFile string) Model {
	cfg := data.LoadConfig()

	// Auto-detect dark/light mode on first run
	if !data.ConfigExists() {
		cfg.DarkMode = appstyle.AutoDetectDarkMode()
		_ = data.SaveConfig(cfg)
	}

	theme := appstyle.ForConfig(cfg)

	home, _ := os.UserHomeDir()
	bookmarks := data.LoadBookmarks()

	m := Model{
		viewer:  viewer.New(cfg.DarkMode),
		editor:  editor.New(),
		omnibox: omnibox.New(theme.OmniboxStyle, theme.OmniboxFocusedStyle),
		navigation: navigation.New(
			home,
			cfg.MarkdownExtensions,
			theme.NavStyle,
			theme.NavTabActive,
			theme.NavTabInactive,
		),
		footer:      footer.New(theme.FooterKeyStyle, theme.FooterStyle),
		config:      cfg,
		theme:       theme,
		keys:        DefaultKeyMap(),
		focus:       FocusViewer,
		history:     data.LoadHistory(),
		bookmarks:   bookmarks,
		initialFile: initialFile,
	}
	m.navigation.SetBookmarks(bookmarks)
	return m
}

// Init returns the initial command.
func (m Model) Init() tea.Cmd {
	if m.initialFile != "" {
		if location.IsLikelyURL(m.initialFile) {
			loc, err := location.FromURL(m.initialFile)
			if err == nil {
				return loadRemoteContent(loc, true)
			}
		}
		loc := location.FromPath(m.initialFile)
		return loadLocalContent(loc, true)
	}
	return nil
}

func loadLocalContent(loc location.Location, remember bool) tea.Cmd {
	return func() tea.Msg {
		content, err := os.ReadFile(loc.Path)
		if err != nil {
			return ContentErrorMsg{Location: loc, Err: err}
		}
		return ContentLoadedMsg{Location: loc, Content: string(content), Remember: remember}
	}
}

func loadRemoteContent(loc location.Location, remember bool) tea.Cmd {
	return func() tea.Msg {
		req, err := http.NewRequest("GET", loc.URL.String(), nil)
		if err != nil {
			return ContentErrorMsg{Location: loc, Err: err}
		}
		req.Header.Set("User-Agent", userAgent)

		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			return ContentErrorMsg{Location: loc, Err: err}
		}
		defer resp.Body.Close()

		if resp.StatusCode != 200 {
			return ContentErrorMsg{Location: loc, Err: fmt.Errorf("HTTP %d %s", resp.StatusCode, resp.Status)}
		}

		ct := resp.Header.Get("Content-Type")
		if !isTextContent(ct) {
			return OpenInBrowserMsg{URL: loc.URL.String()}
		}

		body, err := io.ReadAll(resp.Body)
		if err != nil {
			return ContentErrorMsg{Location: loc, Err: err}
		}
		return ContentLoadedMsg{Location: loc, Content: string(body), Remember: remember}
	}
}

func isTextContent(ct string) bool {
	ct = strings.ToLower(ct)
	return strings.HasPrefix(ct, "text/plain") ||
		strings.HasPrefix(ct, "text/markdown") ||
		strings.HasPrefix(ct, "text/x-markdown") ||
		strings.HasPrefix(ct, "application/octet-stream") ||
		ct == ""
}

func saveHistory(h *data.BrowsingHistory) tea.Cmd {
	return func() tea.Msg {
		_ = data.SaveHistory(h)
		return nil
	}
}

func (m *Model) setFocus(target FocusTarget) {
	m.focus = target
	m.viewer.SetFocused(target == FocusViewer)
	m.omnibox.SetFocused(target == FocusOmnibox)
	m.navigation.SetFocused(target == FocusNavigation)
	if target != FocusEditor {
		m.editor.Blur()
	}

	switch target {
	case FocusViewer:
		m.footer.SetFocusContext(footer.FocusViewer)
	case FocusOmnibox:
		m.footer.SetFocusContext(footer.FocusOmnibox)
	case FocusNavigation:
		m.footer.SetFocusContext(footer.FocusNavigation)
	case FocusEditor:
		m.footer.SetFocusContext(footer.FocusEditor)
	}
}

func (m *Model) navigate(loc location.Location, remember bool) tea.Cmd {
	m.omnibox.SetValue(loc.String())
	if loc.IsLocal() {
		return loadLocalContent(loc, remember)
	}
	if loc.IsRemote() {
		return loadRemoteContent(loc, remember)
	}
	return nil
}

func (m *Model) showNavTab(tab navigation.Tab) {
	m.navigation.SetActiveTab(tab)
	if !m.navigation.Visible() {
		m.navigation.SetVisible(true)
	}
	m.setFocus(FocusNavigation)
}

func (m *Model) quit() (Model, tea.Cmd) {
	return *m, tea.Batch(saveHistory(m.history), tea.Quit)
}

func (m *Model) enterEditMode() tea.Cmd {
	m.editing = true
	m.editor.SetContent(m.viewer.RawSource())
	m.recalcLayout()
	m.setFocus(FocusEditor)
	return m.editor.Focus()
}

func (m *Model) exitEditMode() {
	m.editing = false
	m.editor.Blur()
	m.setFocus(FocusViewer)
}

func saveFile(path, content string) tea.Cmd {
	return func() tea.Msg {
		err := os.WriteFile(path, []byte(content), 0o644)
		if err != nil {
			return FileSaveErrorMsg{Err: err}
		}
		return FileSavedMsg{Path: path}
	}
}

// FilePastedMsg is sent after a successful paste operation.
type FilePastedMsg struct {
	Path  string
	IsCut bool
}

// FilePasteErrorMsg is sent when a paste operation fails.
type FilePasteErrorMsg struct {
	Err error
}

func (m *Model) pasteFile(srcPath, destDir string, isCut bool) tea.Cmd {
	return func() tea.Msg {
		srcName := filepath.Base(srcPath)
		destPath := filepath.Join(destDir, srcName)

		// Check if destination already exists
		if _, err := os.Stat(destPath); err == nil {
			// File exists, append a suffix
			ext := filepath.Ext(srcName)
			base := strings.TrimSuffix(srcName, ext)
			for i := 1; ; i++ {
				destPath = filepath.Join(destDir, fmt.Sprintf("%s_%d%s", base, i, ext))
				if _, err := os.Stat(destPath); os.IsNotExist(err) {
					break
				}
			}
		}

		if isCut {
			// Move operation
			if err := os.Rename(srcPath, destPath); err != nil {
				// Rename failed (possibly cross-device), try copy+delete
				if err := copyPath(srcPath, destPath); err != nil {
					return FilePasteErrorMsg{Err: err}
				}
				if err := os.RemoveAll(srcPath); err != nil {
					return FilePasteErrorMsg{Err: err}
				}
			}
		} else {
			// Copy operation
			if err := copyPath(srcPath, destPath); err != nil {
				return FilePasteErrorMsg{Err: err}
			}
		}

		return FilePastedMsg{Path: destPath, IsCut: isCut}
	}
}

// copyPath copies a file or directory recursively.
func copyPath(src, dst string) error {
	info, err := os.Stat(src)
	if err != nil {
		return err
	}

	if info.IsDir() {
		return copyDir(src, dst)
	}
	return copyFile(src, dst)
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()

	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer out.Close()

	if _, err := io.Copy(out, in); err != nil {
		return err
	}
	return out.Close()
}

func copyDir(src, dst string) error {
	if err := os.MkdirAll(dst, 0o755); err != nil {
		return err
	}

	entries, err := os.ReadDir(src)
	if err != nil {
		return err
	}

	for _, entry := range entries {
		srcPath := filepath.Join(src, entry.Name())
		dstPath := filepath.Join(dst, entry.Name())

		if entry.IsDir() {
			if err := copyDir(srcPath, dstPath); err != nil {
				return err
			}
		} else {
			if err := copyFile(srcPath, dstPath); err != nil {
				return err
			}
		}
	}
	return nil
}

// Update handles all messages.
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmds []tea.Cmd

	// If a dialog is active, route all input to it
	if m.activeDialog != nil {
		switch msg := msg.(type) {
		case tea.KeyMsg:
			d, cmd := m.activeDialog.Update(msg)
			m.activeDialog = &d
			return m, cmd
		case dialog.ResultMsg:
			m.activeDialog = nil
			return m.handleDialogResult(msg)
		}
		return m, nil
	}

	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.recalcLayout()
		if !m.initialized {
			m.initialized = true
			m.setFocus(FocusViewer)
		}
		return m, nil

	case tea.KeyMsg:
		// Global key bindings
		switch msg.String() {
		case "ctrl+q":
			return m.quit()
		case "ctrl+e":
			loc := m.viewer.Location()
			if m.editing {
				content := m.editor.Content()
				if m.editor.Modified() {
					m.viewer.SetContent(content, loc)
					m.navigation.SetHeadings(m.viewer.Headings())
				}
				m.exitEditMode()
				return m, nil
			}
			if loc.IsLocal() {
				return m, m.enterEditMode()
			}
			return m, nil
		case "f10":
			m.config.DarkMode = !m.config.DarkMode
			m.theme = appstyle.ForConfig(m.config)
			m.viewer.SetDarkMode(m.config.DarkMode)
			_ = data.SaveConfig(m.config)
			return m, nil
		case "f1":
			if m.editing {
				m.exitEditMode()
			}
			m.viewer.SetContent(helpDocument, location.Location{})
			m.setFocus(FocusViewer)
			return m, nil
		case "f2":
			if m.editing {
				m.exitEditMode()
			}
			m.viewer.SetContent(aboutDocument, location.Location{})
			m.setFocus(FocusViewer)
			return m, nil
		}

		// Navigation-related globals are disabled during editing.
		if !m.editing {
			switch msg.String() {
			case "ctrl+r":
				loc := m.viewer.Location()
				if !loc.IsZero() {
					return m, m.navigate(loc, false)
				}
				return m, nil
			case "ctrl+left":
				if loc, ok := m.history.Back(); ok {
					return m, m.navigate(loc, false)
				}
				return m, nil
			case "ctrl+right":
				if loc, ok := m.history.Forward(); ok {
					return m, m.navigate(loc, false)
				}
				return m, nil
			case "ctrl+n":
				m.navigation.Toggle()
				m.recalcLayout()
				if m.navigation.Visible() {
					m.setFocus(FocusNavigation)
				} else {
					m.setFocus(FocusViewer)
				}
				return m, nil
			case "ctrl+t":
				m.showNavTab(navigation.TabContents)
				m.recalcLayout()
				return m, nil
			case "ctrl+l":
				m.showNavTab(navigation.TabLocal)
				m.recalcLayout()
				return m, nil
			case "ctrl+b":
				m.showNavTab(navigation.TabBookmarks)
				m.recalcLayout()
				return m, nil
			case "ctrl+y":
				m.showNavTab(navigation.TabHistory)
				m.recalcLayout()
				return m, nil
			case "ctrl+d":
				loc := m.viewer.Location()
				if !loc.IsZero() {
					d := dialog.NewInput("Bookmark title:", loc.Name(), "add_bookmark",
						m.theme.DialogStyle, m.theme.DialogTitleStyle)
					d.SetSize(m.width, m.height)
					m.activeDialog = &d
				}
				return m, nil
			case "alt+l":
				m.viewer.EnterHintMode()
				return m, nil
			}
		}

		// Focus-specific handling
		switch m.focus {
		case FocusViewer:
			switch msg.String() {
			case "/", ":":
				m.setFocus(FocusOmnibox)
				m.omnibox.Clear()
				return m, nil
			case "q":
				return m.quit()
			case "esc":
				return m.quit()
			}
			var cmd tea.Cmd
			m.viewer, cmd = m.viewer.Update(msg)
			cmds = append(cmds, cmd)

		case FocusOmnibox:
			switch msg.String() {
			case "esc":
				if m.omnibox.Value() != "" {
					m.omnibox.Clear()
				} else {
					m.setFocus(FocusViewer)
				}
				return m, nil
			}
			var cmd tea.Cmd
			m.omnibox, cmd = m.omnibox.Update(msg)
			cmds = append(cmds, cmd)

		case FocusNavigation:
			switch msg.String() {
			case "esc":
				m.setFocus(FocusViewer)
				return m, nil
			case "/", ":":
				m.setFocus(FocusOmnibox)
				m.omnibox.Clear()
				return m, nil
			}
			var cmd tea.Cmd
			m.navigation, cmd = m.navigation.Update(msg)
			cmds = append(cmds, cmd)

		case FocusEditor:
			var cmd tea.Cmd
			m.editor, cmd = m.editor.Update(msg)
			cmds = append(cmds, cmd)
		}

	case omnibox.SubmitMsg:
		result := omnibox.ParseInput(msg.Value)
		m.setFocus(FocusViewer)
		if result != nil {
			return m, func() tea.Msg { return result }
		}
		return m, nil

	case omnibox.LocalViewMsg:
		loc := location.FromPath(msg.Path)
		return m, m.navigate(loc, true)

	case omnibox.RemoteViewMsg:
		loc, err := location.FromURL(msg.URL)
		if err != nil {
			return m, func() tea.Msg {
				return ContentErrorMsg{Err: fmt.Errorf("invalid URL: %s", msg.URL)}
			}
		}
		return m, m.navigate(loc, true)

	case omnibox.ToggleThemeMsg:
		m.config.DarkMode = !m.config.DarkMode
		m.theme = appstyle.ForConfig(m.config)
		m.viewer.SetDarkMode(m.config.DarkMode)
		_ = data.SaveConfig(m.config)
		m.setFocus(FocusViewer)
		return m, nil

	case omnibox.HelpMsg:
		m.viewer.SetContent(helpDocument, location.Location{})
		m.setFocus(FocusViewer)
		return m, nil

	case omnibox.AboutMsg:
		m.viewer.SetContent(aboutDocument, location.Location{})
		m.setFocus(FocusViewer)
		return m, nil

	case omnibox.ShowTabMsg:
		switch msg.Tab {
		case "contents":
			m.showNavTab(navigation.TabContents)
		case "local":
			m.showNavTab(navigation.TabLocal)
		case "bookmarks":
			m.showNavTab(navigation.TabBookmarks)
		case "history":
			m.showNavTab(navigation.TabHistory)
		}
		m.recalcLayout()
		return m, nil

	case omnibox.LocalChdirMsg:
		m.navigation.SetFileRoot(msg.Path)
		m.showNavTab(navigation.TabLocal)
		m.recalcLayout()
		return m, nil

	case omnibox.ForgeMsg:
		f, o, r, b, fi := msg.Forge, msg.Owner, msg.Repo, msg.Branch, msg.File
		return m, func() tea.Msg {
			return forge.ResolveURL(f, o, r, b, fi)()
		}

	case forge.ResolveMsg:
		return m, m.navigate(msg.Location, true)

	case forge.ResolveFailedMsg:
		errContent := fmt.Sprintf("# Not Found\n\nCould not find a README for **%s/%s** on %s.",
			msg.Owner, msg.Repo, msg.Forge)
		m.viewer.SetContent(errContent, location.Location{})
		return m, nil

	case omnibox.QuitMsg:
		return m.quit()

	case navigation.TOCSelectMsg:
		// Scroll viewer to heading (by searching rendered lines)
		m.viewer.ScrollToHeading(msg.HeadingID)
		m.setFocus(FocusViewer)
		return m, nil

	case navigation.FileSelectMsg:
		loc := location.FromPath(msg.Path)
		m.setFocus(FocusViewer)
		return m, m.navigate(loc, true)

	case ContentLoadedMsg:
		m.viewer.SetContent(msg.Content, msg.Location)
		m.omnibox.SetValue(msg.Location.String())
		m.setFocus(FocusViewer)
		if msg.Remember {
			m.history.Remember(msg.Location)
		}
		// Update TOC and history pane
		m.navigation.SetHeadings(m.viewer.Headings())
		m.navigation.SetHistory(m.history.Locations())
		return m, nil

	case ContentErrorMsg:
		errContent := fmt.Sprintf("# Error\n\nFailed to load `%s`:\n\n```\n%v\n```", msg.Location, msg.Err)
		m.viewer.SetContent(errContent, msg.Location)
		return m, nil

	case viewer.LinkFollowedMsg:
		return m.handleLink(msg.URL)

	case NavigateMsg:
		return m, m.navigate(msg.Location, msg.Remember)

	case navigation.HistorySelectMsg:
		m.setFocus(FocusViewer)
		return m, m.navigate(msg.Location, true)

	case navigation.HistoryDeleteMsg:
		d := dialog.NewConfirm("Delete History Entry",
			"Delete this history entry?",
			fmt.Sprintf("delete_history:%d", msg.Index),
			m.theme.DialogStyle, m.theme.DialogTitleStyle)
		d.SetSize(m.width, m.height)
		m.activeDialog = &d
		return m, nil

	case navigation.HistoryClearMsg:
		d := dialog.NewConfirm("Clear History",
			"Clear all history entries?",
			"clear_history",
			m.theme.DialogStyle, m.theme.DialogTitleStyle)
		d.SetSize(m.width, m.height)
		m.activeDialog = &d
		return m, nil

	case navigation.BookmarkSelectMsg:
		m.setFocus(FocusViewer)
		return m, m.navigate(msg.Location, true)

	case navigation.BookmarkDeleteMsg:
		d := dialog.NewConfirm("Delete Bookmark",
			fmt.Sprintf("Delete '%s'?", msg.Title),
			fmt.Sprintf("delete_bookmark:%d", msg.Index),
			m.theme.DialogStyle, m.theme.DialogTitleStyle)
		d.SetSize(m.width, m.height)
		m.activeDialog = &d
		return m, nil

	case navigation.BookmarkRenameMsg:
		d := dialog.NewInput("New title:", msg.OldTitle,
			fmt.Sprintf("rename_bookmark:%d", msg.Index),
			m.theme.DialogStyle, m.theme.DialogTitleStyle)
		d.SetSize(m.width, m.height)
		m.activeDialog = &d
		return m, nil

	case navigation.FileNewRequestMsg:
		d := dialog.NewInput("New file name:", "",
			fmt.Sprintf("new_file:%s", msg.Dir),
			m.theme.DialogStyle, m.theme.DialogTitleStyle)
		d.SetSize(m.width, m.height)
		m.activeDialog = &d
		return m, nil

	case navigation.FolderNewRequestMsg:
		d := dialog.NewInput("New folder name:", "",
			fmt.Sprintf("new_folder:%s", msg.Dir),
			m.theme.DialogStyle, m.theme.DialogTitleStyle)
		d.SetSize(m.width, m.height)
		m.activeDialog = &d
		return m, nil

	case navigation.FileDeleteRequestMsg:
		itemType := "file"
		if msg.IsDir {
			itemType = "folder"
		}
		d := dialog.NewConfirm("Delete "+itemType,
			fmt.Sprintf("Delete '%s'?", msg.Name),
			fmt.Sprintf("delete_path:%s", msg.Path),
			m.theme.DialogStyle, m.theme.DialogTitleStyle)
		d.SetSize(m.width, m.height)
		m.activeDialog = &d
		return m, nil

	case navigation.FileRenameRequestMsg:
		d := dialog.NewInput("Rename to:", msg.OldName,
			fmt.Sprintf("rename_path:%s", msg.Path),
			m.theme.DialogStyle, m.theme.DialogTitleStyle)
		d.SetSize(m.width, m.height)
		m.activeDialog = &d
		return m, nil

	case navigation.FilePasteRequestMsg:
		return m, m.pasteFile(msg.SourcePath, msg.DestDir, msg.IsCut)

	case editor.SaveRequestMsg:
		loc := m.viewer.Location()
		if loc.IsLocal() {
			return m, saveFile(loc.Path, msg.Content)
		}
		return m, nil

	case editor.ExitEditMsg:
		if msg.Modified {
			loc := m.viewer.Location()
			m.viewer.SetContent(msg.Content, loc)
			m.navigation.SetHeadings(m.viewer.Headings())
		}
		m.exitEditMode()
		return m, nil

	case FileSavedMsg:
		m.viewer.SetContent(m.editor.Content(), m.viewer.Location())
		m.editor.MarkSaved()
		m.navigation.SetHeadings(m.viewer.Headings())
		return m, nil

	case FileSaveErrorMsg:
		d := dialog.NewConfirm("Save Failed", msg.Err.Error(), "save_error",
			m.theme.DialogStyle, m.theme.DialogTitleStyle)
		d.SetSize(m.width, m.height)
		m.activeDialog = &d
		return m, nil

	case dialog.ResultMsg:
		m.activeDialog = nil
		return m.handleDialogResult(msg)

	case FilePastedMsg:
		if msg.IsCut {
			m.navigation.ClearFileTreeClipboard()
		}
		m.navigation.RefreshFileTree()
		return m, nil

	case FilePasteErrorMsg:
		d := dialog.NewError("Paste Failed", msg.Err.Error(),
			m.theme.DialogStyle, m.theme.DialogTitleStyle, lipgloss.Color("196"))
		d.SetSize(m.width, m.height)
		m.activeDialog = &d
		return m, nil
	}

	return m, tea.Batch(cmds...)
}

func (m Model) handleLink(href string) (Model, tea.Cmd) {
	// Anchor link (#section)
	if strings.HasPrefix(href, "#") {
		m.viewer.ScrollToHeading(href[1:])
		return m, nil
	}

	// Absolute URL
	if location.IsLikelyURL(href) {
		loc, err := location.FromURL(href)
		if err == nil {
			return m, m.navigate(loc, true)
		}
		return m, nil
	}

	// Relative path - resolve against current location
	currentLoc := m.viewer.Location()
	if currentLoc.IsLocal() {
		resolved := currentLoc.Dir() + "/" + href
		if _, err := os.Stat(resolved); err == nil {
			loc := location.FromPath(resolved)
			return m, m.navigate(loc, true)
		}
	}

	// Absolute local path
	if _, err := os.Stat(href); err == nil {
		loc := location.FromPath(href)
		return m, m.navigate(loc, true)
	}

	return m, nil
}

func (m Model) handleDialogResult(msg dialog.ResultMsg) (Model, tea.Cmd) {
	if !msg.Confirmed {
		return m, nil
	}

	tag := msg.Tag

	switch {
	case tag == "add_bookmark":
		loc := m.viewer.Location()
		if !loc.IsZero() && msg.Value != "" {
			m.bookmarks = append(m.bookmarks, data.Bookmark{Title: msg.Value, Location: loc})
			data.SortBookmarks(m.bookmarks)
			m.navigation.SetBookmarks(m.bookmarks)
			_ = data.SaveBookmarks(m.bookmarks)
		}

	case strings.HasPrefix(tag, "delete_bookmark:"):
		var idx int
		fmt.Sscanf(tag, "delete_bookmark:%d", &idx)
		if idx >= 0 && idx < len(m.bookmarks) {
			m.bookmarks = append(m.bookmarks[:idx], m.bookmarks[idx+1:]...)
			m.navigation.SetBookmarks(m.bookmarks)
			_ = data.SaveBookmarks(m.bookmarks)
		}

	case strings.HasPrefix(tag, "rename_bookmark:"):
		var idx int
		fmt.Sscanf(tag, "rename_bookmark:%d", &idx)
		if idx >= 0 && idx < len(m.bookmarks) && msg.Value != "" {
			m.bookmarks[idx].Title = msg.Value
			data.SortBookmarks(m.bookmarks)
			m.navigation.SetBookmarks(m.bookmarks)
			_ = data.SaveBookmarks(m.bookmarks)
		}

	case strings.HasPrefix(tag, "delete_history:"):
		var idx int
		fmt.Sscanf(tag, "delete_history:%d", &idx)
		m.history.Delete(idx)
		m.navigation.SetHistory(m.history.Locations())

	case tag == "clear_history":
		m.history.Clear()
		m.navigation.SetHistory(m.history.Locations())

	case strings.HasPrefix(tag, "new_file:"):
		dir := strings.TrimPrefix(tag, "new_file:")
		name := msg.Value
		if !strings.HasSuffix(strings.ToLower(name), ".md") {
			name = name + ".md"
		}
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, []byte("# "+strings.TrimSuffix(msg.Value, ".md")+"\n\n"), 0o644); err != nil {
			d := dialog.NewError("Error", err.Error(),
				m.theme.DialogStyle, m.theme.DialogTitleStyle, lipgloss.Color("196"))
			d.SetSize(m.width, m.height)
			m.activeDialog = &d
			return m, nil
		}
		m.navigation.RefreshFileTree()
		// Open the new file
		loc := location.FromPath(path)
		return m, m.navigate(loc, true)

	case strings.HasPrefix(tag, "new_folder:"):
		dir := strings.TrimPrefix(tag, "new_folder:")
		path := filepath.Join(dir, msg.Value)
		if err := os.MkdirAll(path, 0o755); err != nil {
			d := dialog.NewError("Error", err.Error(),
				m.theme.DialogStyle, m.theme.DialogTitleStyle, lipgloss.Color("196"))
			d.SetSize(m.width, m.height)
			m.activeDialog = &d
			return m, nil
		}
		m.navigation.RefreshFileTree()

	case strings.HasPrefix(tag, "delete_path:"):
		path := strings.TrimPrefix(tag, "delete_path:")
		if err := os.RemoveAll(path); err != nil {
			d := dialog.NewError("Error", err.Error(),
				m.theme.DialogStyle, m.theme.DialogTitleStyle, lipgloss.Color("196"))
			d.SetSize(m.width, m.height)
			m.activeDialog = &d
			return m, nil
		}
		m.navigation.RefreshFileTree()

	case strings.HasPrefix(tag, "rename_path:"):
		oldPath := strings.TrimPrefix(tag, "rename_path:")
		dir := filepath.Dir(oldPath)
		newPath := filepath.Join(dir, msg.Value)
		if err := os.Rename(oldPath, newPath); err != nil {
			d := dialog.NewError("Error", err.Error(),
				m.theme.DialogStyle, m.theme.DialogTitleStyle, lipgloss.Color("196"))
			d.SetSize(m.width, m.height)
			m.activeDialog = &d
			return m, nil
		}
		m.navigation.RefreshFileTree()
	}

	return m, nil
}

func (m *Model) recalcLayout() {
	omniboxHeight := 3
	footerHeight := 1
	bodyHeight := m.height - omniboxHeight - footerHeight

	viewerWidth := m.width
	if m.navigation.Visible() {
		m.navigation.SetSize(navWidth, bodyHeight)
		viewerWidth = m.width - navWidth
	}
	m.viewer.SetSize(viewerWidth, bodyHeight)
	m.editor.SetSize(viewerWidth, bodyHeight)
	m.omnibox.SetWidth(m.width)
	m.footer.SetWidth(m.width)
}

// View renders the full application.
func (m Model) View() string {
	if !m.initialized {
		return "Starting crustdown..."
	}

	omniboxView := m.omnibox.View()
	footerView := m.footer.View()

	var mainView string
	if m.editing {
		mainView = m.editor.View()
	} else {
		mainView = m.viewer.View()
	}

	var bodyView string
	if m.navigation.Visible() {
		navView := m.navigation.View()
		if m.config.NavigationLeft {
			bodyView = lipgloss.JoinHorizontal(lipgloss.Top, navView, mainView)
		} else {
			bodyView = lipgloss.JoinHorizontal(lipgloss.Top, mainView, navView)
		}
	} else {
		bodyView = mainView
	}

	result := omniboxView + "\n" + bodyView + "\n" + footerView

	if m.activeDialog != nil {
		result = m.activeDialog.Overlay(result, m.width, m.height)
	}

	return result
}
