package tui

import (
	"os"
	"os/exec"
	"strings"

	"github.com/atotto/clipboard"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/jokellih/ado-review/internal/config"
	"github.com/jokellih/ado-review/internal/editor"
	"github.com/jokellih/ado-review/internal/provider"
)

// Mode represents the current UI mode
type Mode int

const (
	ModeViewing Mode = iota
	ModeEditing
	ModeReplying
	ModeHelp
	ModeConfirmDelete
	ModeExternalEdit
	ModeVisual // Visual selection mode for copying
)

// Options holds startup options for the TUI
type Options struct {
	MockMode     bool
	Organization string
	Project      string
	Repository   string
	PullRequestID int
	ThreadID     int
}

// externalEditResult is returned when external editor finishes
type externalEditResult struct {
	commentID int
	content   string
	changed   bool
	err       error
}

// Model is the main Bubble Tea model
type Model struct {
	config  *config.Config
	options Options

	// Window dimensions
	width  int
	height int
	ready  bool

	// Provider for data access
	provider      provider.Provider
	currentUserID string

	// Data - using provider types
	thread provider.Thread

	// UI state
	mode          Mode
	cursor        int
	viewport      viewport.Model
	styles        Styles
	showFullHelp  bool
	statusMessage string
	err           error

	// Visual mode state
	visualStart int
	visualEnd   int

	// Editor
	inlineEditor   InlineEditor
	externalEditor *editor.ExternalEditor

	// Key bindings
	keymap KeyMap

	// Cache to prevent unnecessary re-renders
	lastRenderedContent string
	contentDirty        bool
}

// NewModel creates a new TUI model
func NewModel(cfg *config.Config, opts Options, p provider.Provider) *Model {
	m := &Model{
		config:         cfg,
		options:        opts,
		mode:           ModeViewing,
		cursor:         0,
		styles:         DefaultStyles(),
		keymap:         DefaultKeyMap(),
		inlineEditor:   NewInlineEditor(),
		externalEditor: editor.NewExternalEditor(cfg.Editor.Command),
		contentDirty:   true,
		provider:       p,
	}

	// Get current user ID
	if p != nil {
		if user, err := p.GetCurrentUser(nil); err == nil {
			m.currentUserID = user.ID
		}
	}

	return m
}

// SetThread sets the thread to display
func (m *Model) SetThread(thread provider.Thread) {
	m.thread = thread
	m.contentDirty = true
}

// Init initializes the model
func (m *Model) Init() tea.Cmd {
	return nil
}

// Update handles messages
func (m *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmds []tea.Cmd

	switch msg := msg.(type) {
	case tea.KeyMsg:
		cmd := m.handleKeyMsg(msg)
		if cmd != nil {
			cmds = append(cmds, cmd)
		}
		// Don't process viewport keys in edit mode
		if m.mode == ModeEditing || m.mode == ModeReplying {
			var editorCmd tea.Cmd
			_, editorCmd = m.inlineEditor.Update(msg)
			if editorCmd != nil {
				cmds = append(cmds, editorCmd)
			}
			return m, tea.Batch(cmds...)
		}

	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.styles.UpdateDimensions(msg.Width, msg.Height)

		headerHeight := 3
		hudHeight := 3
		editorHeight := 0
		if m.mode == ModeEditing || m.mode == ModeReplying {
			editorHeight = 8
		}
		contentHeight := msg.Height - headerHeight - hudHeight - editorHeight

		if !m.ready {
			m.viewport = viewport.New(msg.Width-4, contentHeight)
			m.viewport.YPosition = headerHeight
			m.ready = true
		} else {
			m.viewport.Width = msg.Width - 4
			m.viewport.Height = contentHeight
		}

		m.inlineEditor.SetDimensions(msg.Width-8, 5)
		m.contentDirty = true

	case externalEditResult:
		m.mode = ModeViewing
		if msg.err != nil {
			m.statusMessage = "Editor error: " + msg.err.Error()
		} else if msg.changed && msg.content != "" {
			for i, c := range m.thread.Comments {
				if c.ID == msg.commentID {
					m.thread.Comments[i].Content = msg.content
					break
				}
			}
			m.statusMessage = "Edit saved (mock mode)"
			m.contentDirty = true
		} else {
			m.statusMessage = "No changes made"
		}
		return m, nil
	}

	// Only update viewport when NOT in edit mode
	if m.mode != ModeEditing && m.mode != ModeReplying {
		var vpCmd tea.Cmd
		m.viewport, vpCmd = m.viewport.Update(msg)
		if vpCmd != nil {
			cmds = append(cmds, vpCmd)
		}
	}

	return m, tea.Batch(cmds...)
}

