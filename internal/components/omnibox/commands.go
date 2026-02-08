package omnibox

import (
	"os"
	"path/filepath"
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"crustdown/internal/location"
)

// Command messages emitted by the omnibox.

// LocalViewMsg requests viewing a local file.
type LocalViewMsg struct {
	Path string
}

// RemoteViewMsg requests viewing a remote URL.
type RemoteViewMsg struct {
	URL string
}

// LocalChdirMsg requests changing the file browser directory.
type LocalChdirMsg struct {
	Path string
}

// ShowTabMsg requests showing a specific navigation tab.
type ShowTabMsg struct {
	Tab string // "contents", "local", "bookmarks", "history"
}

// QuitMsg requests quitting the application.
type QuitMsg struct{}

// HelpMsg requests showing help.
type HelpMsg struct{}

// AboutMsg requests showing about.
type AboutMsg struct{}

// ForgeMsg requests loading from a git forge.
type ForgeMsg struct {
	Forge  string // "github", "gitlab", "bitbucket", "codeberg"
	Owner  string
	Repo   string
	Branch string // empty means try main/master
	File   string // empty means README.md
}

// ToggleThemeMsg requests toggling the theme.
type ToggleThemeMsg struct{}

// Aliases maps short command names to full names.
var aliases = map[string]string{
	"a":   "about",
	"b":   "bookmarks",
	"bm":  "bookmarks",
	"bb":  "bitbucket",
	"c":   "contents",
	"cb":  "codeberg",
	"cd":  "chdir",
	"cl":  "changelog",
	"gh":  "github",
	"gl":  "gitlab",
	"h":   "history",
	"l":   "local",
	"toc": "contents",
	"q":   "quit",
	"?":   "help",
	"t":   "theme",
}

// ParseInput interprets omnibox input and returns the appropriate message.
func ParseInput(input string) tea.Msg {
	input = strings.TrimSpace(input)
	if input == "" {
		return nil
	}

	// Check if it looks like a URL
	if location.IsLikelyURL(input) {
		return RemoteViewMsg{URL: input}
	}

	// Check if it's a local path
	expanded := expandHome(input)
	if info, err := os.Stat(expanded); err == nil {
		if info.IsDir() {
			return LocalChdirMsg{Path: expanded}
		}
		return LocalViewMsg{Path: expanded}
	}

	// Check if it's a command
	cmd, args := splitCommand(input)
	if resolved, ok := aliases[cmd]; ok {
		cmd = resolved
	}

	switch cmd {
	case "quit":
		return QuitMsg{}
	case "help":
		return HelpMsg{}
	case "about":
		return AboutMsg{}
	case "theme", "dark", "light":
		return ToggleThemeMsg{}
	case "contents":
		return ShowTabMsg{Tab: "contents"}
	case "local":
		return ShowTabMsg{Tab: "local"}
	case "bookmarks":
		return ShowTabMsg{Tab: "bookmarks"}
	case "history":
		return ShowTabMsg{Tab: "history"}
	case "chdir":
		if args != "" {
			expanded := expandHome(args)
			return LocalChdirMsg{Path: expanded}
		}
		return LocalChdirMsg{Path: homeDir()}
	case "github":
		return parseForgeCommand("github", args)
	case "gitlab":
		return parseForgeCommand("gitlab", args)
	case "bitbucket":
		return parseForgeCommand("bitbucket", args)
	case "codeberg":
		return parseForgeCommand("codeberg", args)
	case "changelog":
		return ForgeMsg{
			Forge: "github",
			Owner: "textualize",
			Repo:  "frogmouth",
			File:  "ChangeLog.md",
		}
	}

	// Fallback: try as local file path (will error if nonexistent)
	return LocalViewMsg{Path: expanded}
}

// splitCommand splits "command args" into ("command", "args").
func splitCommand(input string) (string, string) {
	parts := strings.SplitN(input, " ", 2)
	cmd := strings.ToLower(parts[0])
	args := ""
	if len(parts) > 1 {
		args = strings.TrimSpace(parts[1])
	}
	return cmd, args
}

// parseForgeCommand parses "owner/repo[:branch] [file]" into a ForgeMsg.
func parseForgeCommand(forge, args string) tea.Msg {
	if args == "" {
		return nil
	}

	// Normalize: replace first space-separated owner repo with owner/repo
	parts := strings.Fields(args)
	var ownerRepo, file string

	if len(parts) >= 2 && !strings.Contains(parts[0], "/") {
		// "owner repo [file]" -> treat as "owner/repo [file]"
		ownerRepo = parts[0] + "/" + parts[1]
		if len(parts) >= 3 {
			file = parts[2]
		}
	} else {
		ownerRepo = parts[0]
		if len(parts) >= 2 {
			file = parts[1]
		}
	}

	// Split owner/repo[:branch]
	var owner, repo, branch string
	slashIdx := strings.Index(ownerRepo, "/")
	if slashIdx < 0 {
		return nil
	}
	owner = ownerRepo[:slashIdx]
	rest := ownerRepo[slashIdx+1:]

	if colonIdx := strings.Index(rest, ":"); colonIdx >= 0 {
		repo = rest[:colonIdx]
		branch = rest[colonIdx+1:]
	} else {
		repo = rest
	}

	return ForgeMsg{
		Forge:  forge,
		Owner:  owner,
		Repo:   repo,
		Branch: branch,
		File:   file,
	}
}

func expandHome(path string) string {
	if strings.HasPrefix(path, "~/") {
		return filepath.Join(homeDir(), path[2:])
	}
	abs, err := filepath.Abs(path)
	if err != nil {
		return path
	}
	return abs
}

func homeDir() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return "/"
	}
	return home
}
