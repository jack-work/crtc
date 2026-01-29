package tui

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/spinner"
	"github.com/charmbracelet/bubbles/textinput"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/jack-work/crtc/internal/config"
	"github.com/jack-work/crtc/internal/provider"
	"github.com/jack-work/crtc/internal/telemetry"
)

// ExplorerMode represents the current mode of the explorer
type ExplorerMode int

const (
	ExplorerModeRepoList ExplorerMode = iota
	ExplorerModePRList
	ExplorerModeSearch
	ExplorerModeAuthorSearch
	ExplorerModeHelp
	ExplorerModeLoading
	ExplorerModePRView // Viewing a specific PR
)

// PRFilter defines filter options for PRs
type PRFilter struct {
	Author     string // Filter by author
	SearchText string // Free text search
	MyPRsOnly  bool   // Show only my PRs
}

// ExplorerModel is the main model for exploring PRs
type ExplorerModel struct {
	config  *config.Config
	options Options

	// Window dimensions
	width  int
	height int
	ready  bool

	// Provider for data access
	provider      provider.Provider
	currentUserID string
	currentUser   string // Display name

	// Data
	repos      []provider.Repository
	prs        []provider.PullRequest
	filteredPRs []provider.PullRequest
	selectedRepo string

	// UI state
	mode          ExplorerMode
	prevMode      ExplorerMode
	cursor        int
	viewport      viewport.Model
	styles        Styles
	statusMessage string
	err           error

	// Search inputs
	searchInput      textinput.Model
	authorInput      textinput.Model
	filter           PRFilter

	// Loading state
	spinner   spinner.Model
	loading   bool
	loadingMsg string

	// Child views
	prViewModel *PRViewModel

	// Cache
	contentDirty bool
}

// Async message types
type reposLoadedMsg struct {
	repos []provider.Repository
	err   error
}

type prsLoadedMsg struct {
	prs []provider.PullRequest
	err error
}

// NewExplorerModel creates a new explorer model
func NewExplorerModel(cfg *config.Config, opts Options, p provider.Provider) *ExplorerModel {
	// Search input
	si := textinput.New()
	si.Placeholder = "Search PRs..."
	si.CharLimit = 100
	si.Width = 40

	// Author input
	ai := textinput.New()
	ai.Placeholder = "Author name or email..."
	ai.CharLimit = 100
	ai.Width = 40

	// Spinner
	sp := spinner.New()
	sp.Spinner = spinner.Dot
	sp.Style = lipgloss.NewStyle().Foreground(lipgloss.Color("#7C3AED"))

	m := &ExplorerModel{
		config:       cfg,
		options:      opts,
		mode:         ExplorerModeLoading,
		cursor:       0,
		styles:       DefaultStyles(),
		searchInput:  si,
		authorInput:  ai,
		spinner:      sp,
		filter:       PRFilter{},
		contentDirty: true,
		provider:     p,
		loading:      true,
		loadingMsg:   "Loading repositories...",
	}

	// Get current user ID
	if p != nil {
		if user, err := p.GetCurrentUser(nil); err == nil {
			m.currentUserID = user.ID
			m.currentUser = user.DisplayName
		}
	}

	return m
}

// Init initializes the model
func (m *ExplorerModel) Init() tea.Cmd {
	return tea.Batch(
		m.spinner.Tick,
		m.loadRepos(),
	)
}

// loadRepos loads repositories asynchronously
func (m *ExplorerModel) loadRepos() tea.Cmd {
	return func() tea.Msg {
		ctx := context.Background()
		span, ctx := telemetry.StartNetworkSpan(ctx, "ListRepositories", map[string]interface{}{
			"org":     m.options.Organization,
			"project": m.options.Project,
		})
		defer span.End()

		repos, err := m.provider.ListRepositories(ctx, m.options.Organization, m.options.Project)
		if err != nil {
			span.SetError(err)
		}
		span.SetAttribute("repo_count", len(repos))
		return reposLoadedMsg{repos: repos, err: err}
	}
}

