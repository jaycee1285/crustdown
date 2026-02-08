package app

import (
	"crustdown/internal/components/viewer"
	"crustdown/internal/location"
)

// NavigateMsg requests navigation to a location.
type NavigateMsg struct {
	Location location.Location
	Remember bool
}

// ContentLoadedMsg is returned when content has been fetched successfully.
type ContentLoadedMsg struct {
	Location location.Location
	Content  string
	Remember bool
}

// ContentErrorMsg is returned when content fetching fails.
type ContentErrorMsg struct {
	Location location.Location
	Err      error
}

// OpenInBrowserMsg requests opening a URL in the system browser.
type OpenInBrowserMsg struct {
	URL string
}

// TOCUpdatedMsg carries extracted headings.
type TOCUpdatedMsg struct {
	Headings []viewer.Heading
}

// ToggleThemeMsg toggles dark/light mode.
type ToggleThemeMsg struct{}

// ReloadMsg reloads the current document.
type ReloadMsg struct{}

// FocusOmniboxMsg tells root to focus the omnibox.
type FocusOmniboxMsg struct{}

// FocusViewerMsg tells root to focus the viewer.
type FocusViewerMsg struct{}

// ToggleNavigationMsg toggles the sidebar.
type ToggleNavigationMsg struct{}

// ShowNavigationTabMsg switches to a specific nav tab.
type ShowNavigationTabMsg struct {
	Tab int
}

// FileSavedMsg is sent after successfully saving a file.
type FileSavedMsg struct {
	Path string
}

// FileSaveErrorMsg is sent when file saving fails.
type FileSaveErrorMsg struct {
	Err error
}
