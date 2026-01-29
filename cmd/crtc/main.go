package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"regexp"
	"strconv"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/jack-work/crtc/internal/ado"
	"github.com/jack-work/crtc/internal/config"
	"github.com/jack-work/crtc/internal/provider"
	"github.com/jack-work/crtc/internal/telemetry"
	"github.com/jack-work/crtc/internal/tui"
)

const version = "0.1.0"

// ParsedURL holds components parsed from an Azure DevOps PR URL
type ParsedURL struct {
	Organization  string
	Project       string
	Repository    string
	PullRequestID int
	ThreadID      int
}

// parseADOURL extracts components from an Azure DevOps PR URL
func parseADOURL(url string) (*ParsedURL, error) {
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
	urlFlag := flag.String("url", "", "Azure DevOps PR URL")
	org := flag.String("org", "", "Azure DevOps organization")
	project := flag.String("project", "", "Azure DevOps project")
	repo := flag.String("repo", "", "Repository name")
	prID := flag.Int("pr", 0, "Pull Request ID")
	threadID := flag.Int("thread", 0, "Thread ID to view")
	explore := flag.Bool("explore", false, "Start in explorer mode to browse PRs")
	trace := flag.Bool("trace", false, "Enable tracing (writes to ~/.crtc/traces/)")
	showVersion := flag.Bool("version", false, "Show version and exit")
	showTraces := flag.Bool("show-traces", false, "Show recent trace file location and exit")
	flag.Parse()

	// Version flag
	if *showVersion {
		fmt.Printf("CRTC (Code Review Terminal Client) v%s\n", version)
		os.Exit(0)
	}

	// Initialize telemetry
	if err := telemetry.Init(*trace); err != nil {
		fmt.Fprintf(os.Stderr, "Warning: Failed to initialize telemetry: %v\n", err)
	}
	defer telemetry.Close()

	// Show traces flag
	if *showTraces {
		logPath := telemetry.GetLogPath()
		if logPath == "" {
			fmt.Println("No trace file (tracing not enabled). Use --trace to enable.")
		} else {
			fmt.Printf("Trace file: %s\n", logPath)
		}
		os.Exit(0)
	}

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
	if !*mockMode && (*org == "" || *project == "") {
		fmt.Fprintf(os.Stderr, "CRTC - Code Review Terminal Client v%s\n\n", version)
		fmt.Fprintf(os.Stderr, "Usage:\n")
		fmt.Fprintf(os.Stderr, "  crtc --explore --org <org> --project <project>    # Browse PRs\n")
		fmt.Fprintf(os.Stderr, "  crtc --url <PR_URL>                               # Open specific PR\n")
		fmt.Fprintf(os.Stderr, "  crtc --org <org> --project <project> --repo <repo> --pr <id>\n")
		fmt.Fprintf(os.Stderr, "  crtc --mock                                       # Demo mode\n")
		fmt.Fprintf(os.Stderr, "\nOptions:\n")
		fmt.Fprintf(os.Stderr, "  --trace         Enable tracing to ~/.crtc/traces/\n")
		fmt.Fprintf(os.Stderr, "  --show-traces   Show trace file location\n")
		fmt.Fprintf(os.Stderr, "  --version       Show version\n")
		os.Exit(1)
	}

	// Create provider
	var p provider.Provider
	if *mockMode {
		p = provider.NewMockProvider()
	} else {
		span, _ := telemetry.StartNetworkSpan(context.Background(), "CreateADOProvider", map[string]interface{}{
			"org":     *org,
			"project": *project,
		})
		adoProvider, err := ado.NewADOProvider(*org, *project)
		span.End()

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
	if *explore || (*repo == "" && *prID == 0) {
		// Explorer mode - browse repos and PRs
		runExplorer(ctx, cfg, opts, p, *trace)
	} else if *threadID > 0 {
		// Direct thread view
		runThreadView(ctx, cfg, opts, p)
	} else if *prID > 0 {
		// PR view with thread list
		runPRView(ctx, cfg, opts, p)
	} else {
		// Default to explorer
		runExplorer(ctx, cfg, opts, p, *trace)
	}
}

// runExplorer shows the PR explorer
func runExplorer(ctx context.Context, cfg *config.Config, opts tui.Options, p provider.Provider, traceEnabled bool) {
	model := tui.NewExplorerModel(cfg, opts, p)

	prog := tea.NewProgram(model, tea.WithAltScreen())
	if _, err := prog.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "Error running program: %v\n", err)
		os.Exit(1)
	}

	// Print trace stats if tracing was enabled
	if traceEnabled {
		stats := telemetry.GetNetworkStats()
		if stats != nil {
			totalReqs, _ := stats["total_requests"].(int64)
			if totalReqs > 0 {
				fmt.Printf("\n📊 Session Stats:\n")
				fmt.Printf("   Network requests: %d\n", totalReqs)
				fmt.Printf("   Total time: %s\n", stats["total_time"])
				fmt.Printf("   Avg time: %s\n", stats["avg_time"])
				if slowest, ok := stats["slowest_operation"].(string); ok && slowest != "" {
					fmt.Printf("   Slowest: %s (%s)\n", slowest, stats["slowest_time"])
				}
				fmt.Printf("   Trace file: %s\n", telemetry.GetLogPath())
			}
		}
	}
}

// runThreadView shows a single thread
func runThreadView(ctx context.Context, cfg *config.Config, opts tui.Options, p provider.Provider) {
	span, ctx := telemetry.StartNetworkSpan(ctx, "LoadThread", map[string]interface{}{
		"pr_id":     opts.PullRequestID,
		"thread_id": opts.ThreadID,
	})

	model := tui.NewModel(cfg, opts, p)

	thread, err := p.GetThread(ctx, opts.Organization, opts.Project, opts.Repository, opts.PullRequestID, opts.ThreadID)
	span.End()

	if err != nil {
		fmt.Fprintf(os.Stderr, "Error loading thread: %v\n", err)
		os.Exit(1)
	}
	model.SetThread(*thread)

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
	span, ctx := telemetry.StartNetworkSpan(ctx, "LoadPullRequest", map[string]interface{}{
		"pr_id": opts.PullRequestID,
	})
	pr, err := p.GetPullRequest(ctx, opts.Organization, opts.Project, opts.Repository, opts.PullRequestID)
	span.End()

	if err != nil {
		fmt.Fprintf(os.Stderr, "Error loading pull request: %v\n", err)
		os.Exit(1)
	}
	model.SetPullRequest(*pr)

	// Load threads
	span, ctx = telemetry.StartNetworkSpan(ctx, "LoadThreads", map[string]interface{}{
		"pr_id": opts.PullRequestID,
	})
	threads, err := p.ListThreads(ctx, opts.Organization, opts.Project, opts.Repository, opts.PullRequestID)
	span.End()

	if err != nil {
		fmt.Fprintf(os.Stderr, "Error loading threads: %v\n", err)
		os.Exit(1)
	}
	model.SetThreads(threads)

	prog := tea.NewProgram(model, tea.WithAltScreen())
	if _, err := prog.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "Error running program: %v\n", err)
		os.Exit(1)
	}
}