// loadPRs loads PRs for selected repository asynchronously
func (m *ExplorerModel) loadPRs(repo string) tea.Cmd {
	return func() tea.Msg {
		ctx := context.Background()
		span, ctx := telemetry.StartNetworkSpan(ctx, "ListPullRequests", map[string]interface{}{
			"org":     m.options.Organization,
			"project": m.options.Project,
			"repo":    repo,
		})
		defer span.End()

		prs, err := m.provider.ListPullRequests(ctx, m.options.Organization, m.options.Project, repo)
		if err != nil {
			span.SetError(err)
		}
		span.SetAttribute("pr_count", len(prs))
		return prsLoadedMsg{prs: prs, err: err}
	}
}

// Update handles messages
func (m *ExplorerModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmds []tea.Cmd

	// If viewing a PR, delegate to PR view
	if m.mode == ExplorerModePRView && m.prViewModel != nil {
		// Check for back navigation first
		if keyMsg, ok := msg.(tea.KeyMsg); ok {
			if keyMsg.String() == "backspace" || (keyMsg.String() == "esc" && m.prViewModel.mode == PRViewModeList) {
				m.mode = ExplorerModePRList
				m.prViewModel = nil
				m.contentDirty = true
				return m, nil
			}
		}

		newModel, cmd := m.prViewModel.Update(msg)
		m.prViewModel = newModel.(*PRViewModel)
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

		headerHeight := 6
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
		m.authorInput.Width = min(msg.Width-20, 60)
		m.contentDirty = true

	case spinner.TickMsg:
		if m.loading {
			var cmd tea.Cmd
			m.spinner, cmd = m.spinner.Update(msg)
			cmds = append(cmds, cmd)
		}

	case reposLoadedMsg:
		m.loading = false
		if msg.err != nil {
			m.err = msg.err
			m.statusMessage = "Error loading repos: " + msg.err.Error()
		} else {
			m.repos = msg.repos
			m.mode = ExplorerModeRepoList
			m.contentDirty = true
		}

	case prsLoadedMsg:
		m.loading = false
		if msg.err != nil {
			m.err = msg.err
			m.statusMessage = "Error loading PRs: " + msg.err.Error()
		} else {
			m.prs = msg.prs
			m.applyFilter()
			m.mode = ExplorerModePRList
			m.cursor = 0
			m.contentDirty = true
		}
	}

	// Update viewport when not in search mode
	if m.mode != ExplorerModeSearch && m.mode != ExplorerModeAuthorSearch {
		var vpCmd tea.Cmd
		m.viewport, vpCmd = m.viewport.Update(msg)
		if vpCmd != nil {
			cmds = append(cmds, vpCmd)
		}
	}

	return m, tea.Batch(cmds...)
}

// handleKeyMsg processes keyboard input
func (m *ExplorerModel) handleKeyMsg(msg tea.KeyMsg) tea.Cmd {
	switch m.mode {
	case ExplorerModeRepoList:
		return m.handleRepoListKeys(msg)
	case ExplorerModePRList:
		return m.handlePRListKeys(msg)
	case ExplorerModeSearch:
		return m.handleSearchKeys(msg)
	case ExplorerModeAuthorSearch:
		return m.handleAuthorSearchKeys(msg)
	case ExplorerModeHelp:
		return m.handleHelpKeys(msg)
	case ExplorerModeLoading:
		if msg.String() == "q" || msg.String() == "ctrl+c" {
			return tea.Quit
		}
	}
	return nil
}

