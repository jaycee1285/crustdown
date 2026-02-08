package app

const helpDocument = `# Crustdown Help

## Navigation

| Key | Action |
|-----|--------|
| ` + "`/`" + ` or ` + "`:`" + ` | Focus omnibox |
| ` + "`Escape`" + ` | Back to viewer / clear omnibox / quit |
| ` + "`Ctrl+N`" + ` | Toggle navigation sidebar |
| ` + "`Ctrl+T`" + ` | Show table of contents |
| ` + "`Ctrl+L`" + ` | Show local files |
| ` + "`Ctrl+B`" + ` | Show bookmarks |
| ` + "`Ctrl+Y`" + ` | Show history |
| ` + "`Ctrl+Left`" + ` | Go backward in history |
| ` + "`Ctrl+Right`" + ` | Go forward in history |

## Viewer

| Key | Action |
|-----|--------|
| ` + "`w`" + ` / ` + "`k`" + ` | Scroll up |
| ` + "`s`" + ` / ` + "`j`" + ` | Scroll down |
| ` + "`Space`" + ` | Page down |
| ` + "`b`" + ` | Page up |
| ` + "`Alt+L`" + ` | Link hint mode |

## Editor

| Key | Action |
|-----|--------|
| ` + "`Ctrl+E`" + ` | Toggle edit mode (local files only) |
| ` + "`Ctrl+S`" + ` | Save file |
| ` + "`Ctrl+C`" + ` | Copy current line |
| ` + "`Ctrl+X`" + ` | Cut current line |
| ` + "`Ctrl+V`" + ` | Paste from clipboard |
| ` + "`Escape`" + ` | Exit editor |

## General

| Key | Action |
|-----|--------|
| ` + "`Ctrl+D`" + ` | Bookmark current document |
| ` + "`Ctrl+R`" + ` | Reload current document |
| ` + "`F1`" + ` | This help |
| ` + "`F2`" + ` | About |
| ` + "`F10`" + ` | Toggle dark/light theme |
| ` + "`Ctrl+Q`" + ` | Quit |

## Navigation Sidebar

| Key | Action |
|-----|--------|
| ` + "`,`" + ` / ` + "`Shift+Left`" + ` | Previous tab |
| ` + "`.`" + ` / ` + "`Shift+Right`" + ` | Next tab |
| ` + "`Enter`" + ` | Select item / toggle directory |
| ` + "`Delete`" + ` / ` + "`x`" + ` | Delete bookmark or history entry |
| ` + "`r`" + ` | Rename bookmark |
| ` + "`Backspace`" + ` | Clear all history |

## File Browser (Local Tab)

| Key | Action |
|-----|--------|
| ` + "`n`" + ` | Create new markdown file |
| ` + "`N`" + ` | Create new folder |
| ` + "`r`" + ` | Rename file or folder |
| ` + "`c`" + ` / ` + "`y`" + ` | Copy |
| ` + "`x`" + ` | Cut |
| ` + "`p`" + ` | Paste |
| ` + "`d`" + ` | Delete file or folder |

## Omnibox Commands

| Command | Aliases | Description |
|---------|---------|-------------|
| ` + "`help`" + ` | ` + "`?`" + ` | Show this help |
| ` + "`about`" + ` | ` + "`a`" + ` | Show about |
| ` + "`quit`" + ` | ` + "`q`" + ` | Quit |
| ` + "`contents`" + ` | ` + "`c`" + `, ` + "`toc`" + ` | Show table of contents |
| ` + "`local`" + ` | ` + "`l`" + ` | Show local files |
| ` + "`bookmarks`" + ` | ` + "`b`" + `, ` + "`bm`" + ` | Show bookmarks |
| ` + "`history`" + ` | ` + "`h`" + ` | Show history |
| ` + "`theme`" + ` | ` + "`t`" + `, ` + "`dark`" + `, ` + "`light`" + ` | Toggle dark/light theme |
| ` + "`chdir`" + ` | ` + "`cd`" + ` | Change file browser directory |
| ` + "`github`" + ` | ` + "`gh`" + ` | View GitHub repo README |
| ` + "`gitlab`" + ` | ` + "`gl`" + ` | View GitLab repo README |
| ` + "`bitbucket`" + ` | ` + "`bb`" + ` | View Bitbucket repo README |
| ` + "`codeberg`" + ` | ` + "`cb`" + ` | View Codeberg repo README |

## Git Forge Syntax

- ` + "`gh owner/repo`" + ` — view README.md (tries main, then master)
- ` + "`gh owner/repo file.md`" + ` — view specific file
- ` + "`gh owner/repo:branch file.md`" + ` — view specific branch and file

## Link Hint Mode

Press ` + "`Alt+L`" + ` to activate link hints. Two-character labels appear next to each
link. Type the label to navigate to that link. Press ` + "`Escape`" + ` to cancel.
`

const aboutDocument = `# Crustdown

**Version:** 0.1.0

A terminal markdown browser built with Go and the Charm stack.

Inspired by [Frogmouth](https://github.com/Textualize/frogmouth) by Textualize.

## Built With

- [Bubble Tea](https://github.com/charmbracelet/bubbletea) — TUI framework
- [Glamour](https://github.com/charmbracelet/glamour) — Markdown rendering
- [Lip Gloss](https://github.com/charmbracelet/lipgloss) — Styling
- [Goldmark](https://github.com/yuin/goldmark) — Markdown parsing

Press ` + "`Escape`" + ` to return to the viewer.
`
