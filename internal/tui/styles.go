package tui

import (
	"github.com/charmbracelet/lipgloss"
)

// Color palette
var (
	// Primary colors
	primaryColor   = lipgloss.Color("#7C3AED") // Purple
	secondaryColor = lipgloss.Color("#10B981") // Green
	accentColor    = lipgloss.Color("#F59E0B") // Amber

	// Neutral colors
	textColor       = lipgloss.Color("#E5E7EB")
	subtleTextColor = lipgloss.Color("#9CA3AF")
	borderColor     = lipgloss.Color("#4B5563")

	// Status colors
	errorColor   = lipgloss.Color("#EF4444")
	successColor = lipgloss.Color("#10B981")
	warningColor = lipgloss.Color("#F59E0B")
)

// Styles holds all the lipgloss styles for the TUI
type Styles struct {
	// App container
	App lipgloss.Style

	// Header styles
	Header      lipgloss.Style
	HeaderTitle lipgloss.Style

	// Comment styles
	Comment         lipgloss.Style
	CommentSelected lipgloss.Style
	CommentAuthor   lipgloss.Style
	CommentDate     lipgloss.Style
	CommentContent  lipgloss.Style
	CommentOwn      lipgloss.Style

	// Thread info
	ThreadInfo   lipgloss.Style
	ThreadStatus lipgloss.Style
	FilePath     lipgloss.Style

	// HUD styles
	HUD        lipgloss.Style
	HUDKey     lipgloss.Style
	HUDDesc    lipgloss.Style
	HUDDivider lipgloss.Style

	// Editor styles
	EditorBorder lipgloss.Style
	EditorLabel  lipgloss.Style

	// Status messages
	Error   lipgloss.Style
	Success lipgloss.Style
	Warning lipgloss.Style

	// Help
	Help     lipgloss.Style
	HelpKey  lipgloss.Style
	HelpDesc lipgloss.Style

	// Selection indicator
	SelectionIndicator lipgloss.Style
	NoSelection        lipgloss.Style
}

// DefaultStyles returns the default style configuration
func DefaultStyles() Styles {
	return Styles{
		// App container - minimal padding to maximize space
		App: lipgloss.NewStyle().
			Padding(0, 1),

		// Header
		Header: lipgloss.NewStyle().
			BorderStyle(lipgloss.NormalBorder()).
			BorderBottom(true).
			BorderForeground(borderColor).
			MarginBottom(1).
			Padding(0, 1),

		HeaderTitle: lipgloss.NewStyle().
			Foreground(primaryColor).
			Bold(true),

		// Comment styles - use left border instead of full box for cleaner look
		Comment: lipgloss.NewStyle().
			BorderStyle(lipgloss.NormalBorder()).
			BorderLeft(true).
			BorderForeground(borderColor).
			PaddingLeft(2).
			PaddingRight(1).
			MarginBottom(1).
			MarginLeft(2), // Space for selection indicator

		CommentSelected: lipgloss.NewStyle().
			BorderStyle(lipgloss.ThickBorder()).
			BorderLeft(true).
			BorderForeground(primaryColor).
			PaddingLeft(2).
			PaddingRight(1).
			MarginBottom(1).
			MarginLeft(2), // Space for selection indicator

		CommentAuthor: lipgloss.NewStyle().
			Foreground(secondaryColor).
			Bold(true),

		CommentDate: lipgloss.NewStyle().
			Foreground(subtleTextColor).
			Italic(true),

		CommentContent: lipgloss.NewStyle().
			Foreground(textColor),

		CommentOwn: lipgloss.NewStyle().
			Foreground(accentColor),

		// Thread info
		ThreadInfo: lipgloss.NewStyle().
			Foreground(subtleTextColor).
			MarginBottom(1),

		ThreadStatus: lipgloss.NewStyle().
			Foreground(secondaryColor).
			Bold(true),

		FilePath: lipgloss.NewStyle().
			Foreground(accentColor),

		// HUD
		HUD: lipgloss.NewStyle().
			BorderStyle(lipgloss.NormalBorder()).
			BorderTop(true).
			BorderForeground(borderColor).
			Padding(0, 1),

		HUDKey: lipgloss.NewStyle().
			Foreground(primaryColor).
			Bold(true),

		HUDDesc: lipgloss.NewStyle().
			Foreground(subtleTextColor),

		HUDDivider: lipgloss.NewStyle().
			Foreground(borderColor).
			SetString(" │ "),

		// Editor
		EditorBorder: lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(secondaryColor).
			Padding(0, 1),

		EditorLabel: lipgloss.NewStyle().
			Foreground(secondaryColor).
			Bold(true),

		// Status messages
		Error: lipgloss.NewStyle().
			Foreground(errorColor).
			Bold(true),

		Success: lipgloss.NewStyle().
			Foreground(successColor).
			Bold(true),

		Warning: lipgloss.NewStyle().
			Foreground(warningColor).
			Bold(true),

		// Help
		Help: lipgloss.NewStyle().
			Foreground(subtleTextColor),

		HelpKey: lipgloss.NewStyle().
			Foreground(primaryColor).
			Bold(true),

		HelpDesc: lipgloss.NewStyle().
			Foreground(subtleTextColor),

		// Selection indicators
		SelectionIndicator: lipgloss.NewStyle().
			Foreground(primaryColor).
			Bold(true).
			SetString("▶ "),

		NoSelection: lipgloss.NewStyle().
			SetString("  "),
	}
}

// UpdateDimensions updates styles that depend on terminal dimensions
func (s *Styles) UpdateDimensions(width, height int) {
	// Calculate content width accounting for:
	// - App padding: 2 chars (1 each side)
	// - Selection indicator: 2 chars
	// - Comment margin: 2 chars
	// - Comment border: 1 char (left only)
	// - Comment padding: 3 chars (2 left + 1 right)
	// Total: 10 chars
	contentWidth := width - 10
	if contentWidth < 30 {
		contentWidth = 30
	}

	s.Comment = s.Comment.Width(contentWidth)
	s.CommentSelected = s.CommentSelected.Width(contentWidth)
	s.Header = s.Header.Width(width - 4)
	s.HUD = s.HUD.Width(width - 4)
}