// handleRepoListKeys handles keys in repo list mode
func (m *ExplorerModel) handleRepoListKeys(msg tea.KeyMsg) tea.Cmd {
	key := msg.String()

	switch key {
	case "q", "ctrl+c":
		return tea.Quit

	case "?":
		m.prevMode = m.mode
		m.mode = ExplorerModeHelp
		return nil

	case "j", "down":
		if m.cursor < len(m.repos)-1 {
			m.cursor++
			m.contentDirty = true
		}
		return nil

	case "k", "up":
		if m.cursor > 0 {
			m.cursor--
			m.contentDirty = true
		}
		return nil

	case "enter":
		if m.cursor >= 0 && m.cursor < len(m.repos) {
			m.selectedRepo = m.repos[m.cursor].Name
			m.loading = true
			m.loadingMsg = fmt.Sprintf("Loading PRs for %s...", m.selectedRepo)
			m.mode = ExplorerModeLoading
			return tea.Batch(m.spinner.Tick, m.loadPRs(m.selectedRepo))
		}
		return nil

	case "/":
		m.prevMode = m.mode
		m.mode = ExplorerModeSearch
		m.searchInput.Focus()
		return textinput.Blink
	}

	return nil
}

// handlePRListKeys handles keys in PR list mode
func (m *ExplorerModel) handlePRListKeys(msg tea.KeyMsg) tea.Cmd {
	key := msg.String()

	switch key {
	case "q", "ctrl+c":
		return tea.Quit

	case "?":
		m.prevMode = m.mode
		m.mode = ExplorerModeHelp
		return nil

	case "backspace", "esc":
		// Go back to repo list or clear filter
		if m.filter.SearchText != "" || m.filter.Author != "" || m.filter.MyPRsOnly {
			m.filter = PRFilter{}
			m.applyFilter()
			m.statusMessage = "Filter cleared"
			m.contentDirty = true
			return nil
		}
		m.mode = ExplorerModeRepoList
		m.cursor = 0
		m.contentDirty = true
		return nil

	case "j", "down":
		if m.cursor < len(m.filteredPRs)-1 {
			m.cursor++
			m.contentDirty = true
		}
		return nil

	case "k", "up":
		if m.cursor > 0 {
			m.cursor--
			m.contentDirty = true
		}
		return nil

	case "g":
		m.cursor = 0
		m.viewport.GotoTop()
		m.contentDirty = true
		return nil

	case "G":
		if len(m.filteredPRs) > 0 {
			m.cursor = len(m.filteredPRs) - 1
			m.viewport.GotoBottom()
			m.contentDirty = true
		}
		return nil

	case "enter":
		return m.openSelectedPR()

	case "/":
		m.prevMode = m.mode
		m.mode = ExplorerModeSearch
		m.searchInput.Focus()
		return textinput.Blink

	case "a":
		// Author search
		m.prevMode = m.mode
		m.mode = ExplorerModeAuthorSearch
		m.authorInput.Focus()
		return textinput.Blink

	case "m":
		// Toggle "My PRs" filter
		m.filter.MyPRsOnly = !m.filter.MyPRsOnly
		if m.filter.MyPRsOnly {
			m.statusMessage = "Showing: My PRs only"
		} else {
			m.statusMessage = "Showing: All PRs"
		}
		m.applyFilter()
		m.contentDirty = true
		return nil

	case "r":
		// Refresh
		m.loading = true
		m.loadingMsg = fmt.Sprintf("Refreshing PRs for %s...", m.selectedRepo)
		m.mode = ExplorerModeLoading
		return tea.Batch(m.spinner.Tick, m.loadPRs(m.selectedRepo))
	}

	return nil
}

// handleSearchKeys handles keys in search mode
func (m *ExplorerModel) handleSearchKeys(msg tea.KeyMsg) tea.Cmd {
	key := msg.String()

	switch key {
	case "esc":
		m.mode = m.prevMode
		m.searchInput.Blur()
		return nil

	case "enter":
		m.filter.SearchText = m.searchInput.Value()
		m.applyFilter()
		m.mode = m.prevMode
		m.searchInput.Blur()
		m.statusMessage = fmt.Sprintf("Searching: %q (%d results)", m.filter.SearchText, len(m.filteredPRs))
		m.contentDirty = true
		return nil

	default:
		var cmd tea.Cmd
		m.searchInput, cmd = m.searchInput.Update(msg)

		// Live search
		m.filter.SearchText = m.searchInput.Value()
		m.applyFilter()
		m.contentDirty = true
		return cmd
	}
}

