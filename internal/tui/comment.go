package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/glamour"
	"github.com/jokellih/ado-review/internal/provider"
)

// renderHeader renders the thread header
func (m *Model) renderHeader() string {
	var sb strings.Builder

	title := m.styles.HeaderTitle.Render("ADO Review")
	sb.WriteString(title)

	if m.thread.Context != nil {
		filePath := m.styles.FilePath.Render(m.thread.Context.FilePath)
		if m.thread.Context.RightFileStart > 0 {
			filePath += fmt.Sprintf(" (L%d-%d)",
				m.thread.Context.RightFileStart,
				m.thread.Context.RightFileEnd)
		}
		sb.WriteString(" • ")
		sb.WriteString(filePath)
	}

	status := m.styles.ThreadStatus.Render(m.thread.Status.String())
	sb.WriteString(" • ")
	sb.WriteString(status)

	return m.styles.Header.Render(sb.String())
}

// renderComments renders all comments in the thread
func (m *Model) renderComments() string {
	comments := m.thread.GetActiveComments()
	if len(comments) == 0 {
		return m.styles.CommentContent.Render("No comments in this thread.")
	}

	var sb strings.Builder

	for i, comment := range comments {
		isSelected := i == m.cursor
		sb.WriteString(m.renderComment(comment, isSelected))
		sb.WriteString("\n")
	}

	return sb.String()
}

// renderComment renders a single comment
func (m *Model) renderComment(comment provider.Comment, isSelected bool) string {
	// Choose style based on selection
	style := m.styles.Comment
	if isSelected {
		style = m.styles.CommentSelected
	}

	// Header: Author and date
	isOwn := comment.Author.ID == m.currentUserID
	authorStyle := m.styles.CommentAuthor
	if isOwn {
		authorStyle = m.styles.CommentOwn
	}

	authorName := authorStyle.Render(comment.Author.DisplayName)
	if isOwn {
		authorName += " (you)"
	}

	timeAgo := formatTimeAgo(comment.PublishedDate)
	timestamp := m.styles.CommentDate.Render(timeAgo)

	header := authorName + " • " + timestamp

	// Calculate content width for markdown:
	// Total width - app padding (2) - selection indicator (2) - comment margin (2) - border (1) - padding (3)
	contentWidth := m.width - 10
	if contentWidth < 40 {
		contentWidth = 40
	}

	// Render markdown content
	content := renderMarkdown(comment.Content, contentWidth)

	// Reply indicator
	replyIndicator := ""
	if comment.ParentCommentID > 0 {
		replyIndicator = m.styles.CommentDate.Render("↳ reply") + "\n"
	}

	// Build the comment content
	commentContent := replyIndicator + header + "\n\n" + content

	// Selection indicator is rendered separately, positioned before the styled content
	indicator := m.styles.NoSelection.String()
	if isSelected {
		indicator = m.styles.SelectionIndicator.String()
	}

	// Render content in the comment style, then prepend indicator
	styledContent := style.Render(commentContent)

	// Place indicator at the start of the first line
	lines := strings.Split(styledContent, "\n")
	if len(lines) > 0 {
		lines[0] = indicator + lines[0]
		for i := 1; i < len(lines); i++ {
			lines[i] = "  " + lines[i] // Align subsequent lines
		}
	}

	return strings.Join(lines, "\n")
}

// renderMarkdown converts markdown to terminal-styled output
func renderMarkdown(content string, width int) string {
	if width < 40 {
		width = 40
	}

	// Create a glamour renderer with dark theme
	renderer, err := glamour.NewTermRenderer(
		glamour.WithAutoStyle(),
		glamour.WithWordWrap(width),
	)
	if err != nil {
		return content // Fallback to plain text
	}

	rendered, err := renderer.Render(content)
	if err != nil {
		return content // Fallback to plain text
	}

	// Trim extra whitespace that glamour adds
	return strings.TrimSpace(rendered)
}

// formatTimeAgo formats a timestamp as relative time
func formatTimeAgo(t interface{}) string {
	switch v := t.(type) {
	case interface{ Unix() int64 }:
		return v.(interface{ Format(string) string }).Format("Jan 2, 15:04")
	default:
		return "unknown time"
	}
}
