package ado

import (
	"context"
	"fmt"

	"github.com/jokellih/ado-review/internal/provider"
	"github.com/microsoft/azure-devops-go-api/azuredevops/v7/git"
)

// ADOProvider implements provider.Provider using real Azure DevOps API
type ADOProvider struct {
	client      *Client
	currentUser *provider.Author
}

// NewADOProvider creates a new ADO provider
func NewADOProvider(organization, project string) (*ADOProvider, error) {
	client, err := NewClient(organization, project)
	if err != nil {
		return nil, fmt.Errorf("failed to create ADO client: %w", err)
	}

	return &ADOProvider{
		client: client,
	}, nil
}

// Ensure ADOProvider implements Provider
var _ provider.Provider = (*ADOProvider)(nil)

func (p *ADOProvider) ListOrganizations(ctx context.Context) ([]provider.Organization, error) {
	// Azure DevOps API doesn't have a simple "list all my orgs" endpoint
	// Return the configured organization for now
	return []provider.Organization{
		{
			Name: p.client.organization,
			URL:  fmt.Sprintf("https://dev.azure.com/%s", p.client.organization),
		},
	}, nil
}

func (p *ADOProvider) ListRepositories(ctx context.Context, org, project string) ([]provider.Repository, error) {
	if err := p.client.refreshTokenIfNeeded(); err != nil {
		return nil, err
	}

	repos, err := p.client.gitClient.GetRepositories(ctx, git.GetRepositoriesArgs{
		Project: &project,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to list repositories: %w", err)
	}

	result := make([]provider.Repository, 0, len(*repos))
	for _, r := range *repos {
		repo := provider.Repository{
			Project: project,
		}
		if r.Id != nil {
			repo.ID = r.Id.String()
		}
		if r.Name != nil {
			repo.Name = *r.Name
		}
		if r.DefaultBranch != nil {
			repo.DefaultBranch = *r.DefaultBranch
		}
		if r.WebUrl != nil {
			repo.URL = *r.WebUrl
		}
		result = append(result, repo)
	}
	return result, nil
}

func (p *ADOProvider) ListPullRequests(ctx context.Context, org, project, repo string) ([]provider.PullRequest, error) {
	if err := p.client.refreshTokenIfNeeded(); err != nil {
		return nil, err
	}

	// List active PRs by default
	status := git.PullRequestStatusValues.Active
	prs, err := p.client.gitClient.GetPullRequests(ctx, git.GetPullRequestsArgs{
		RepositoryId: &repo,
		Project:      &project,
		SearchCriteria: &git.GitPullRequestSearchCriteria{
			Status: &status,
		},
	})
	if err != nil {
		return nil, fmt.Errorf("failed to list pull requests: %w", err)
	}

	result := make([]provider.PullRequest, 0, len(*prs))
	for _, pr := range *prs {
		result = append(result, convertPullRequestToProvider(&pr, repo))
	}
	return result, nil
}

func (p *ADOProvider) GetPullRequest(ctx context.Context, org, project, repo string, prID int) (*provider.PullRequest, error) {
	pr, err := p.client.GetPullRequest(ctx, repo, prID)
	if err != nil {
		return nil, err
	}

	return &provider.PullRequest{
		ID:          pr.ID,
		Title:       pr.Title,
		Description: pr.Description,
		SourceRef:   pr.SourceRef,
		TargetRef:   pr.TargetRef,
		Author:      provider.Author(pr.Author),
		Repository:  pr.Repository,
	}, nil
}

func (p *ADOProvider) ListThreads(ctx context.Context, org, project, repo string, prID int) ([]provider.Thread, error) {
	threads, err := p.client.GetPullRequestThreads(ctx, repo, prID)
	if err != nil {
		return nil, err
	}

	result := make([]provider.Thread, 0, len(threads))
	for _, t := range threads {
		result = append(result, convertThreadToProvider(&t))
	}
	return result, nil
}

func (p *ADOProvider) GetThread(ctx context.Context, org, project, repo string, prID, threadID int) (*provider.Thread, error) {
	thread, err := p.client.GetPullRequestThread(ctx, repo, prID, threadID)
	if err != nil {
		return nil, err
	}

	providerThread := convertThreadToProvider(thread)
	return &providerThread, nil
}

func (p *ADOProvider) UpdateComment(ctx context.Context, org, project, repo string, prID, threadID, commentID int, content string) (*provider.Comment, error) {
	comment, err := p.client.UpdateComment(ctx, repo, prID, threadID, commentID, content)
	if err != nil {
		return nil, err
	}

	return convertCommentToProvider(comment), nil
}

func (p *ADOProvider) CreateComment(ctx context.Context, org, project, repo string, prID, threadID int, content string, parentCommentID int) (*provider.Comment, error) {
	comment, err := p.client.CreateComment(ctx, repo, prID, threadID, content, parentCommentID)
	if err != nil {
		return nil, err
	}

	return convertCommentToProvider(comment), nil
}

func (p *ADOProvider) DeleteComment(ctx context.Context, org, project, repo string, prID, threadID, commentID int) error {
	return p.client.DeleteComment(ctx, repo, prID, threadID, commentID)
}

func (p *ADOProvider) UpdateThreadStatus(ctx context.Context, org, project, repo string, prID, threadID int, status provider.ThreadStatus) error {
	return p.client.UpdateThreadStatus(ctx, repo, prID, threadID, convertProviderStatusToADO(status))
}

func (p *ADOProvider) GetCurrentUser(ctx context.Context) (*provider.Author, error) {
	if p.currentUser != nil {
		return p.currentUser, nil
	}

	// Get user info from a recent comment or use connection info
	// For now, return a placeholder - Azure DevOps connection profile API requires special setup
	return &provider.Author{
		ID:          "current-user",
		DisplayName: "Current User",
	}, nil
}

// Conversion helpers

func convertPullRequestToProvider(pr *git.GitPullRequest, repoName string) provider.PullRequest {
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
		result.Author = provider.Author{}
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

func convertThreadToProvider(t *Thread) provider.Thread {
	result := provider.Thread{
		ID:              t.ID,
		Status:          convertStatusToProvider(t.Status),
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
		result.Comments = append(result.Comments, *convertCommentToProvider(&c))
	}

	return result
}

func convertCommentToProvider(c *Comment) *provider.Comment {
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
		CommentType:     convertCommentTypeToProvider(c.CommentType),
		IsDeleted:       c.IsDeleted,
	}
}

func convertStatusToProvider(s ThreadStatus) provider.ThreadStatus {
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

func convertProviderStatusToADO(s provider.ThreadStatus) ThreadStatus {
	switch s {
	case provider.ThreadStatusActive:
		return ThreadStatusActive
	case provider.ThreadStatusFixed:
		return ThreadStatusFixed
	case provider.ThreadStatusWontFix:
		return ThreadStatusWontFix
	case provider.ThreadStatusClosed:
		return ThreadStatusClosed
	case provider.ThreadStatusByDesign:
		return ThreadStatusByDesign
	case provider.ThreadStatusPending:
		return ThreadStatusPending
	default:
		return ThreadStatusUnknown
	}
}

func convertCommentTypeToProvider(t CommentType) provider.CommentType {
	switch t {
	case CommentTypeCodeChange:
		return provider.CommentTypeCodeChange
	case CommentTypeSystem:
		return provider.CommentTypeSystem
	default:
		return provider.CommentTypeText
	}
}