// handleAuthorSearchKeys handles keys in author search mode
func (m *ExplorerModel) handleAuthorSearchKeys(msg tea.KeyMsg) tea.Cmd {
	key := msg.String()

	switch key {
	case "esc":
		m.mode = m.prevMode
		m.authorInput.Blur()
		return nil

	case "enter":
		m.filter.Author = m.authorInput.Value()
		m.applyFilter()
		m.mode = m.prevMode
		m.authorInput.Blur()
		m.statusMessage = fmt.Sprintf("Author: %q (%d results)", m.filter.Author, len(m.filteredPRs))
		m.contentDirty = true
		return nil

	default:
		var cmd tea.Cmd
		m.authorInput, cmd = m.authorInput.Update(msg)

		// Live search
		m.filter.Author = m.authorInput.Value()
		m.applyFilter()
		m.contentDirty = true
		return cmd
	}
}

// handleHelpKeys handles keys in help mode
func (m *ExplorerModel) handleHelpKeys(msg tea.KeyMsg) tea.Cmd {
	switch msg.String() {
	case "q", "?", "esc":
		m.mode = m.prevMode
		return nil
	}
	return nil
}

// applyFilter filters PRs based on current filter settings
func (m *ExplorerModel) applyFilter() {
	m.filteredPRs = make([]provider.PullRequest, 0, len(m.prs))

	for _, pr := range m.prs {
		if m.matchesPRFilter(pr) {
			m.filteredPRs = append(m.filteredPRs, pr)
		}
	}

	// Reset cursor if out of bounds
	if m.cursor >= len(m.filteredPRs) {
		m.cursor = max(0, len(m.filteredPRs)-1)
	}
}

// matchesPRFilter checks if a PR matches the current filter
func (m *ExplorerModel) matchesPRFilter(pr provider.PullRequest) bool {
	// My PRs filter
	if m.filter.MyPRsOnly {
		if pr.Author.ID != m.currentUserID && !containsIgnoreCasePR(pr.Author.DisplayName, m.currentUser) {
			return false
		}
	}

	// Author filter
	if m.filter.Author != "" {
		if !containsIgnoreCasePR(pr.Author.DisplayName, m.filter.Author) &&
			!containsIgnoreCasePR(pr.Author.Email, m.filter.Author) {
			return false
		}
	}

	// Search text filter
	if m.filter.SearchText != "" {
		search := strings.ToLower(m.filter.SearchText)
		if !strings.Contains(strings.ToLower(pr.Title), search) &&
			!strings.Contains(strings.ToLower(pr.Description), search) &&
			!strings.Contains(strings.ToLower(pr.Author.DisplayName), search) {
			return false
		}
	}

	return true
}

// openSelectedPR opens the selected PR in PR view
func (m *ExplorerModel) openSelectedPR() tea.Cmd {
	if m.cursor < 0 || m.cursor >= len(m.filteredPRs) {
		return nil
	}

	pr := m.filteredPRs[m.cursor]

	// Create PR view model
	opts := Options{
		MockMode:      m.options.MockMode,
		Organization:  m.options.Organization,
		Project:       m.options.Project,
		Repository:    m.selectedRepo,
		PullRequestID: pr.ID,
	}

	m.prViewModel = NewPRViewModel(m.config, opts, m.provider)
	m.prViewModel.SetPullRequest(pr)
	m.prViewModel.width = m.width
	m.prViewModel.height = m.height
	m.prViewModel.ready = true
	m.prViewModel.viewport = viewport.New(m.width-4, m.height-10)

	// Load threads async
	m.mode = ExplorerModeLoading
	m.loading = true
	m.loadingMsg = fmt.Sprintf("Loading threads for PR #%d...", pr.ID)

	return func() tea.Msg {
		ctx := context.Background()
		span, ctx := telemetry.StartNetworkSpan(ctx, "ListThreads", map[string]interface{}{
			"pr_id": pr.ID,
			"repo":  m.selectedRepo,
		})
		defer span.End()

		threads, err := m.provider.ListThreads(ctx, m.options.Organization, m.options.Project, m.selectedRepo, pr.ID)
		if err != nil {
			span.SetError(err)
			return prsLoadedMsg{err: err} // Reuse for error handling
		}
		span.SetAttribute("thread_count", len(threads))

		m.prViewModel.SetThreads(threads)
		m.loading = false
		m.mode = ExplorerModePRView
		return nil
	}
}

