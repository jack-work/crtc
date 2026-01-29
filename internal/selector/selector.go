// Package selector provides fzf-based interactive selection for ADO resources.
package selector

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"time"

	"github.com/jokellih/ado-review/internal/provider"
)

// Selector provides fzf-based selection for ADO resources
type Selector struct {
	provider provider.Provider
	fzfPath  string
}

// New creates a new Selector with the given provider
func New(p provider.Provider) (*Selector, error) {
	// Find fzf in PATH
	fzfPath, err := exec.LookPath("fzf")
	if err != nil {
		return nil, fmt.Errorf("fzf not found in PATH: %w", err)
	}

	return &Selector{
		provider: p,
		fzfPath:  fzfPath,
	}, nil
}

// Selection holds the result of the selection process
type Selection struct {
	Organization string
	Project      string
	Repository   string
	PullRequestID int
	ThreadID     int
}

// SelectThread runs the full selection pipeline to select a thread
func (s *Selector) SelectThread(ctx context.Context, initial Selection) (*Selection, error) {
	result := initial

	// Select organization if not provided
	if result.Organization == "" {
		org, err := s.selectOrganization(ctx)
		if err != nil {
			return nil, err
		}
		result.Organization = org
	}

	// Select project if not provided (for now, use a default or prompt)
	if result.Project == "" {
		result.Project = "default" // TODO: Add project selection
	}

	// Select repository if not provided
	if result.Repository == "" {
		repo, err := s.selectRepository(ctx, result.Organization, result.Project)
		if err != nil {
			return nil, err
		}
		result.Repository = repo
	}

	// Select PR if not provided
	if result.PullRequestID == 0 {
		prID, err := s.selectPullRequest(ctx, result.Organization, result.Project, result.Repository)
		if err != nil {
			return nil, err
		}
		result.PullRequestID = prID
	}

	// Select thread if not provided
	if result.ThreadID == 0 {
		threadID, err := s.selectThread(ctx, result.Organization, result.Project, result.Repository, result.PullRequestID)
		if err != nil {
			return nil, err
		}
		result.ThreadID = threadID
	}

	return &result, nil
}

func (s *Selector) selectOrganization(ctx context.Context) (string, error) {
	orgs, err := s.provider.ListOrganizations(ctx)
	if err != nil {
		return "", fmt.Errorf("failed to list organizations: %w", err)
	}

	lines := make([]string, len(orgs))
	for i, org := range orgs {
		lines[i] = org.Name
	}

	selected, err := s.runFzf(lines, "Select Organization")
	if err != nil {
		return "", err
	}

	return strings.TrimSpace(selected), nil
}

func (s *Selector) selectRepository(ctx context.Context, org, project string) (string, error) {
	repos, err := s.provider.ListRepositories(ctx, org, project)
	if err != nil {
		return "", fmt.Errorf("failed to list repositories: %w", err)
	}

	lines := make([]string, len(repos))
	for i, repo := range repos {
		lines[i] = fmt.Sprintf("%s\t%s", repo.Name, repo.DefaultBranch)
	}

	selected, err := s.runFzf(lines, "Select Repository")
	if err != nil {
		return "", err
	}

	// Extract repo name (first field)
	parts := strings.Split(selected, "\t")
	return strings.TrimSpace(parts[0]), nil
}

func (s *Selector) selectPullRequest(ctx context.Context, org, project, repo string) (int, error) {
	prs, err := s.provider.ListPullRequests(ctx, org, project, repo)
	if err != nil {
		return 0, fmt.Errorf("failed to list pull requests: %w", err)
	}

	if len(prs) == 0 {
		return 0, fmt.Errorf("no pull requests found")
	}

	lines := make([]string, len(prs))
	for i, pr := range prs {
		draft := ""
		if pr.IsDraft {
			draft = "[DRAFT] "
		}
		age := formatAge(pr.CreatedDate)
		// Format: ID | Title | Author | Age | Draft
		lines[i] = fmt.Sprintf("%d\t%s%s\t%s\t%s",
			pr.ID,
			draft,
			truncate(pr.Title, 50),
			pr.Author.DisplayName,
			age,
		)
	}

	selected, err := s.runFzf(lines, "Select Pull Request")
	if err != nil {
		return 0, err
	}

	// Extract PR ID (first field)
	parts := strings.Split(selected, "\t")
	id, err := strconv.Atoi(strings.TrimSpace(parts[0]))
	if err != nil {
		return 0, fmt.Errorf("invalid PR ID: %w", err)
	}

	return id, nil
}

