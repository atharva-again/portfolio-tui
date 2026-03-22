package styles

import (
	"image/color"
	lipgloss "charm.land/lipgloss/v2"
	"charm.land/lipgloss/v2/compat"
)

var (
	ColorForeground = compat.AdaptiveColor{Light: lipgloss.Color("#252535"), Dark: lipgloss.Color("#F8F8F2")}
	ColorBackground = compat.AdaptiveColor{Light: lipgloss.Color("#F8F8F2"), Dark: lipgloss.Color("#0D0D0D")}
	ColorSurface    = compat.AdaptiveColor{Light: lipgloss.Color("#EEEEEE"), Dark: lipgloss.Color("#1A1A2E")}
	ColorBorder     = compat.AdaptiveColor{Light: lipgloss.Color("#BDC3C7"), Dark: lipgloss.Color("#44475A")}
	ColorPurple     = compat.AdaptiveColor{Light: lipgloss.Color("#7D56F4"), Dark: lipgloss.Color("#BD93F9")}
	ColorMuted      = compat.AdaptiveColor{Light: lipgloss.Color("#6272A4"), Dark: lipgloss.Color("#6272A4")}
	ColorSuccess    = compat.AdaptiveColor{Light: lipgloss.Color("#27AE60"), Dark: lipgloss.Color("#50FA7B")}
	ColorWarning    = compat.AdaptiveColor{Light: lipgloss.Color("#E67E22"), Dark: lipgloss.Color("#F1FA8C")}
	ColorInfo       = compat.AdaptiveColor{Light: lipgloss.Color("#2980B9"), Dark: lipgloss.Color("#8BE9FD")}
	ColorError      = compat.AdaptiveColor{Light: lipgloss.Color("#D73737"), Dark: lipgloss.Color("#FF5555")}
	ColorDim        = compat.AdaptiveColor{Light: lipgloss.Color("#95A5A6"), Dark: lipgloss.Color("#3D3D5C")}
)

type Theme struct {
	App         lipgloss.Style
	Title       lipgloss.Style
	Body        lipgloss.Style
	Muted       lipgloss.Style
	Selected    lipgloss.Style
	Border      lipgloss.Style
	BorderLeft  lipgloss.Style
	Badge       lipgloss.Style
	BadgeGreen  lipgloss.Style
	BadgeYellow lipgloss.Style
	BadgeRed    lipgloss.Style
	Section     lipgloss.Style
	Link        lipgloss.Style
	Footer      lipgloss.Style
	Box         lipgloss.Style
	ActiveBox   lipgloss.Style
	SkillBarFilled lipgloss.Style
	SkillBarEmpty  lipgloss.Style
	Art            lipgloss.Style
}

func c(isDark bool, color compat.AdaptiveColor) color.Color {
	return lipgloss.LightDark(isDark)(color.Light, color.Dark)
}

func DefaultTheme() Theme {
	return NewTheme(true)
}

func NewTheme(isDark bool) Theme {
	return Theme{
		App: lipgloss.NewStyle().
			Foreground(c(isDark, ColorForeground)),

		Title: lipgloss.NewStyle().
			Bold(true).
			Foreground(c(isDark, ColorPurple)).
			Padding(0, 1),

		Body: lipgloss.NewStyle().
			Foreground(c(isDark, ColorForeground)),

		Muted: lipgloss.NewStyle().
			Italic(true).
			Foreground(c(isDark, ColorMuted)),

		Selected: lipgloss.NewStyle().
			Bold(true).
			Foreground(c(isDark, ColorPurple)),

		Border: lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(c(isDark, ColorBorder)).
			Padding(1, 2),

		BorderLeft: lipgloss.NewStyle().
			Border(lipgloss.NormalBorder()).
			BorderLeft(true).
			BorderTop(false).
			BorderBottom(false).
			BorderRight(false).
			BorderForeground(c(isDark, ColorBorder)).
			Padding(0, 1).
			MarginLeft(1),

		Badge: lipgloss.NewStyle().
			Foreground(c(isDark, ColorBackground)).
			Background(c(isDark, ColorMuted)).
			Padding(0, 1),

		BadgeGreen: lipgloss.NewStyle().
			Foreground(c(isDark, ColorBackground)).
			Background(c(isDark, ColorSuccess)).
			Padding(0, 1),

		BadgeYellow: lipgloss.NewStyle().
			Foreground(c(isDark, ColorBackground)).
			Background(c(isDark, ColorWarning)).
			Padding(0, 1),

		BadgeRed: lipgloss.NewStyle().
			Foreground(c(isDark, ColorBackground)).
			Background(c(isDark, ColorError)).
			Padding(0, 1),

		Section: lipgloss.NewStyle().
			Bold(true).
			Foreground(c(isDark, ColorMuted)),

		Link: lipgloss.NewStyle().
			Foreground(c(isDark, ColorPurple)),

		Footer: lipgloss.NewStyle().
			Italic(true).
			Foreground(c(isDark, ColorMuted)),

		Box: lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(c(isDark, ColorBorder)).
			Padding(1, 2),

		ActiveBox: lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(c(isDark, ColorPurple)).
			Padding(1, 2),
			
		SkillBarFilled: lipgloss.NewStyle().
			Foreground(c(isDark, ColorPurple)),
			
		SkillBarEmpty: lipgloss.NewStyle().
			Foreground(c(isDark, ColorMuted)),

		Art: lipgloss.NewStyle().
			Foreground(c(isDark, ColorPurple)).
			Bold(false),
	}
}

var Default = DefaultTheme()
