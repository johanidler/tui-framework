package styles

import "github.com/charmbracelet/lipgloss"

// Colors — dark theme with accent colors
var (
	// Base colors
	Background  = lipgloss.Color("#1a1b26")
	Surface     = lipgloss.Color("#24283b")
	SurfaceHL   = lipgloss.Color("#292e42")
	Border      = lipgloss.Color("#3b4261")
	BorderFocus = lipgloss.Color("#7aa2f7")
	Text        = lipgloss.Color("#c0caf5")
	TextDim     = lipgloss.Color("#565f89")
	Accent      = lipgloss.Color("#7aa2f7")
	AccentAlt   = lipgloss.Color("#bb9af7")
	Green       = lipgloss.Color("#9ece6a")
	Red         = lipgloss.Color("#f7768e")
	Yellow      = lipgloss.Color("#e0af68")
	Cyan        = lipgloss.Color("#7dcfff")
)

// Panel styles
var (
	PanelFocused = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(BorderFocus).
			Padding(0, 1)

	PanelBlurred = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(Border).
			Padding(0, 1)

	PanelTitle = lipgloss.NewStyle().
			Foreground(Accent).
			Bold(true).
			Padding(0, 1)

	PanelTitleActive = lipgloss.NewStyle().
				Foreground(lipgloss.Color("#1a1b26")).
				Background(Accent).
				Bold(true).
				Padding(0, 1)
)

// Status bar
var (
	StatusBar = lipgloss.NewStyle().
			Foreground(Text).
			Background(Surface).
			Padding(0, 1)

	StatusBarKey = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#1a1b26")).
			Background(Accent).
			Bold(true).
			Padding(0, 1)

	StatusBarVal = lipgloss.NewStyle().
			Foreground(Text).
			Background(SurfaceHL).
			Padding(0, 1)
)

// Help overlay
var (
	HelpOverlay = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(AccentAlt).
			Padding(1, 2).
			Background(Surface)

	HelpKey = lipgloss.NewStyle().
		Foreground(Accent).
		Bold(true).
		Width(12)

	HelpDesc = lipgloss.NewStyle().
			Foreground(Text)

	HelpTitle = lipgloss.NewStyle().
			Foreground(AccentAlt).
			Bold(true).
			MarginBottom(1)
)

// List item styles
var (
	ListItemNormal = lipgloss.NewStyle().
			Foreground(Text).
			Padding(0, 1)

	ListItemSelected = lipgloss.NewStyle().
				Foreground(Accent).
				Bold(true).
				Padding(0, 1)

	ListItemDim = lipgloss.NewStyle().
			Foreground(TextDim).
			Padding(0, 1)
)

// Detail view
var (
	DetailTitle = lipgloss.NewStyle().
			Foreground(Accent).
			Bold(true).
			MarginBottom(1)

	DetailLabel = lipgloss.NewStyle().
			Foreground(AccentAlt).
			Bold(true)

	DetailValue = lipgloss.NewStyle().
			Foreground(Text)

	DetailBody = lipgloss.NewStyle().
			Foreground(Text).
			MarginTop(1)

	Tag = lipgloss.NewStyle().
		Foreground(lipgloss.Color("#1a1b26")).
		Background(Cyan).
		Padding(0, 1)

	TagAlt = lipgloss.NewStyle().
		Foreground(lipgloss.Color("#1a1b26")).
		Background(Green).
		Padding(0, 1)
)
