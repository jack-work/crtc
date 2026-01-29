package ado

import (
	"context"
	"fmt"
	"time"

	"github.com/microsoft/azure-devops-go-api/azuredevops/v7"
	"github.com/microsoft/azure-devops-go-api/azuredevops/v7/git"
)

// Client wraps the Azure DevOps API client
type Client struct {
	connection   *azuredevops.Connection
	gitClient    git.Client
	organization string
	project      string
	token        *AzureToken
}

// NewClient creates a new ADO client
func NewClient(organization, project string) (*Client, error) {
	// Get access token
	token, err := GetAccessToken()
	if err != nil {
		return nil, fmt.Errorf("failed to get access token: %w", err)
	}

	// Create connection
	organizationURL := fmt.Sprintf("https://dev.azure.com/%s", organization)
	connection := azuredevops.NewPatConnection(organizationURL, token.AccessToken)

	// Create git client
	ctx := context.Background()
	gitClient, err := git.NewClient(ctx, connection)
	if err != nil {
		return nil, fmt.Errorf("failed to create git client: %w", err)
	}

	return &Client{
		connection:   connection,
		gitClient:    gitClient,
		organization: organization,
		project:      project,
		token:        token,
	}, nil
}

// refreshTokenIfNeeded refreshes the token if it's expired
func (c *Client) refreshTokenIfNeeded() error {
	if c.token.IsExpired() {
		token, err := GetAccessToken()
		if err != nil {
			return err
		}
		c.token = token

		// Recreate connection with new token
		organizationURL := fmt.Sprintf("https://dev.azure.com/%s", c.organization)
		c.connection = azuredevops.NewPatConnection(organizationURL, token.AccessToken)

		ctx := context.Background()
		gitClient, err := git.NewClient(ctx, c.connection)
		if err != nil {
			return err
		}
		c.gitClient = gitClient
	}
	return nil
}