// View renders the UI
func (m *ExplorerModel) View() string {
	if !m.ready {
		return "Initializing..."
	}

	// If viewing a PR, show PR view
	if m.mode == ExplorerModePRView && m.prViewModel != nil {
		return m.prViewModel.View()
	}

	// Loading state
	if m.mode == ExplorerModeLoading || m.loading {
		return m.renderLoading()
	}

	// Help overlay
	if m.mode == ExplorerModeHelp {
		return m.styles.App.Render(
			m.renderHeader() + "\n" +
				m.renderExplorerHelp() + "\n" +
				m.renderHUD(),
		)
	}

	if m.contentDirty {
		switch m.mode {
		case ExplorerModeRepoList:
			m.viewport.SetContent(m.renderRepoList())
		case ExplorerModePRList, ExplorerModeSearch, ExplorerModeAuthorSearch:
			m.viewport.SetContent(m.renderPRList())
		}
		m.contentDirty = false
	}

	view := m.renderHeader() + "\n"

	// Search bar
	if m.mode == ExplorerModeSearch {
		view += m.renderSearchBar("Search PRs: ", m.searchInput) + "\n"
	} else if m.mode == ExplorerModeAuthorSearch {
		view += m.renderSearchBar("Author: ", m.authorInput) + "\n"
	}

	view += m.viewport.View() + "\n" + m.renderHUD()

	return m.styles.App.Render(view)
}

// renderLoading renders the loading screen with ASCII art
func (m *ExplorerModel) renderLoading() string {
	art := `
   ██████╗██████╗ ████████╗ ██████╗
  ██╔════╝██╔══██╗╚══██╔══╝██╔════╝
  ██║     ██████╔╝   ██║   ██║
  ██║     ██╔══██╗   ██║   ██║
  ╚██████╗██║  ██║   ██║   ╚██████╗
   ╚═════╝╚═╝  ╚═╝   ╚═╝    ╚═════╝
        Code Review Terminal Client
`
	artStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#7C3AED")).
		Bold(true)

	spinnerLine := m.spinner.View() + " " + m.loadingMsg

	content := artStyle.Render(art) + "\n\n" + spinnerLine

	return lipgloss.Place(
		m.width,
		m.height,
		lipgloss.Center,
		lipgloss.Center,
		content,
	)
}

// renderHeader renders the explorer header
func (m *ExplorerModel) renderHeader() string {
	var sb strings.Builder

	title := m.styles.HeaderTitle.Render("CRTC")
	sb.WriteString(title)

	// Breadcrumb
	breadcrumb := " • " + m.options.Organization + "/" + m.options.Project
	if m.selectedRepo != "" {
		breadcrumb += "/" + m.selectedRepo
	}
	sb.WriteString(m.styles.ThreadInfo.Render(breadcrumb))

	// Filter indicator
	if m.filter.SearchText != "" || m.filter.Author != "" || m.filter.MyPRsOnly {
		filterStr := " • "
		if m.filter.MyPRsOnly {
			filterStr += "👤 My PRs "
		}
		if m.filter.Author != "" {
			filterStr += fmt.Sprintf("Author: %q ", m.filter.Author)
		}
		if m.filter.SearchText != "" {
			filterStr += fmt.Sprintf("🔍 %q", m.filter.SearchText)
		}
		sb.WriteString(m.styles.Warning.Render(filterStr))
	}

	return m.styles.Header.Render(sb.String())
}