// handleKeyMsg processes keyboard input
func (m *Model) handleKeyMsg(msg tea.KeyMsg) tea.Cmd {
	switch m.mode {
	case ModeViewing:
		return m.handleViewingKeys(msg)
	case ModeVisual:
		return m.handleVisualKeys(msg)
	case ModeEditing, ModeReplying:
		return m.handleEditingKeys(msg)
	case ModeHelp:
		return m.handleHelpKeys(msg)
	case ModeConfirmDelete:
		return m.handleConfirmDeleteKeys(msg)
	case ModeExternalEdit:
		return nil
	default:
		return nil
	}
}

// handleViewingKeys handles keys in viewing mode
func (m *Model) handleViewingKeys(msg tea.KeyMsg) tea.Cmd {
	comments := m.thread.GetActiveComments()
	key := msg.String()

	switch {
	case keyMatches(msg, m.keymap.Quit):
		return tea.Quit

	case keyMatches(msg, m.keymap.Help):
		m.showFullHelp = !m.showFullHelp
		return nil

	case keyMatches(msg, m.keymap.Down):
		if m.cursor < len(comments)-1 {
			m.cursor++
			m.contentDirty = true
		}
		return nil

	case keyMatches(msg, m.keymap.Up):
		if m.cursor > 0 {
			m.cursor--
			m.contentDirty = true
		}
		return nil

	case keyMatches(msg, m.keymap.Top):
		m.cursor = 0
		m.viewport.GotoTop()
		m.contentDirty = true
		return nil

	case keyMatches(msg, m.keymap.Bottom):
		if len(comments) > 0 {
			m.cursor = len(comments) - 1
			m.viewport.GotoBottom()
			m.contentDirty = true
		}
		return nil

	case key == "y":
		// Start yank sequence - wait for second key
		return nil

	case key == "Y" || key == "yy":
		// Yank entire comment content
		if m.cursor >= 0 && m.cursor < len(comments) {
			content := comments[m.cursor].Content
			if err := clipboard.WriteAll(content); err != nil {
				m.statusMessage = "Failed to copy: " + err.Error()
			} else {
				m.statusMessage = "Comment copied to clipboard"
			}
		}
		return nil

	case key == "yl":
		// Yank link to comment
		m.copyCommentLink()
		return nil

	case key == "v":
		// Enter visual mode
		m.mode = ModeVisual
		m.visualStart = 0
		m.visualEnd = 0
		m.statusMessage = "-- VISUAL --"
		return nil

	case key == "V":
		// Enter visual line mode (select whole comment)
		if m.cursor >= 0 && m.cursor < len(comments) {
			content := comments[m.cursor].Content
			if err := clipboard.WriteAll(content); err != nil {
				m.statusMessage = "Failed to copy: " + err.Error()
			} else {
				m.statusMessage = "Comment copied to clipboard"
			}
		}
		return nil

	case keyMatches(msg, m.keymap.Edit):
		if m.cursor >= 0 && m.cursor < len(comments) {
			comment := comments[m.cursor]
			if comment.CanEdit(m.currentUserID) {
				m.inlineEditor.StartEdit(comment.ID, comment.Content)
				m.mode = ModeEditing
			} else {
				m.statusMessage = "Cannot edit: not your comment"
			}
		}
		return nil

	case keyMatches(msg, m.keymap.EditExternal):
		if m.cursor >= 0 && m.cursor < len(comments) {
			comment := comments[m.cursor]
			if comment.CanEdit(m.currentUserID) {
				m.mode = ModeExternalEdit
				m.statusMessage = "Opening external editor..."
				return m.launchExternalEditor(comment.ID, comment.Content)
			} else {
				m.statusMessage = "Cannot edit: not your comment"
			}
		}
		return nil

	case keyMatches(msg, m.keymap.Reply):
		if m.cursor >= 0 && m.cursor < len(comments) {
			comment := comments[m.cursor]
			if comment.CanReply() {
				m.inlineEditor.StartReply(comment.ID)
				m.mode = ModeReplying
			}
		}
		return nil

	case keyMatches(msg, m.keymap.Delete):
		if m.cursor >= 0 && m.cursor < len(comments) {
			comment := comments[m.cursor]
			if comment.CanDelete(m.currentUserID) {
				m.mode = ModeConfirmDelete
			} else {
				m.statusMessage = "Cannot delete: not your comment"
			}
		}
		return nil
	}

	return nil
}