func (s *Selector) selectThread(ctx context.Context, org, project, repo string, prID int) (int, error) {
	threads, err := s.provider.ListThreads(ctx, org, project, repo, prID)
	if err != nil {
		return 0, fmt.Errorf("failed to list threads: %w", err)
	}

	if len(threads) == 0 {
		return 0, fmt.Errorf("no threads found")
	}

	lines := make([]string, len(threads))
	for i, thread := range threads {
		status := thread.Status.String()
		if thread.Status.IsResolved() {
			status = "✓ " + status
		} else {
			status = "○ " + status
		}

		// Get first comment info
		author := "unknown"
		preview := ""
		date := ""
		if len(thread.Comments) > 0 {
			c := thread.Comments[0]
			author = c.Author.DisplayName
			preview = truncate(strings.ReplaceAll(c.Content, "\n", " "), 30)
			date = formatAge(c.PublishedDate)
		}

		// Location info
		location := ""
		if thread.Context != nil {
			location = fmt.Sprintf("%s:%d", truncate(thread.Context.FilePath, 20), thread.Context.RightFileStart)
		} else {
			location = "general"
		}

		// Format: ID | Status | Author | Preview | Date | Location
		lines[i] = fmt.Sprintf("%d\t%s\t%s\t%s\t%s\t%s",
			thread.ID,
			status,
			author,
			preview,
			date,
			location,
		)
	}

	selected, err := s.runFzf(lines, "Select Thread")
	if err != nil {
		return 0, err
	}

	// Extract thread ID (first field)
	parts := strings.Split(selected, "\t")
	id, err := strconv.Atoi(strings.TrimSpace(parts[0]))
	if err != nil {
		return 0, fmt.Errorf("invalid thread ID: %w", err)
	}

	return id, nil
}

// runFzf runs fzf with the given input lines and returns the selected line
func (s *Selector) runFzf(lines []string, header string) (string, error) {
	if len(lines) == 0 {
		return "", fmt.Errorf("no items to select")
	}

	cmd := exec.Command(s.fzfPath,
		"--header", header,
		"--delimiter", "\t",
		"--with-nth", "1..",
		"--tabstop", "4",
		"--ansi",
		"--height", "40%",
		"--layout", "reverse",
		"--border",
		"--prompt", "> ",
	)

	stdin, err := cmd.StdinPipe()
	if err != nil {
		return "", fmt.Errorf("failed to create stdin pipe: %w", err)
	}

	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return "", fmt.Errorf("failed to create stdout pipe: %w", err)
	}

	cmd.Stderr = os.Stderr

	if err := cmd.Start(); err != nil {
		return "", fmt.Errorf("failed to start fzf: %w", err)
	}

	// Write input lines
	go func() {
		defer stdin.Close()
		for _, line := range lines {
			fmt.Fprintln(stdin, line)
		}
	}()

	// Read output
	result, err := io.ReadAll(stdout)
	if err != nil {
		return "", fmt.Errorf("failed to read fzf output: %w", err)
	}

	if err := cmd.Wait(); err != nil {
		// Exit code 130 = user cancelled with Ctrl+C
		// Exit code 1 = no match
		if exitErr, ok := err.(*exec.ExitError); ok {
			if exitErr.ExitCode() == 130 || exitErr.ExitCode() == 1 {
				return "", fmt.Errorf("selection cancelled")
			}
		}
		return "", fmt.Errorf("fzf exited with error: %w", err)
	}

	return strings.TrimSpace(string(result)), nil
}

// RunInteractive runs fzf interactively with streaming input
func (s *Selector) RunInteractive(ctx context.Context, inputFn func(w io.Writer) error, header string) (string, error) {
	cmd := exec.Command(s.fzfPath,
		"--header", header,
		"--delimiter", "\t",
		"--ansi",
		"--height", "40%",
		"--layout", "reverse",
		"--border",
	)

	stdin, err := cmd.StdinPipe()
	if err != nil {
		return "", err
	}

	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return "", err
	}

	cmd.Stderr = os.Stderr

	if err := cmd.Start(); err != nil {
		return "", err
	}

	// Write input in background
	go func() {
		defer stdin.Close()
		inputFn(stdin)
	}()

	// Read result
	scanner := bufio.NewScanner(stdout)
	var result string
	if scanner.Scan() {
		result = scanner.Text()
	}

	cmd.Wait()
	return result, nil
}

// Helper functions

func truncate(s string, max int) string {
	if len(s) <= max {
		return s
	}
	if max <= 3 {
		return s[:max]
	}
	return s[:max-3] + "..."
}

func formatAge(t time.Time) string {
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
