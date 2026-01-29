package tui

import (
	"github.com/charmbracelet/bubbles/textarea"
	tea "github.com/charmbracelet/bubbletea"
)

// InlineEditor wraps the textarea for editing comments inline
type InlineEditor struct {
	textarea    textarea.Model
	editing     bool
	commentID   int  // ID of comment being edited
	isReply     bool // true if replying, false if editing
}

// NewInlineEditor creates a new InlineEditor instance
func NewInlineEditor() InlineEditor {
	ta := textarea.New()
	ta.Placeholder = "Enter your comment..."
	ta.ShowLineNumbers = false
	ta.CharLimit = 10000
	ta.SetWidth(80)
	ta.SetHeight(5)
	ta.Focus()

	return InlineEditor{
		textarea: ta,
		editing:  false,
	}
}

// StartEdit begins editing an existing comment
func (e *InlineEditor) StartEdit(commentID int, content string) {
	e.textarea.SetValue(content)
	e.commentID = commentID
	e.isReply = false
	e.editing = true
	e.textarea.Focus()
}

// StartReply begins a reply to a comment
func (e *InlineEditor) StartReply(commentID int) {
	e.textarea.SetValue("")
	e.commentID = commentID
	e.isReply = true
	e.editing = true
	e.textarea.Focus()
}

// Cancel cancels the current edit
func (e *InlineEditor) Cancel() {
	e.editing = false
	e.textarea.SetValue("")
	e.textarea.Blur()
}

// Submit returns the content and resets the editor
func (e *InlineEditor) Submit() (int, string, bool) {
	content := e.textarea.Value()
	commentID := e.commentID
	isReply := e.isReply

	e.editing = false
	e.textarea.SetValue("")
	e.textarea.Blur()

	return commentID, content, isReply
}

// IsEditing returns whether the editor is active
func (e *InlineEditor) IsEditing() bool {
	return e.editing
}

// IsReply returns whether this is a reply (vs edit)
func (e *InlineEditor) IsReply() bool {
	return e.isReply
}

// CommentID returns the ID of the comment being edited/replied to
func (e *InlineEditor) CommentID() int {
	return e.commentID
}

// Value returns the current content
func (e *InlineEditor) Value() string {
	return e.textarea.Value()
}

// SetDimensions updates the editor dimensions
func (e *InlineEditor) SetDimensions(width, height int) {
	e.textarea.SetWidth(width - 4)
	if height > 3 {
		e.textarea.SetHeight(height)
	}
}

// Update handles messages for the editor
func (e *InlineEditor) Update(msg tea.Msg) (*InlineEditor, tea.Cmd) {
	if !e.editing {
		return e, nil
	}

	var cmd tea.Cmd
	e.textarea, cmd = e.textarea.Update(msg)
	return e, cmd
}

// View renders the editor
func (e *InlineEditor) View() string {
	if !e.editing {
		return ""
	}
	return e.textarea.View()
}
