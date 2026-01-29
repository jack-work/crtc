package ado

import (
	"context"
	"fmt"
	"strings"

	"github.com/jokellih/ado-review/internal/provider"
	"github.com/microsoft/azure-devops-go-api/azuredevops/v7/git"
)

// QueryOptions defines options for querying ADO resources
type QueryOptions struct {
	// Filter by status (for PRs: "active", "abandoned", "completed", "all")
	Status string

	// Filter by author (display name or email)
	Author string

	// Filter by reviewer (display name or email)
	Reviewer string

	// Filter by target branch
	TargetBranch string

	// Filter by source branch
	SourceBranch string

	// Search text (searches titles, descriptions)
	SearchText string

	// Pagination
	Top  int // Max results to return
	Skip int // Results to skip
}

// ThreadQueryOptions defines options for querying threads
type ThreadQueryOptions struct {
	// Filter by status: "active", "fixed", "wontfix", "closed", "pending", "bydesign", "all"
	Status string

	// Filter by author
	Author string

	// Filter by file path
	FilePath string

	// Search in content
	SearchText string

	// Include resolved threads (default: true)
	IncludeResolved bool
}

// QueryClient provides query-style APIs for ADO resources
type QueryClient struct {
	client *Client
}

// NewQueryClient creates a new query client
func NewQueryClient(organization, project string) (*QueryClient, error) {
	client, err := NewClient(organization, project)
	if err != nil {
		return nil, err
	}
	return &QueryClient{client: client}, nil
}

// GetPullRequestByID gets a PR by its ID
func (q *QueryClient) GetPullRequestByID(ctx context.Context, repoID string, prID int) (*provider.PullRequest, error) {
	pr, err := q.client.GetPullRequest(ctx, repoID, prID)
	if err != nil {
		return nil, err
	}

	return &provider.PullRequest{
		ID:          pr.ID,
		Title:       pr.Title,
		Description: pr.Description,
		SourceRef:   pr.SourceRef,
		TargetRef:   pr.TargetRef,
		Author: provider.Author{
			ID:          pr.Author.ID,
			DisplayName: pr.Author.DisplayName,
			Email:       pr.Author.Email,
		},
		Repository: pr.Repository,
	}, nil
}

// GetPullRequestByURL parses a PR URL and retrieves the PR
func (q *QueryClient) GetPullRequestByURL(ctx context.Context, url string) (*provider.PullRequest, error) {
	parsed, err := ParseURL(url)
	if err != nil {
		return nil, err
	}

	// Verify org matches
	if parsed.Organization != q.client.organization {
		return nil, fmt.Errorf("URL organization %q doesn't match client organization %q",
			parsed.Organization, q.client.organization)
	}

	return q.GetPullRequestByID(ctx, parsed.Repository, parsed.PullRequestID)
}

// GetThreadByID gets a thread by its ID
func (q *QueryClient) GetThreadByID(ctx context.Context, repoID string, prID, threadID int) (*provider.Thread, error) {
	thread, err := q.client.GetPullRequestThread(ctx, repoID, prID, threadID)
	if err != nil {
		return nil, err
	}

	return convertThreadToProviderQ(thread), nil
}

// GetCommentByID gets a specific comment from a thread
func (q *QueryClient) GetCommentByID(ctx context.Context, repoID string, prID, threadID, commentID int) (*provider.Comment, error) {
	thread, err := q.client.GetPullRequestThread(ctx, repoID, prID, threadID)
	if err != nil {
		return nil, err
	}

	for _, c := range thread.Comments {
		if c.ID == commentID {
			return convertCommentToProviderQ(&c), nil
		}
	}

	return nil, fmt.Errorf("comment %d not found in thread %d", commentID, threadID)
}

