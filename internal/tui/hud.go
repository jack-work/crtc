package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// renderHUD renders the context-sensitive help bar at the bottom
func (m *Model) renderHUD() string {
	if m.showFullHelp {
		return m.renderFullHelp()
	}

	return m.renderShortHelp()
}

// renderShortHelp renders the compact help bar
func (m *Model) renderShortHelp() string {
	var parts []string

	switch m.mode {
	case ModeViewing:
		parts = m.getViewingHelpParts()
	case ModeVisual:
		parts = m.getVisualHelpParts()
	case ModeEditing, ModeReplying:
		parts = m.getEditingHelpParts()
	case ModeConfirmDelete:
		parts = m.getConfirmDeleteHelpParts()
	}

	content := strings.Join(parts, m.styles.HUDDivider.String())

	if m.statusMessage != "" {
		content += m.styles.HUDDivider.String() + m.styles.Warning.Render(m.statusMessage)
	}

	return m.styles.HUD.Render(content)
}

// getViewingHelpParts returns help items for viewing mode
func (m *Model) getViewingHelpParts() []string {
	parts := []string{
		m.formatHelpItem("j/k", "navigate"),
		m.formatHelpItem("yy", "copy"),
		m.formatHelpItem("yl", "copy link"),
	}

	// Add context-aware options based on selected comment
	comments := m.thread.GetActiveComments()
	if m.cursor >= 0 && m.cursor < len(comments) {
		comment := comments[m.cursor]
		if comment.CanEdit(m.currentUserID) {
			parts = append(parts, m.formatHelpItem("e", "edit"))
		}
		if comment.CanReply() {
			parts = append(parts, m.formatHelpItem("r", "reply"))
		}
	}

	parts = append(parts, m.formatHelpItem("?", "help"))
	parts = append(parts, m.formatHelpItem("q", "quit"))

	return parts
}

// getVisualHelpParts returns help items for visual mode
func (m *Model) getVisualHelpParts() []string {
	return []string{
		m.styles.Warning.Render("-- VISUAL --"),
		m.formatHelpItem("j/k", "select"),
		m.formatHelpItem("y", "yank"),
		m.formatHelpItem("esc", "cancel"),
	}
}

// getEditingHelpParts returns help items for editing mode
func (m *Model) getEditingHelpParts() []string {
	modeLabel := "Editing"
	if m.mode == ModeReplying {
		modeLabel = "Replying"
	}

	return []string{
		m.styles.EditorLabel.Render(modeLabel),
		m.formatHelpItem("Ctrl+s", "submit"),
		m.formatHelpItem("Esc", "cancel"),
	}
}

// getConfirmDeleteHelpParts returns help items for delete confirmation
func (m *Model) getConfirmDeleteHelpParts() []string {
	return []string{
		m.styles.Warning.Render("Delete this comment?"),
		m.formatHelpItem("y", "yes"),
		m.formatHelpItem("n", "no"),
	}
}

// formatHelpItem formats a single help item
func (m *Model) formatHelpItem(key, desc string) string {
	return m.styles.HUDKey.Render(key) + " " + m.styles.HUDDesc.Render(desc)
}

// renderFullHelp renders the full help overlay
func (m *Model) renderFullHelp() string {
	var sb strings.Builder

	sb.WriteString(m.styles.HeaderTitle.Render("Keyboard Shortcuts") + "\n\n")

	// Navigation section
	sb.WriteString(m.styles.CommentAuthor.Render("Navigation") + "\n")
	sb.WriteString(m.formatFullHelpItem("j / ↓ / Ctrl+j", "Move to next comment") + "\n")
	sb.WriteString(m.formatFullHelpItem("k / ↑ / Ctrl+k", "Move to previous comment") + "\n")
	sb.WriteString(m.formatFullHelpItem("gg", "Jump to first comment") + "\n")
	sb.WriteString(m.formatFullHelpItem("G", "Jump to last comment") + "\n")
	sb.WriteString("\n")

	// Copy/Yank section
	sb.WriteString(m.styles.CommentAuthor.Render("Copy (Yank)") + "\n")
	sb.WriteString(m.formatFullHelpItem("yy / Y", "Copy comment content") + "\n")
	sb.WriteString(m.formatFullHelpItem("yl", "Copy link to comment") + "\n")
	sb.WriteString(m.formatFullHelpItem("v", "Enter visual mode") + "\n")
	sb.WriteString(m.formatFullHelpItem("V", "Copy entire comment (visual line)") + "\n")
	sb.WriteString("\n")

	// Actions section
	sb.WriteString(m.styles.CommentAuthor.Render("Actions (on your comments)") + "\n")
	sb.WriteString(m.formatFullHelpItem("e", "Edit comment (inline)") + "\n")
	sb.WriteString(m.formatFullHelpItem("E", "Edit comment (external editor)") + "\n")
	sb.WriteString(m.formatFullHelpItem("d", "Delete comment (with confirmation)") + "\n")
	sb.WriteString("\n")

	// Reply section
	sb.WriteString(m.styles.CommentAuthor.Render("Reply") + "\n")
	sb.WriteString(m.formatFullHelpItem("r", "Reply to comment") + "\n")
	sb.WriteString("\n")

	// Editing section
	sb.WriteString(m.styles.CommentAuthor.Render("While Editing") + "\n")
	sb.WriteString(m.formatFullHelpItem("Ctrl+s", "Submit edit/reply") + "\n")
	sb.WriteString(m.formatFullHelpItem("Esc", "Cancel edit") + "\n")
	sb.WriteString("\n")

	// General section
	sb.WriteString(m.styles.CommentAuthor.Render("General") + "\n")
	sb.WriteString(m.formatFullHelpItem("?", "Toggle this help") + "\n")
	sb.WriteString(m.formatFullHelpItem("q / Ctrl+c", "Quit") + "\n")

	sb.WriteString("\n" + m.styles.HUDDesc.Render("Press ? or q to close"))

	helpBox := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("#7C3AED")).
		Padding(1, 2).
		Width(60).
		Render(sb.String())

	return lipgloss.Place(
		m.width,
		m.height-6,
		lipgloss.Center,
		lipgloss.Center,
		helpBox,
	)
}

// formatFullHelpItem formats a help item for the full help view
func (m *Model) formatFullHelpItem(key, desc string) string {
	keyWidth := 20
	paddedKey := fmt.Sprintf("%-*s", keyWidth, key)
	return m.styles.HUDKey.Render(paddedKey) + m.styles.HUDDesc.Render(desc)
}
