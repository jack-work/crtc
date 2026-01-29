package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/jokellih/ado-review/internal/config"
	"github.com/jokellih/ado-review/internal/provider"
)

// PRViewMode represents the current mode of the PR view
type PRViewMode int

const (
	PRViewModeList PRViewMode = iota
	PRViewModeSearch
	PRViewModeThread // Viewing a specific thread
	PRViewModeHelp
)

// ThreadFilter defines filter options for threads
type ThreadFilter struct {
	Status    *provider.ThreadStatus // nil means all statuses
	Author    string                 // empty means all authors
	FilePath  string                 // empty means all files
	SearchStr string                 // free text search
}

// PRViewModel is the main model for PR thread list view
type PRViewModel struct {
	config  *config.Config
	options Options

	// Window dimensions
	width  int
	height int
	ready  bool

	// Provider for data access
	provider      provider.Provider
	currentUserID string

	// Data
	pr       provider.PullRequest
	threads  []provider.Thread
	filtered []provider.Thread // filtered/searched results

	// UI state
	mode          PRViewMode
	cursor        int
	viewport      viewport.Model
	styles        Styles
	statusMessage string
	err           error

	// Search
	searchInput textinput.Model
	filter      ThreadFilter

	// Child thread view (when viewing a specific thread)
	threadModel *Model

	// Cache
	contentDirty bool
}

// NewPRViewModel creates a new PR view model
func NewPRViewModel(cfg *config.Config, opts Options, p provider.Provider) *PRViewModel {
	ti := textinput.New()
	ti.Placeholder = "Search threads..."
	ti.CharLimit = 100
	ti.Width = 40

	m := &PRViewModel{
		config:       cfg,
		options:      opts,
		mode:         PRViewModeList,
		cursor:       0,
		styles:       DefaultStyles(),
		searchInput:  ti,
		filter:       ThreadFilter{},
		contentDirty: true,
		provider:     p,
	}

	// Get current user ID
	if p != nil {
		if user, err := p.GetCurrentUser(nil); err == nil {
			m.currentUserID = user.ID
		}
	}

	return m
}

// SetPullRequest sets the PR data
func (m *PRViewModel) SetPullRequest(pr provider.PullRequest) {
	m.pr = pr
	m.contentDirty = true
}

// SetThreads sets the thread data and applies current filter
func (m *PRViewModel) SetThreads(threads []provider.Thread) {
	m.threads = threads
	m.applyFilter()
	m.contentDirty = true
}

// applyFilter filters threads based on current filter settings
func (m *PRViewModel) applyFilter() {
	m.filtered = make([]provider.Thread, 0, len(m.threads))

	for _, t := range m.threads {
		if m.matchesFilter(t) {
			m.filtered = append(m.filtered, t)
		}
	}

	// Reset cursor if out of bounds
	if m.cursor >= len(m.filtered) {
		m.cursor = max(0, len(m.filtered)-1)
	}
}

// matchesFilter checks if a thread matches the current filter
func (m *PRViewModel) matchesFilter(t provider.Thread) bool {
	// Status filter
	if m.filter.Status != nil && t.Status != *m.filter.Status {
		return false
	}

	// Search string (searches in content, author, file path)
	if m.filter.SearchStr != "" {
		search := strings.ToLower(m.filter.SearchStr)
		found := false

		// Check file path
		if t.Context != nil && strings.Contains(strings.ToLower(t.Context.FilePath), search) {
			found = true
		}

		// Check comments
		for _, c := range t.Comments {
			if strings.Contains(strings.ToLower(c.Content), search) {
				found = true
				break
			}
			if strings.Contains(strings.ToLower(c.Author.DisplayName), search) {
				found = true
				break
			}
		}

		if !found {
			return false
		}
	}

	// File path filter
	if m.filter.FilePath != "" {
		if t.Context == nil || !strings.Contains(t.Context.FilePath, m.filter.FilePath) {
			return false
		}
	}

	// Author filter
	if m.filter.Author != "" {
		found := false
		for _, c := range t.Comments {
			if strings.Contains(strings.ToLower(c.Author.DisplayName), strings.ToLower(m.filter.Author)) {
				found = true
				break
			}
		}
		if !found {
			return false
		}
	}

	return true
}

