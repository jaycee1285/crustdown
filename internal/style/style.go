package style

import (
	"os"

	"crustdown/internal/data"

	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"
)

// TerminalColors holds colors queried from the terminal.
type TerminalColors struct {
	Foreground lipgloss.Color
	Background lipgloss.Color
	Cursor     lipgloss.Color // used as accent
	Red        lipgloss.Color // ANSI color 1, for errors/strikethrough
	IsDark     bool
}

// QueryTerminalColors queries the terminal for its color scheme.
func QueryTerminalColors() TerminalColors {
	output := termenv.NewOutput(os.Stdout)

	tc := TerminalColors{
		Foreground: lipgloss.Color("252"),   // fallback
		Background: lipgloss.Color("235"),   // fallback
		Cursor:     lipgloss.Color("63"),    // fallback (purple)
		Red:        lipgloss.Color("196"),   // fallback
		IsDark:     true,
	}

	// Query background first to determine dark/light
	if bg := output.BackgroundColor(); bg != nil {
		tc.Background = lipgloss.Color(colorToHex(bg))
		tc.IsDark = output.HasDarkBackground()
	}

	// Query foreground
	if fg := output.ForegroundColor(); fg != nil {
		tc.Foreground = lipgloss.Color(colorToHex(fg))
	}

	// Query cursor color (OSC 12) - termenv doesn't expose this directly,
	// so we'll use a prominent palette color as accent instead.
	// ANSI color 4 (blue) or 5 (magenta) often works well as accent.
	// For now, we'll use the terminal's reported "bright blue" feel via color 12
	// Actually, let's just derive from fg - a slightly different shade works
	tc.Cursor = lipgloss.Color("63") // Keep as accent for now

	// ANSI red for errors
	tc.Red = lipgloss.Color("1") // ANSI red adapts to terminal theme

	return tc
}

func colorToHex(c termenv.Color) string {
	if c == nil {
		return ""
	}
	// RGBColor is a string type representing "#RRGGBB"
	if rgb, ok := c.(termenv.RGBColor); ok {
		return string(rgb)
	}
	// Fallback
	return ""
}

// Cached terminal colors (queried once at startup)
var termColors = QueryTerminalColors()

// GetTerminalColors returns the cached terminal colors.
func GetTerminalColors() TerminalColors {
	return termColors
}

// Theme holds all application styles.
type Theme struct {
	DarkMode bool

	// Viewer
	ViewerStyle lipgloss.Style

	// Omnibox
	OmniboxStyle        lipgloss.Style
	OmniboxFocusedStyle lipgloss.Style

	// Navigation
	NavStyle       lipgloss.Style
	NavTabActive   lipgloss.Style
	NavTabInactive lipgloss.Style

	// Footer
	FooterStyle    lipgloss.Style
	FooterKeyStyle lipgloss.Style

	// Dialog
	DialogStyle      lipgloss.Style
	DialogTitleStyle lipgloss.Style
	ErrorBorderColor lipgloss.Color

	// Link hints
	LinkHintStyle lipgloss.Style

	// Glamour style name
	GlamourStyle string
}

// DarkTheme returns the dark theme.
func DarkTheme() Theme {
	return Theme{
		DarkMode: true,

		ViewerStyle: lipgloss.NewStyle(),

		OmniboxStyle: lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("240")).
			Padding(0, 1),
		OmniboxFocusedStyle: lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("63")).
			Padding(0, 1),

		NavStyle: lipgloss.NewStyle().
			BorderRight(true).
			BorderStyle(lipgloss.NormalBorder()).
			BorderForeground(lipgloss.Color("240")),
		NavTabActive: lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("63")),
		NavTabInactive: lipgloss.NewStyle().
			Foreground(lipgloss.Color("240")),

		FooterStyle: lipgloss.NewStyle().
			Foreground(lipgloss.Color("240")),
		FooterKeyStyle: lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("63")),

		DialogStyle: lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("63")).
			Padding(1, 2).
			Background(lipgloss.Color("235")),
		DialogTitleStyle: lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("63")),
		ErrorBorderColor: lipgloss.Color("196"),

		LinkHintStyle: lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("230")).
			Background(lipgloss.Color("63")),

		GlamourStyle: "dark",
	}
}

// LightTheme returns the light theme.
func LightTheme() Theme {
	return Theme{
		DarkMode: false,

		ViewerStyle: lipgloss.NewStyle(),

		OmniboxStyle: lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("250")).
			Padding(0, 1),
		OmniboxFocusedStyle: lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("63")).
			Padding(0, 1),

		NavStyle: lipgloss.NewStyle().
			BorderRight(true).
			BorderStyle(lipgloss.NormalBorder()).
			BorderForeground(lipgloss.Color("250")),
		NavTabActive: lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("63")),
		NavTabInactive: lipgloss.NewStyle().
			Foreground(lipgloss.Color("250")),

		FooterStyle: lipgloss.NewStyle().
			Foreground(lipgloss.Color("250")),
		FooterKeyStyle: lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("63")),

		DialogStyle: lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("63")).
			Padding(1, 2).
			Background(lipgloss.Color("255")),
		DialogTitleStyle: lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("63")),
		ErrorBorderColor: lipgloss.Color("196"),

		LinkHintStyle: lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("230")).
			Background(lipgloss.Color("63")),

		GlamourStyle: "light",
	}
}

// ForConfig returns the theme matching the config.
// Uses terminal-queried colors where appropriate.
func ForConfig(cfg data.Config) Theme {
	tc := termColors

	var theme Theme
	if cfg.DarkMode {
		theme = DarkTheme()
	} else {
		theme = LightTheme()
	}

	// Override with terminal colors
	theme.ErrorBorderColor = tc.Red

	return theme
}

// AutoDetectDarkMode returns true if the terminal has a dark background.
func AutoDetectDarkMode() bool {
	return termColors.IsDark
}