// QueryPullRequests queries PRs with filters
func (q *QueryClient) QueryPullRequests(ctx context.Context, repoID string, opts QueryOptions) ([]provider.PullRequest, error) {
	if err := q.client.refreshTokenIfNeeded(); err != nil {
		return nil, err
	}

	// Build search criteria
	criteria := &git.GitPullRequestSearchCriteria{}

	// Status filter
	switch strings.ToLower(opts.Status) {
	case "active", "":
		status := git.PullRequestStatusValues.Active
		criteria.Status = &status
	case "abandoned":
		status := git.PullRequestStatusValues.Abandoned
		criteria.Status = &status
	case "completed":
		status := git.PullRequestStatusValues.Completed
		criteria.Status = &status
	case "all":
		status := git.PullRequestStatusValues.All
		criteria.Status = &status
	}

	// Branch filters
	if opts.TargetBranch != "" {
		criteria.TargetRefName = &opts.TargetBranch
	}
	if opts.SourceBranch != "" {
		criteria.SourceRefName = &opts.SourceBranch
	}

	// Build args
	args := git.GetPullRequestsArgs{
		RepositoryId:   &repoID,
		Project:        &q.client.project,
		SearchCriteria: criteria,
	}

	if opts.Top > 0 {
		args.Top = &opts.Top
	}
	if opts.Skip > 0 {
		args.Skip = &opts.Skip
	}

	prs, err := q.client.gitClient.GetPullRequests(ctx, args)
	if err != nil {
		return nil, fmt.Errorf("failed to query pull requests: %w", err)
	}

	// Convert and apply additional filters
	result := make([]provider.PullRequest, 0, len(*prs))
	for _, pr := range *prs {
		// Apply author filter
		if opts.Author != "" && pr.CreatedBy != nil {
			authorMatch := false
			if pr.CreatedBy.DisplayName != nil && containsIgnoreCase(*pr.CreatedBy.DisplayName, opts.Author) {
				authorMatch = true
			}
			if pr.CreatedBy.UniqueName != nil && containsIgnoreCase(*pr.CreatedBy.UniqueName, opts.Author) {
				authorMatch = true
			}
			if !authorMatch {
				continue
			}
		}

		// Apply search text filter
		if opts.SearchText != "" {
			textMatch := false
			if pr.Title != nil && containsIgnoreCase(*pr.Title, opts.SearchText) {
				textMatch = true
			}
			if pr.Description != nil && containsIgnoreCase(*pr.Description, opts.SearchText) {
				textMatch = true
			}
			if !textMatch {
				continue
			}
		}

		result = append(result, convertPRToProviderQ(&pr, repoID))
	}

	return result, nil
}

// QueryThreads queries threads with filters
func (q *QueryClient) QueryThreads(ctx context.Context, repoID string, prID int, opts ThreadQueryOptions) ([]provider.Thread, error) {
	threads, err := q.client.GetPullRequestThreads(ctx, repoID, prID)
	if err != nil {
		return nil, err
	}

	result := make([]provider.Thread, 0, len(threads))
	for _, t := range threads {
		// Skip deleted threads
		if t.IsDeleted {
			continue
		}

		// Apply status filter
		if opts.Status != "" && opts.Status != "all" {
			statusMatch := false
			switch strings.ToLower(opts.Status) {
			case "active":
				statusMatch = t.Status == ThreadStatusActive
			case "fixed":
				statusMatch = t.Status == ThreadStatusFixed
			case "wontfix":
				statusMatch = t.Status == ThreadStatusWontFix
			case "closed":
				statusMatch = t.Status == ThreadStatusClosed
			case "pending":
				statusMatch = t.Status == ThreadStatusPending
			case "bydesign":
				statusMatch = t.Status == ThreadStatusByDesign
			}
			if !statusMatch {
				continue
			}
		}

		// Skip resolved if not included
		if !opts.IncludeResolved && isResolvedStatus(t.Status) {
			continue
		}

		// Apply file path filter
		if opts.FilePath != "" {
			if t.ThreadContext == nil || !containsIgnoreCase(t.ThreadContext.FilePath, opts.FilePath) {
				continue
			}
		}

		// Apply author filter
		if opts.Author != "" {
			authorMatch := false
			for _, c := range t.Comments {
				if containsIgnoreCase(c.Author.DisplayName, opts.Author) {
					authorMatch = true
					break
				}
			}
			if !authorMatch {
				continue
			}
		}

		// Apply search text filter
		if opts.SearchText != "" {
			textMatch := false
			for _, c := range t.Comments {
				if containsIgnoreCase(c.Content, opts.SearchText) {
					textMatch = true
					break
				}
			}
			if !textMatch {
				continue
			}
		}

		result = append(result, *convertThreadToProviderQ(&t))
	}

	return result, nil
}

// GetThreadsByFilePath gets all threads on a specific file
func (q *QueryClient) GetThreadsByFilePath(ctx context.Context, repoID string, prID int, filePath string) ([]provider.Thread, error) {
	return q.QueryThreads(ctx, repoID, prID, ThreadQueryOptions{
		FilePath:        filePath,
		IncludeResolved: true,
	})
}

// GetActiveThreads gets only active (unresolved) threads
func (q *QueryClient) GetActiveThreads(ctx context.Context, repoID string, prID int) ([]provider.Thread, error) {
	return q.QueryThreads(ctx, repoID, prID, ThreadQueryOptions{
		Status:          "active",
		IncludeResolved: false,
	})
}