// Init initializes the model
func (m *PRViewModel) Init() tea.Cmd {
	return nil
}

// Update handles messages
func (m *PRViewModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmds []tea.Cmd

	// If viewing a thread, delegate to thread model
	if m.mode == PRViewModeThread && m.threadModel != nil {
		newModel, cmd := m.threadModel.Update(msg)
		m.threadModel = newModel.(*Model)

		// Check for quit to return to list
		if keyMsg, ok := msg.(tea.KeyMsg); ok {
			if keyMsg.String() == "esc" || keyMsg.String() == "backspace" {
				m.mode = PRViewModeList
				m.threadModel = nil
				m.contentDirty = true
				return m, nil
			}
		}

		return m, cmd
	}

	switch msg := msg.(type) {
	case tea.KeyMsg:
		cmd := m.handleKeyMsg(msg)
		if cmd != nil {
			cmds = append(cmds, cmd)
		}

	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.styles.UpdateDimensions(msg.Width, msg.Height)

		headerHeight := 5 // PR info + filter bar
		hudHeight := 3
		contentHeight := msg.Height - headerHeight - hudHeight

		if !m.ready {
			m.viewport = viewport.New(msg.Width-4, contentHeight)
			m.viewport.YPosition = headerHeight
			m.ready = true
		} else {
			m.viewport.Width = msg.Width - 4
			m.viewport.Height = contentHeight
		}

		m.searchInput.Width = min(msg.Width-20, 60)
		m.contentDirty = true
	}

	// Update viewport when not in search mode
	if m.mode != PRViewModeSearch {
		var vpCmd tea.Cmd
		m.viewport, vpCmd = m.viewport.Update(msg)
		if vpCmd != nil {
			cmds = append(cmds, vpCmd)
		}
	}

	return m, tea.Batch(cmds...)
}

// handleKeyMsg processes keyboard input
func (m *PRViewModel) handleKeyMsg(msg tea.KeyMsg) tea.Cmd {
	switch m.mode {
	case PRViewModeList:
		return m.handleListKeys(msg)
	case PRViewModeSearch:
		return m.handleSearchKeys(msg)
	case PRViewModeHelp:
		return m.handleHelpKeys(msg)
	default:
		return nil
	}
}

// handleListKeys handles keys in list mode
func (m *PRViewModel) handleListKeys(msg tea.KeyMsg) tea.Cmd {
	key := msg.String()

	switch key {
	case "q", "ctrl+c":
		return tea.Quit

	case "?":
		m.mode = PRViewModeHelp
		return nil

	case "/":
		m.mode = PRViewModeSearch
		m.searchInput.Focus()
		return textinput.Blink

	case "j", "down":
		if m.cursor < len(m.filtered)-1 {
			m.cursor++
			m.contentDirty = true
			m.ensureVisible()
		}
		return nil

	case "k", "up":
		if m.cursor > 0 {
			m.cursor--
			m.contentDirty = true
			m.ensureVisible()
		}
		return nil

	case "g":
		m.cursor = 0
		m.viewport.GotoTop()
		m.contentDirty = true
		return nil

	case "G":
		if len(m.filtered) > 0 {
			m.cursor = len(m.filtered) - 1
			m.viewport.GotoBottom()
			m.contentDirty = true
		}
		return nil

	case "enter":
		return m.openSelectedThread()

	case "a":
		// Toggle active only filter
		if m.filter.Status == nil {
			active := provider.ThreadStatusActive
			m.filter.Status = &active
			m.statusMessage = "Showing: Active threads only"
		} else {
			m.filter.Status = nil
			m.statusMessage = "Showing: All threads"
		}
		m.applyFilter()
		m.contentDirty = true
		return nil

	case "r":
		// Toggle resolved filter
		if m.filter.Status == nil {
			fixed := provider.ThreadStatusFixed
			m.filter.Status = &fixed
			m.statusMessage = "Showing: Resolved threads only"
		} else {
			m.filter.Status = nil
			m.statusMessage = "Showing: All threads"
		}
		m.applyFilter()
		m.contentDirty = true
		return nil

	case "esc":
		// Clear filter
		if m.filter.SearchStr != "" || m.filter.Status != nil {
			m.filter = ThreadFilter{}
			m.applyFilter()
			m.statusMessage = "Filter cleared"
			m.contentDirty = true
		}
		return nil
	}

	return nil
}

