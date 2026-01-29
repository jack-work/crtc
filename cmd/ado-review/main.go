package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"regexp"
	"strconv"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/jokellih/ado-review/internal/ado"
	"github.com/jokellih/ado-review/internal/config"
	"github.com/jokellih/ado-review/internal/provider"
	"github.com/jokellih/ado-review/internal/tui"
)

// ParsedURL holds components parsed from an Azure DevOps PR URL
type ParsedURL struct {
	Organization string
	Project      string
	Repository   string
	PullRequestID int
	ThreadID     int
}

// parseADOURL extracts components from an Azure DevOps PR URL
// Example: https://dev.azure.com/msazure/OneAgile/_git/PowerApps-Orchard/pullrequest/14384464?_a=files&discussionId=224990213
func parseADOURL(url string) (*ParsedURL, error) {
	// Pattern: https://dev.azure.com/{org}/{project}/_git/{repo}/pullrequest/{prID}?...&discussionId={threadID}
	pattern := regexp.MustCompile(
		`https://dev\.azure\.com/([^/]+)/([^/]+)/_git/([^/]+)/pullrequest/(\d+)(?:\?.*discussionId=(\d+))?`,
	)

	matches := pattern.FindStringSubmatch(url)
	if matches == nil {
		return nil, fmt.Errorf("invalid Azure DevOps PR URL format")
	}

	prID, _ := strconv.Atoi(matches[4])
	threadID := 0
	if len(matches) > 5 && matches[5] != "" {
		threadID, _ = strconv.Atoi(matches[5])
	}

	return &ParsedURL{
		Organization:  matches[1],
		Project:       matches[2],
		Repository:    matches[3],
		PullRequestID: prID,
		ThreadID:      threadID,
	}, nil
}

func main() {
	// Command line flags
	mockMode := flag.Bool("mock", false, "Use mock data instead of connecting to Azure DevOps")
	urlFlag := flag.String("url", "", "Azure DevOps PR URL (e.g., https://dev.azure.com/org/project/_git/repo/pullrequest/123)")
	org := flag.String("org", "", "Azure DevOps organization")
	project := flag.String("project", "", "Azure DevOps project")
	repo := flag.String("repo", "", "Repository name")
	prID := flag.Int("pr", 0, "Pull Request ID")
	threadID := flag.Int("thread", 0, "Thread ID to view (optional, opens PR view if not specified)")
	flag.Parse()

	// Parse URL if provided
	if *urlFlag != "" {
		parsed, err := parseADOURL(*urlFlag)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error parsing URL: %v\n", err)
			os.Exit(1)
		}
		if *org == "" {
			*org = parsed.Organization
		}
		if *project == "" {
			*project = parsed.Project
		}
		if *repo == "" {
			*repo = parsed.Repository
		}
		if *prID == 0 {
			*prID = parsed.PullRequestID
		}
		if *threadID == 0 && parsed.ThreadID > 0 {
			*threadID = parsed.ThreadID
		}
	}

	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error loading config: %v\n", err)
		os.Exit(1)
	}

	// Use config values as defaults if not provided via flags
	if *org == "" && cfg.Azure.Organization != "" {
		*org = cfg.Azure.Organization
	}
	if *project == "" && cfg.Azure.Project != "" {
		*project = cfg.Azure.Project
	}

	// Validate required parameters
	if !*mockMode && (*org == "" || *project == "" || *repo == "" || *prID == 0) {
		fmt.Fprintf(os.Stderr, "Usage: ado-review --url <PR_URL>\n")
		fmt.Fprintf(os.Stderr, "   or: ado-review --org <org> --project <project> --repo <repo> --pr <id>\n")
		fmt.Fprintf(os.Stderr, "   or: ado-review --mock (for demo mode)\n")
		os.Exit(1)
	}

	// Create provider
	var p provider.Provider
	if *mockMode {
		p = provider.NewMockProvider()
	} else {
		adoProvider, err := ado.NewADOProvider(*org, *project)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error creating ADO provider: %v\n", err)
			fmt.Fprintf(os.Stderr, "Make sure you're logged in with: az login\n")
			os.Exit(1)
		}
		p = adoProvider
	}

	ctx := context.Background()

	// Create TUI options
	opts := tui.Options{
		MockMode:      *mockMode,
		Organization:  *org,
		Project:       *project,
		Repository:    *repo,
		PullRequestID: *prID,
		ThreadID:      *threadID,
	}

	// Decide which view to show
	if *threadID > 0 {
		// Direct thread view
		runThreadView(ctx, cfg, opts, p)
	} else {
		// PR view with thread list
		runPRView(ctx, cfg, opts, p)
	}
}

// runThreadView shows a single thread
func runThreadView(ctx context.Context, cfg *config.Config, opts tui.Options, p provider.Provider) {
	model := tui.NewModel(cfg, opts, p)

	// Load thread data
	thread, err := p.GetThread(ctx, opts.Organization, opts.Project, opts.Repository, opts.PullRequestID, opts.ThreadID)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error loading thread: %v\n", err)
		os.Exit(1)
	}
	model.SetThread(*thread)

	// Run the TUI
	prog := tea.NewProgram(model, tea.WithAltScreen())
	if _, err := prog.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "Error running program: %v\n", err)
		os.Exit(1)
	}
}

// runPRView shows the PR with all threads
func runPRView(ctx context.Context, cfg *config.Config, opts tui.Options, p provider.Provider) {
	model := tui.NewPRViewModel(cfg, opts, p)

	// Load PR data
	pr, err := p.GetPullRequest(ctx, opts.Organization, opts.Project, opts.Repository, opts.PullRequestID)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error loading pull request: %v\n", err)
		os.Exit(1)
	}
	model.SetPullRequest(*pr)

	// Load threads
	threads, err := p.ListThreads(ctx, opts.Organization, opts.Project, opts.Repository, opts.PullRequestID)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error loading threads: %v\n", err)
		os.Exit(1)
	}
	model.SetThreads(threads)

	// Run the TUI
	prog := tea.NewProgram(model, tea.WithAltScreen())
	if _, err := prog.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "Error running program: %v\n", err)
		os.Exit(1)
	}
}