// GetPullRequestThread retrieves a specific thread from a PR
func (c *Client) GetPullRequestThread(ctx context.Context, repoID string, prID int, threadID int) (*Thread, error) {
	if err := c.refreshTokenIfNeeded(); err != nil {
		return nil, err
	}

	thread, err := c.gitClient.GetPullRequestThread(ctx, git.GetPullRequestThreadArgs{
		RepositoryId:   &repoID,
		PullRequestId:  &prID,
		ThreadId:       &threadID,
		Project:        &c.project,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to get thread: %w", err)
	}

	return convertThread(thread), nil
}

// GetPullRequestThreads retrieves all threads from a PR
func (c *Client) GetPullRequestThreads(ctx context.Context, repoID string, prID int) ([]Thread, error) {
	if err := c.refreshTokenIfNeeded(); err != nil {
		return nil, err
	}

	threads, err := c.gitClient.GetThreads(ctx, git.GetThreadsArgs{
		RepositoryId:  &repoID,
		PullRequestId: &prID,
		Project:       &c.project,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to get threads: %w", err)
	}

	result := make([]Thread, 0, len(*threads))
	for _, t := range *threads {
		result = append(result, *convertThread(&t))
	}
	return result, nil
}

// UpdateComment updates the content of a comment
func (c *Client) UpdateComment(ctx context.Context, repoID string, prID int, threadID int, commentID int, content string) (*Comment, error) {
	if err := c.refreshTokenIfNeeded(); err != nil {
		return nil, err
	}

	comment, err := c.gitClient.UpdateComment(ctx, git.UpdateCommentArgs{
		Comment: &git.Comment{
			Content: &content,
		},
		RepositoryId:  &repoID,
		PullRequestId: &prID,
		ThreadId:      &threadID,
		CommentId:     &commentID,
		Project:       &c.project,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to update comment: %w", err)
	}

	return convertComment(comment), nil
}

// CreateComment creates a new comment (reply) in a thread
func (c *Client) CreateComment(ctx context.Context, repoID string, prID int, threadID int, content string, parentCommentID int) (*Comment, error) {
	if err := c.refreshTokenIfNeeded(); err != nil {
		return nil, err
	}

	args := git.CreateCommentArgs{
		Comment: &git.Comment{
			Content: &content,
		},
		RepositoryId:  &repoID,
		PullRequestId: &prID,
		ThreadId:      &threadID,
		Project:       &c.project,
	}

	if parentCommentID > 0 {
		args.Comment.ParentCommentId = &parentCommentID
	}

	comment, err := c.gitClient.CreateComment(ctx, args)
	if err != nil {
		return nil, fmt.Errorf("failed to create comment: %w", err)
	}

	return convertComment(comment), nil
}

// DeleteComment deletes a comment
func (c *Client) DeleteComment(ctx context.Context, repoID string, prID int, threadID int, commentID int) error {
	if err := c.refreshTokenIfNeeded(); err != nil {
		return err
	}

	err := c.gitClient.DeleteComment(ctx, git.DeleteCommentArgs{
		RepositoryId:  &repoID,
		PullRequestId: &prID,
		ThreadId:      &threadID,
		CommentId:     &commentID,
		Project:       &c.project,
	})
	if err != nil {
		return fmt.Errorf("failed to delete comment: %w", err)
	}

	return nil
}

// UpdateThreadStatus updates the status of a thread
func (c *Client) UpdateThreadStatus(ctx context.Context, repoID string, prID int, threadID int, status ThreadStatus) error {
	if err := c.refreshTokenIfNeeded(); err != nil {
		return err
	}

	gitStatus := convertToGitThreadStatus(status)
	_, err := c.gitClient.UpdateThread(ctx, git.UpdateThreadArgs{
		CommentThread: &git.GitPullRequestCommentThread{
			Status: &gitStatus,
		},
		RepositoryId:  &repoID,
		PullRequestId: &prID,
		ThreadId:      &threadID,
		Project:       &c.project,
	})
	if err != nil {
		return fmt.Errorf("failed to update thread status: %w", err)
	}

	return nil
}

// convertThread converts ADO API thread to our domain type
func convertThread(t *git.GitPullRequestCommentThread) *Thread {
	thread := &Thread{
		ID: *t.Id,
	}

	if t.Status != nil {
		thread.Status = convertThreadStatus(*t.Status)
	}

	if t.PublishedDate != nil {
		thread.PublishedDate = t.PublishedDate.Time
	}

	if t.LastUpdatedDate != nil {
		thread.LastUpdatedDate = t.LastUpdatedDate.Time
	}

	if t.IsDeleted != nil {
		thread.IsDeleted = *t.IsDeleted
	}

	if t.ThreadContext != nil {
		thread.ThreadContext = &ThreadContext{}
		if t.ThreadContext.FilePath != nil {
			thread.ThreadContext.FilePath = *t.ThreadContext.FilePath
		}
		if t.ThreadContext.RightFileStart != nil {
			thread.ThreadContext.RightFileStart = *t.ThreadContext.RightFileStart.Line
		}
		if t.ThreadContext.RightFileEnd != nil {
			thread.ThreadContext.RightFileEnd = *t.ThreadContext.RightFileEnd.Line
		}
	}

	if t.Comments != nil {
		thread.Comments = make([]Comment, 0, len(*t.Comments))
		for _, c := range *t.Comments {
			thread.Comments = append(thread.Comments, *convertComment(&c))
		}
	}

	return thread
}

// convertComment converts ADO API comment to our domain type
func convertComment(c *git.Comment) *Comment {
	comment := &Comment{}

	if c.Id != nil {
		comment.ID = *c.Id
	}

	if c.ParentCommentId != nil {
		comment.ParentCommentID = *c.ParentCommentId
	}

	if c.Content != nil {
		comment.Content = *c.Content
	}

	if c.Author != nil {
		comment.Author = Author{}
		if c.Author.Id != nil {
			comment.Author.ID = *c.Author.Id
		}
		if c.Author.DisplayName != nil {
			comment.Author.DisplayName = *c.Author.DisplayName
		}
		if c.Author.UniqueName != nil {
			comment.Author.Email = *c.Author.UniqueName
		}
		if c.Author.ImageUrl != nil {
			comment.Author.AvatarURL = *c.Author.ImageUrl
		}
	}

	if c.PublishedDate != nil {
		comment.PublishedDate = c.PublishedDate.Time
	}

	if c.LastUpdatedDate != nil {
		comment.LastUpdatedDate = c.LastUpdatedDate.Time
	}

	if c.CommentType != nil {
		comment.CommentType = convertCommentType(*c.CommentType)
	}

	if c.IsDeleted != nil {
		comment.IsDeleted = *c.IsDeleted
	}

	return comment
}

// convertThreadStatus converts ADO thread status to our domain type
func convertThreadStatus(s git.CommentThreadStatus) ThreadStatus {
	switch s {
	case git.CommentThreadStatusValues.Active:
		return ThreadStatusActive
	case git.CommentThreadStatusValues.Fixed:
		return ThreadStatusFixed
	case git.CommentThreadStatusValues.WontFix:
		return ThreadStatusWontFix
	case git.CommentThreadStatusValues.Closed:
		return ThreadStatusClosed
	case git.CommentThreadStatusValues.ByDesign:
		return ThreadStatusByDesign
	case git.CommentThreadStatusValues.Pending:
		return ThreadStatusPending
	default:
		return ThreadStatusUnknown
	}
}

// convertToGitThreadStatus converts our domain status to ADO API status
func convertToGitThreadStatus(s ThreadStatus) git.CommentThreadStatus {
	switch s {
	case ThreadStatusActive:
		return git.CommentThreadStatusValues.Active
	case ThreadStatusFixed:
		return git.CommentThreadStatusValues.Fixed
	case ThreadStatusWontFix:
		return git.CommentThreadStatusValues.WontFix
	case ThreadStatusClosed:
		return git.CommentThreadStatusValues.Closed
	case ThreadStatusByDesign:
		return git.CommentThreadStatusValues.ByDesign
	case ThreadStatusPending:
		return git.CommentThreadStatusValues.Pending
	default:
		return git.CommentThreadStatusValues.Unknown
	}
}

// convertCommentType converts ADO comment type to our domain type
func convertCommentType(t git.CommentType) CommentType {
	switch t {
	case git.CommentTypeValues.CodeChange:
		return CommentTypeCodeChange
	case git.CommentTypeValues.System:
		return CommentTypeSystem
	default:
		return CommentTypeText
	}
}

// GetPullRequest retrieves basic info about a pull request
func (c *Client) GetPullRequest(ctx context.Context, repoID string, prID int) (*PullRequest, error) {
	if err := c.refreshTokenIfNeeded(); err != nil {
		return nil, err
	}

	pr, err := c.gitClient.GetPullRequest(ctx, git.GetPullRequestArgs{
		RepositoryId:  &repoID,
		PullRequestId: &prID,
		Project:       &c.project,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to get pull request: %w", err)
	}

	result := &PullRequest{
		ID: *pr.PullRequestId,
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
	if pr.Repository != nil && pr.Repository.Name != nil {
		result.Repository = *pr.Repository.Name
	}
	if pr.CreatedBy != nil {
		result.Author = Author{}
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

	return result, nil
}

// ListRepositories lists all repositories in the project
func (c *Client) ListRepositories(ctx context.Context) ([]string, error) {
	if err := c.refreshTokenIfNeeded(); err != nil {
		return nil, err
	}

	repos, err := c.gitClient.GetRepositories(ctx, git.GetRepositoriesArgs{
		Project: &c.project,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to list repositories: %w", err)
	}

	result := make([]string, 0, len(*repos))
	for _, r := range *repos {
		if r.Name != nil {
			result = append(result, *r.Name)
		}
	}
	return result, nil
}

// Timeout for API operations
func defaultContext() (context.Context, context.CancelFunc) {
	return context.WithTimeout(context.Background(), 30*time.Second)
}