// handleSearchKeys handles keys in search mode
func (m *PRViewModel) handleSearchKeys(msg tea.KeyMsg) tea.Cmd {
	key := msg.String()

	switch key {
	case "esc":
		m.mode = PRViewModeList
		m.searchInput.Blur()
		return nil

	case "enter":
		m.filter.SearchStr = m.searchInput.Value()
		m.applyFilter()
		m.mode = PRViewModeList
		m.searchInput.Blur()
		m.statusMessage = fmt.Sprintf("Searching: %q (%d results)", m.filter.SearchStr, len(m.filtered))
		m.contentDirty = true
		return nil

	default:
		var cmd tea.Cmd
		m.searchInput, cmd = m.searchInput.Update(msg)

		// Live search as you type
		m.filter.SearchStr = m.searchInput.Value()
		m.applyFilter()
		m.contentDirty = true
		return cmd
	}
}

// handleHelpKeys handles keys in help mode
func (m *PRViewModel) handleHelpKeys(msg tea.KeyMsg) tea.Cmd {
	switch msg.String() {
	case "q", "?", "esc":
		m.mode = PRViewModeList
		return nil
	}
	return nil
}

// openSelectedThread opens the selected thread in detail view
func (m *PRViewModel) openSelectedThread() tea.Cmd {
	if m.cursor < 0 || m.cursor >= len(m.filtered) {
		return nil
	}

	thread := m.filtered[m.cursor]

	// Create child thread model
	opts := Options{
		MockMode:      m.options.MockMode,
		Organization:  m.options.Organization,
		Project:       m.options.Project,
		Repository:    m.options.Repository,
		PullRequestID: m.options.PullRequestID,
		ThreadID:      thread.ID,
	}

	m.threadModel = NewModel(m.config, opts, m.provider)
	m.threadModel.SetThread(thread)
	m.threadModel.width = m.width
	m.threadModel.height = m.height
	m.threadModel.ready = true
	m.threadModel.viewport = viewport.New(m.width-4, m.height-10)
	m.threadModel.contentDirty = true

	m.mode = PRViewModeThread
	return nil
}

// ensureVisible scrolls to keep the cursor visible
func (m *PRViewModel) ensureVisible() {
	// Estimate item height (roughly 4 lines per thread item)
	itemHeight := 4
	cursorY := m.cursor * itemHeight

	if cursorY < m.viewport.YOffset {
		m.viewport.SetYOffset(cursorY)
	} else if cursorY+itemHeight > m.viewport.YOffset+m.viewport.Height {
		m.viewport.SetYOffset(cursorY + itemHeight - m.viewport.Height)
	}
}