// renderSearchBar renders a search input bar
func (m *ExplorerModel) renderSearchBar(label string, input textinput.Model) string {
	searchBox := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("#10B981")).
		Padding(0, 1).
		Width(m.width - 8).
		Render(m.styles.EditorLabel.Render(label) + input.View())

	return searchBox
}

// renderRepoList renders the repository list
func (m *ExplorerModel) renderRepoList() string {
	if len(m.repos) == 0 {
		return m.styles.CommentContent.Render("No repositories found.")
	}

	var sb strings.Builder
	sb.WriteString(m.styles.CommentAuthor.Render("Select a repository:") + "\n\n")

	for i, repo := range m.repos {
		isSelected := i == m.cursor

		style := m.styles.Comment
		if isSelected {
			style = m.styles.CommentSelected
		}

		name := repo.Name
		branch := m.styles.CommentDate.Render(repo.DefaultBranch)

		content := style.Render(name + "  " + branch)

		indicator := m.styles.NoSelection.String()
		if isSelected {
			indicator = m.styles.SelectionIndicator.String()
		}

		sb.WriteString(indicator + content + "\n")
	}

	return sb.String()
}

// renderPRList renders the PR list
func (m *ExplorerModel) renderPRList() string {
	if len(m.filteredPRs) == 0 {
		if len(m.prs) == 0 {
			return m.styles.CommentContent.Render("No active pull requests in this repository.")
		}
		return m.styles.CommentContent.Render("No PRs match the current filter.")
	}

	var sb strings.Builder

	for i, pr := range m.filteredPRs {
		isSelected := i == m.cursor
		sb.WriteString(m.renderPRItem(pr, isSelected))
		sb.WriteString("\n")
	}

	return sb.String()
}

// renderPRItem renders a single PR in the list
func (m *ExplorerModel) renderPRItem(pr provider.PullRequest, isSelected bool) string {
	style := m.styles.Comment
	if isSelected {
		style = m.styles.CommentSelected
	}

	// PR ID and title
	idStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("#10B981")).Bold(true)
	prID := idStyle.Render(fmt.Sprintf("#%d", pr.ID))

	// Draft indicator
	draftIndicator := ""
	if pr.IsDraft {
		draftIndicator = m.styles.Warning.Render(" [DRAFT]")
	}

	title := truncateStr(pr.Title, 60)

	// Author and date
	author := m.styles.CommentAuthor.Render(pr.Author.DisplayName)
	age := formatAgePR(pr.CreatedDate)
	date := m.styles.CommentDate.Render(age)

	// Branches
	branches := m.styles.FilePath.Render(pr.SourceRef + " → " + pr.TargetRef)

	header := fmt.Sprintf("%s%s  %s", prID, draftIndicator, title)
	details := fmt.Sprintf("%s • %s • %s", author, date, branches)

	content := style.Render(header + "\n" + details)

	indicator := m.styles.NoSelection.String()
	if isSelected {
		indicator = m.styles.SelectionIndicator.String()
	}

	lines := strings.Split(content, "\n")
	if len(lines) > 0 {
		lines[0] = indicator + lines[0]
		for i := 1; i < len(lines); i++ {
			lines[i] = "  " + lines[i]
		}
	}

	return strings.Join(lines, "\n")
}