// GetThreadsByAuthor gets threads where the specified author has commented
func (q *QueryClient) GetThreadsByAuthor(ctx context.Context, repoID string, prID int, author string) ([]provider.Thread, error) {
	return q.QueryThreads(ctx, repoID, prID, ThreadQueryOptions{
		Author:          author,
		IncludeResolved: true,
	})
}

// SearchThreads searches thread content
func (q *QueryClient) SearchThreads(ctx context.Context, repoID string, prID int, searchText string) ([]provider.Thread, error) {
	return q.QueryThreads(ctx, repoID, prID, ThreadQueryOptions{
		SearchText:      searchText,
		IncludeResolved: true,
	})
}

// Helper functions

func containsIgnoreCase(s, substr string) bool {
	return strings.Contains(strings.ToLower(s), strings.ToLower(substr))
}

func isResolvedStatus(s ThreadStatus) bool {
	switch s {
	case ThreadStatusFixed, ThreadStatusWontFix, ThreadStatusClosed, ThreadStatusByDesign:
		return true
	default:
		return false
	}
}

func convertPRToProviderQ(pr *git.GitPullRequest, repoName string) provider.PullRequest {
	result := provider.PullRequest{
		Repository: repoName,
	}

	if pr.PullRequestId != nil {
		result.ID = *pr.PullRequestId
	}
	if pr.Title != nil {
		result.Title = *pr.Title
	}
	if pr.Description != nil {
		result.Description = *pr.Description
	}
	if pr.SourceRefName != nil {
		result.SourceRef = *pr.SourceRefName
	}
	if pr.TargetRefName != nil {
		result.TargetRef = *pr.TargetRefName
	}
	if pr.CreatedBy != nil {
		if pr.CreatedBy.Id != nil {
			result.Author.ID = *pr.CreatedBy.Id
		}
		if pr.CreatedBy.DisplayName != nil {
			result.Author.DisplayName = *pr.CreatedBy.DisplayName
		}
		if pr.CreatedBy.UniqueName != nil {
			result.Author.Email = *pr.CreatedBy.UniqueName
		}
	}
	if pr.CreationDate != nil {
		result.CreatedDate = pr.CreationDate.Time
	}
	if pr.IsDraft != nil {
		result.IsDraft = *pr.IsDraft
	}
	if pr.Status != nil {
		result.Status = string(*pr.Status)
	}

	return result
}

func convertThreadToProviderQ(t *Thread) *provider.Thread {
	result := &provider.Thread{
		ID:              t.ID,
		Status:          convertStatusToProviderQ(t.Status),
		PublishedDate:   t.PublishedDate,
		LastUpdatedDate: t.LastUpdatedDate,
		IsDeleted:       t.IsDeleted,
	}

	if t.ThreadContext != nil {
		result.Context = &provider.ThreadContext{
			FilePath:       t.ThreadContext.FilePath,
			RightFileStart: t.ThreadContext.RightFileStart,
			RightFileEnd:   t.ThreadContext.RightFileEnd,
		}
	}

	result.Comments = make([]provider.Comment, 0, len(t.Comments))
	for _, c := range t.Comments {
		result.Comments = append(result.Comments, *convertCommentToProviderQ(&c))
	}

	return result
}

func convertCommentToProviderQ(c *Comment) *provider.Comment {
	return &provider.Comment{
		ID:              c.ID,
		ParentCommentID: c.ParentCommentID,
		Content:         c.Content,
		Author: provider.Author{
			ID:          c.Author.ID,
			DisplayName: c.Author.DisplayName,
			Email:       c.Author.Email,
			AvatarURL:   c.Author.AvatarURL,
		},
		PublishedDate:   c.PublishedDate,
		LastUpdatedDate: c.LastUpdatedDate,
		CommentType:     convertCommentTypeToProviderQ(c.CommentType),
		IsDeleted:       c.IsDeleted,
	}
}

func convertStatusToProviderQ(s ThreadStatus) provider.ThreadStatus {
	switch s {
	case ThreadStatusActive:
		return provider.ThreadStatusActive
	case ThreadStatusFixed:
		return provider.ThreadStatusFixed
	case ThreadStatusWontFix:
		return provider.ThreadStatusWontFix
	case ThreadStatusClosed:
		return provider.ThreadStatusClosed
	case ThreadStatusByDesign:
		return provider.ThreadStatusByDesign
	case ThreadStatusPending:
		return provider.ThreadStatusPending
	default:
		return provider.ThreadStatusUnknown
	}
}

func convertCommentTypeToProviderQ(t CommentType) provider.CommentType {
	switch t {
	case CommentTypeCodeChange:
		return provider.CommentTypeCodeChange
	case CommentTypeSystem:
		return provider.CommentTypeSystem
	default:
		return provider.CommentTypeText
	}
}