// View renders the UI
func (m *PRViewModel) View() string {
	if !m.ready {
		return "Initializing..."
	}

	// If viewing a thread, show thread view
	if m.mode == PRViewModeThread && m.threadModel != nil {
		return m.threadModel.View()
	}

	if m.mode == PRViewModeHelp {
		return m.styles.App.Render(
			m.renderHeader() + "\n" +
				m.renderPRHelp() + "\n" +
				m.renderHUD(),
		)
	}

	if m.contentDirty {
		m.viewport.SetContent(m.renderThreadList())
		m.contentDirty = false
	}

	view := m.renderHeader() + "\n"

	if m.mode == PRViewModeSearch {
		view += m.renderSearchBar() + "\n"
	}

	view += m.viewport.View() + "\n" + m.renderHUD()

	return m.styles.App.Render(view)
}

// renderHeader renders the PR header
func (m *PRViewModel) renderHeader() string {
	var sb strings.Builder

	title := m.styles.HeaderTitle.Render(fmt.Sprintf("PR #%d: %s", m.pr.ID, truncateStr(m.pr.Title, 60)))
	sb.WriteString(title)

	// Thread count
	activeCount := 0
	for _, t := range m.threads {
		if !t.Status.IsResolved() {
			activeCount++
		}
	}

	stats := m.styles.ThreadInfo.Render(fmt.Sprintf(" • %d/%d active threads", activeCount, len(m.threads)))
	sb.WriteString(stats)

	// Filter indicator
	if m.filter.SearchStr != "" || m.filter.Status != nil {
		filterStr := " • "
		if m.filter.SearchStr != "" {
			filterStr += fmt.Sprintf("🔍 %q ", m.filter.SearchStr)
		}
		if m.filter.Status != nil {
			filterStr += fmt.Sprintf("[%s]", m.filter.Status.String())
		}
		sb.WriteString(m.styles.Warning.Render(filterStr))
	}

	return m.styles.Header.Render(sb.String())
}

// renderSearchBar renders the search input
func (m *PRViewModel) renderSearchBar() string {
	searchBox := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("#10B981")).
		Padding(0, 1).
		Width(m.width - 8).
		Render(m.styles.EditorLabel.Render("Search: ") + m.searchInput.View())

	return searchBox
}

// renderThreadList renders the list of threads
func (m *PRViewModel) renderThreadList() string {
	if len(m.filtered) == 0 {
		if len(m.threads) == 0 {
			return m.styles.CommentContent.Render("No comment threads in this PR.")
		}
		return m.styles.CommentContent.Render("No threads match the current filter.")
	}

	var sb strings.Builder

	for i, thread := range m.filtered {
		isSelected := i == m.cursor
		sb.WriteString(m.renderThreadItem(thread, isSelected))
		sb.WriteString("\n")
	}

	return sb.String()
}

// renderThreadItem renders a single thread in the list
func (m *PRViewModel) renderThreadItem(thread provider.Thread, isSelected bool) string {
	// Choose style based on selection
	style := m.styles.Comment
	if isSelected {
		style = m.styles.CommentSelected
	}

	// Status indicator
	statusIcon := "○"
	statusColor := lipgloss.Color("#F59E0B")
	if thread.Status.IsResolved() {
		statusIcon = "✓"
		statusColor = lipgloss.Color("#10B981")
	}

	statusStyle := lipgloss.NewStyle().Foreground(statusColor).Bold(true)
	status := statusStyle.Render(statusIcon + " " + thread.Status.String())

	// Location
	location := "General comment"
	if thread.Context != nil {
		location = fmt.Sprintf("%s:%d", truncateStr(thread.Context.FilePath, 40), thread.Context.RightFileStart)
	}
	locationStyled := m.styles.FilePath.Render(location)

	// First comment preview
	preview := ""
	author := "unknown"
	commentCount := len(thread.GetActiveComments())

	if len(thread.Comments) > 0 {
		c := thread.Comments[0]
		author = c.Author.DisplayName
		// Get first line of content, truncated
		lines := strings.Split(c.Content, "\n")
		if len(lines) > 0 {
			preview = truncateStr(strings.TrimSpace(lines[0]), 60)
		}
	}

	authorStyled := m.styles.CommentAuthor.Render(author)
	countStyled := m.styles.CommentDate.Render(fmt.Sprintf("(%d comments)", commentCount))

	// Build the thread content
	header := fmt.Sprintf("%s  %s  %s", status, locationStyled, countStyled)
	content := fmt.Sprintf("%s: %s", authorStyled, m.styles.CommentContent.Render(preview))

	threadContent := header + "\n" + content

	// Selection indicator
	indicator := m.styles.NoSelection.String()
	if isSelected {
		indicator = m.styles.SelectionIndicator.String()
	}

	// Render content in style, then prepend indicator
	styledContent := style.Render(threadContent)

	lines := strings.Split(styledContent, "\n")
	if len(lines) > 0 {
		lines[0] = indicator + lines[0]
		for i := 1; i < len(lines); i++ {
			lines[i] = "  " + lines[i]
		}
	}

	return strings.Join(lines, "\n")
}