// renderHUD renders the help bar
func (m *ExplorerModel) renderHUD() string {
	var parts []string

	switch m.mode {
	case ExplorerModeRepoList:
		parts = []string{
			m.formatHelpItemE("j/k", "navigate"),
			m.formatHelpItemE("enter", "select repo"),
			m.formatHelpItemE("/", "search"),
			m.formatHelpItemE("?", "help"),
			m.formatHelpItemE("q", "quit"),
		}
	case ExplorerModePRList:
		parts = []string{
			m.formatHelpItemE("j/k", "navigate"),
			m.formatHelpItemE("/", "search"),
			m.formatHelpItemE("a", "by author"),
			m.formatHelpItemE("m", "my PRs"),
			m.formatHelpItemE("enter", "open PR"),
			m.formatHelpItemE("r", "refresh"),
			m.formatHelpItemE("esc", "back"),
		}
	case ExplorerModeSearch, ExplorerModeAuthorSearch:
		parts = []string{
			m.styles.EditorLabel.Render("Searching..."),
			m.formatHelpItemE("enter", "apply"),
			m.formatHelpItemE("esc", "cancel"),
		}
	}

	content := strings.Join(parts, m.styles.HUDDivider.String())

	if m.statusMessage != "" {
		content += m.styles.HUDDivider.String() + m.styles.Warning.Render(m.statusMessage)
	}

	return m.styles.HUD.Render(content)
}

// formatHelpItemE formats a single help item
func (m *ExplorerModel) formatHelpItemE(key, desc string) string {
	return m.styles.HUDKey.Render(key) + " " + m.styles.HUDDesc.Render(desc)
}

// renderExplorerHelp renders the full help for explorer view
func (m *ExplorerModel) renderExplorerHelp() string {
	var sb strings.Builder

	sb.WriteString(m.styles.HeaderTitle.Render("CRTC Explorer Shortcuts") + "\n\n")

	sb.WriteString(m.styles.CommentAuthor.Render("Navigation") + "\n")
	sb.WriteString(m.formatFullHelpItemE("j / ↓", "Move down") + "\n")
	sb.WriteString(m.formatFullHelpItemE("k / ↑", "Move up") + "\n")
	sb.WriteString(m.formatFullHelpItemE("g", "Jump to first") + "\n")
	sb.WriteString(m.formatFullHelpItemE("G", "Jump to last") + "\n")
	sb.WriteString(m.formatFullHelpItemE("enter", "Select / Open") + "\n")
	sb.WriteString(m.formatFullHelpItemE("esc / backspace", "Go back") + "\n")
	sb.WriteString("\n")

	sb.WriteString(m.styles.CommentAuthor.Render("Search & Filter") + "\n")
	sb.WriteString(m.formatFullHelpItemE("/", "Search PRs") + "\n")
	sb.WriteString(m.formatFullHelpItemE("a", "Filter by author") + "\n")
	sb.WriteString(m.formatFullHelpItemE("m", "Toggle My PRs only") + "\n")
	sb.WriteString(m.formatFullHelpItemE("r", "Refresh list") + "\n")
	sb.WriteString("\n")

	sb.WriteString(m.styles.CommentAuthor.Render("General") + "\n")
	sb.WriteString(m.formatFullHelpItemE("?", "Toggle this help") + "\n")
	sb.WriteString(m.formatFullHelpItemE("q / Ctrl+c", "Quit") + "\n")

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

// formatFullHelpItemE formats a help item for the full help view
func (m *ExplorerModel) formatFullHelpItemE(key, desc string) string {
	keyWidth := 20
	paddedKey := fmt.Sprintf("%-*s", keyWidth, key)
	return m.styles.HUDKey.Render(paddedKey) + m.styles.HUDDesc.Render(desc)
}

// Helper functions

func containsIgnoreCasePR(s, substr string) bool {
	return strings.Contains(strings.ToLower(s), strings.ToLower(substr))
}

func formatAgePR(t time.Time) string {
	d := time.Since(t)
	switch {
	case d < time.Minute:
		return "just now"
	case d < time.Hour:
		return fmt.Sprintf("%dm ago", int(d.Minutes()))
	case d < 24*time.Hour:
		return fmt.Sprintf("%dh ago", int(d.Hours()))
	case d < 7*24*time.Hour:
		return fmt.Sprintf("%dd ago", int(d.Hours()/24))
	default:
		return t.Format("Jan 2")
	}
}