// handleVisualKeys handles keys in visual selection mode
func (m *Model) handleVisualKeys(msg tea.KeyMsg) tea.Cmd {
	key := msg.String()

	switch key {
	case "esc", "q":
		m.mode = ModeViewing
		m.statusMessage = ""
		return nil

	case "y":
		// Yank selected content (for now, just copy current comment)
		comments := m.thread.GetActiveComments()
		if m.cursor >= 0 && m.cursor < len(comments) {
			content := comments[m.cursor].Content
			if err := clipboard.WriteAll(content); err != nil {
				m.statusMessage = "Failed to copy: " + err.Error()
			} else {
				m.statusMessage = "Yanked to clipboard"
			}
		}
		m.mode = ModeViewing
		return nil

	case "j", "down":
		// Extend selection down
		comments := m.thread.GetActiveComments()
		if m.cursor < len(comments)-1 {
			m.cursor++
			m.contentDirty = true
		}
		return nil

	case "k", "up":
		// Extend selection up
		if m.cursor > 0 {
			m.cursor--
			m.contentDirty = true
		}
		return nil
	}

	return nil
}

// copyCommentLink copies the link to the current comment
func (m *Model) copyCommentLink() {
	comments := m.thread.GetActiveComments()
	if m.cursor < 0 || m.cursor >= len(comments) {
		return
	}

	comment := comments[m.cursor]
	url := provider.CommentURL(
		m.options.Organization,
		m.options.Project,
		m.options.Repository,
		m.options.PullRequestID,
		m.thread.ID,
		comment.ID,
	)

	if err := clipboard.WriteAll(url); err != nil {
		m.statusMessage = "Failed to copy link: " + err.Error()
	} else {
		m.statusMessage = "Link copied to clipboard"
	}
}

// launchExternalEditor launches the external editor as a command
func (m *Model) launchExternalEditor(commentID int, content string) tea.Cmd {
	editorCmd := m.externalEditor.Command

	return func() tea.Msg {
		tmpFile, err := os.CreateTemp("", "ado-comment-*.md")
		if err != nil {
			return externalEditResult{commentID: commentID, err: err}
		}
		tmpPath := tmpFile.Name()
		defer os.Remove(tmpPath)

		if _, err := tmpFile.WriteString(content); err != nil {
			tmpFile.Close()
			return externalEditResult{commentID: commentID, err: err}
		}
		tmpFile.Close()

		parts := strings.Fields(editorCmd)
		if len(parts) == 0 {
			parts = []string{"notepad"}
		}
		cmdName := parts[0]
		args := append(parts[1:], tmpPath)

		cmd := exec.Command(cmdName, args...)
		cmd.Stdin = os.Stdin
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr

		if err := cmd.Run(); err != nil {
			return externalEditResult{commentID: commentID, err: err}
		}

		newContent, err := os.ReadFile(tmpPath)
		if err != nil {
			return externalEditResult{commentID: commentID, err: err}
		}

		changed := string(newContent) != content
		return externalEditResult{
			commentID: commentID,
			content:   string(newContent),
			changed:   changed,
			err:       nil,
		}
	}
}