// renderHUD renders the help bar
func (m *PRViewModel) renderHUD() string {
	var parts []string

	switch m.mode {
	case PRViewModeList:
		parts = []string{
			m.formatHelpItem("j/k", "navigate"),
			m.formatHelpItem("/", "search"),
			m.formatHelpItem("a", "active only"),
			m.formatHelpItem("enter", "view thread"),
			m.formatHelpItem("esc", "clear filter"),
			m.formatHelpItem("?", "help"),
			m.formatHelpItem("q", "quit"),
		}
	case PRViewModeSearch:
		parts = []string{
			m.styles.EditorLabel.Render("Searching..."),
			m.formatHelpItem("enter", "apply"),
			m.formatHelpItem("esc", "cancel"),
		}
	}

	content := strings.Join(parts, m.styles.HUDDivider.String())

	if m.statusMessage != "" {
		content += m.styles.HUDDivider.String() + m.styles.Warning.Render(m.statusMessage)
	}

	return m.styles.HUD.Render(content)
}

// formatHelpItem formats a single help item
func (m *PRViewModel) formatHelpItem(key, desc string) string {
	return m.styles.HUDKey.Render(key) + " " + m.styles.HUDDesc.Render(desc)
}

// renderPRHelp renders the full help for PR view
func (m *PRViewModel) renderPRHelp() string {
	var sb strings.Builder

	sb.WriteString(m.styles.HeaderTitle.Render("PR View Keyboard Shortcuts") + "\n\n")

	sb.WriteString(m.styles.CommentAuthor.Render("Navigation") + "\n")
	sb.WriteString(m.formatFullHelpItem("j / ↓", "Move to next thread") + "\n")
	sb.WriteString(m.formatFullHelpItem("k / ↑", "Move to previous thread") + "\n")
	sb.WriteString(m.formatFullHelpItem("g", "Jump to first thread") + "\n")
	sb.WriteString(m.formatFullHelpItem("G", "Jump to last thread") + "\n")
	sb.WriteString(m.formatFullHelpItem("enter", "Open thread details") + "\n")
	sb.WriteString("\n")

	sb.WriteString(m.styles.CommentAuthor.Render("Search & Filter") + "\n")
	sb.WriteString(m.formatFullHelpItem("/", "Start search") + "\n")
	sb.WriteString(m.formatFullHelpItem("a", "Show active threads only") + "\n")
	sb.WriteString(m.formatFullHelpItem("r", "Show resolved threads only") + "\n")
	sb.WriteString(m.formatFullHelpItem("esc", "Clear all filters") + "\n")
	sb.WriteString("\n")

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
func (m *PRViewModel) formatFullHelpItem(key, desc string) string {
	keyWidth := 20
	paddedKey := fmt.Sprintf("%-*s", keyWidth, key)
	return m.styles.HUDKey.Render(paddedKey) + m.styles.HUDDesc.Render(desc)
}

// Helper functions

func truncateStr(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	if maxLen <= 3 {
		return s[:maxLen]
	}
	return s[:maxLen-3] + "..."
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