// handleEditingKeys handles keys in editing/replying mode
func (m *Model) handleEditingKeys(msg tea.KeyMsg) tea.Cmd {
	switch {
	case keyMatches(msg, m.keymap.Cancel):
		m.inlineEditor.Cancel()
		m.mode = ModeViewing
		m.contentDirty = true
		return nil

	case keyMatches(msg, m.keymap.Submit):
		commentID, content, isReply := m.inlineEditor.Submit()
		if content != "" {
			if isReply {
				m.statusMessage = "Reply submitted (mock mode)"
			} else {
				m.statusMessage = "Edit saved (mock mode)"
				for i, c := range m.thread.Comments {
					if c.ID == commentID {
						m.thread.Comments[i].Content = content
						break
					}
				}
			}
			m.contentDirty = true
		}
		m.mode = ModeViewing
		return nil
	}

	return nil
}

// handleHelpKeys handles keys in help mode
func (m *Model) handleHelpKeys(msg tea.KeyMsg) tea.Cmd {
	switch {
	case keyMatches(msg, m.keymap.Quit), keyMatches(msg, m.keymap.Help):
		m.mode = ModeViewing
		m.showFullHelp = false
		return nil
	}
	return nil
}

// handleConfirmDeleteKeys handles keys in confirm delete mode
func (m *Model) handleConfirmDeleteKeys(msg tea.KeyMsg) tea.Cmd {
	switch msg.String() {
	case "y", "Y":
		comments := m.thread.GetActiveComments()
		if m.cursor >= 0 && m.cursor < len(comments) {
			commentID := comments[m.cursor].ID
			for i, c := range m.thread.Comments {
				if c.ID == commentID {
					m.thread.Comments[i].IsDeleted = true
					break
				}
			}
			m.statusMessage = "Comment deleted (mock mode)"
			m.contentDirty = true
		}
		m.mode = ModeViewing
		return nil
	case "n", "N", "esc":
		m.mode = ModeViewing
		return nil
	}
	return nil
}

// keyMatches checks if a key message matches a key binding
func keyMatches(msg tea.KeyMsg, binding KeyBinding) bool {
	for _, k := range binding.Keys {
		if msg.String() == k {
			return true
		}
	}
	return false
}

// View renders the UI
func (m *Model) View() string {
	if !m.ready {
		return "Initializing..."
	}

	if m.mode == ModeExternalEdit {
		return m.styles.App.Render(
			m.renderHeader() + "\n\n" +
				m.styles.EditorLabel.Render("Opening external editor...") + "\n" +
				m.styles.HUDDesc.Render("Edit the file and close the editor to return."),
		)
	}

	if m.contentDirty {
		m.lastRenderedContent = m.renderComments()
		m.viewport.SetContent(m.lastRenderedContent)
		m.contentDirty = false
	}

	var view string

	if m.showFullHelp {
		view = m.styles.App.Render(
			m.renderHeader() + "\n" +
				m.renderFullHelp() + "\n" +
				m.renderHUD(),
		)
		return view
	}

	view = m.renderHeader() + "\n" + m.viewport.View()

	if m.mode == ModeEditing || m.mode == ModeReplying {
		editorLabel := "Editing"
		if m.mode == ModeReplying {
			editorLabel = "Replying"
		}

		editorWidth := m.width - 8
		if editorWidth < 20 {
			editorWidth = 20
		}

		editorBox := lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("#10B981")).
			Padding(0, 1).
			Width(editorWidth).
			Render(m.styles.EditorLabel.Render(editorLabel+":") + "\n" + m.inlineEditor.View())

		view += "\n" + editorBox
	}

	view += "\n" + m.renderHUD()

	return m.styles.App.Render(view)
}
