// Package provider defines interfaces and implementations for accessing Azure DevOps data.
// It follows the provider pattern to abstract data access from the UI layer.
package provider

import (
	"context"
	"fmt"
	"time"
)

// Organization represents an Azure DevOps organization
type Organization struct {
	Name string
	URL  string
}

// Repository represents a Git repository
type Repository struct {
	ID           string
	Name         string
	Project      string
	DefaultBranch string
	URL          string
}

// PullRequest represents a pull request with summary info
type PullRequest struct {
	ID          int
	Title       string
	Description string
	SourceRef   string
	TargetRef   string
	Author      Author
	Repository  string
	Status      string
	CreatedDate time.Time
	IsDraft     bool
}

// Author represents a user
type Author struct {
	ID          string
	DisplayName string
	Email       string
	AvatarURL   string
}

// Thread represents a comment thread
type Thread struct {
	ID              int
	Status          ThreadStatus
	Comments        []Comment
	Context         *ThreadContext
	PublishedDate   time.Time
	LastUpdatedDate time.Time
	IsDeleted       bool
}

// ThreadContext represents the code location of a thread
type ThreadContext struct {
	FilePath       string
	LeftFileStart  int
	LeftFileEnd    int
	RightFileStart int
	RightFileEnd   int
}

// Comment represents a single comment
type Comment struct {
	ID              int
	ParentCommentID int
	Content         string
	Author          Author
	PublishedDate   time.Time
	LastUpdatedDate time.Time
	CommentType     CommentType
	IsDeleted       bool
}

// ThreadStatus represents the status of a comment thread
type ThreadStatus int

const (
	ThreadStatusUnknown ThreadStatus = iota
	ThreadStatusActive
	ThreadStatusFixed
	ThreadStatusWontFix
	ThreadStatusClosed
	ThreadStatusByDesign
	ThreadStatusPending
)

func (s ThreadStatus) String() string {
	switch s {
	case ThreadStatusActive:
		return "Active"
	case ThreadStatusFixed:
		return "Fixed"
	case ThreadStatusWontFix:
		return "Won't Fix"
	case ThreadStatusClosed:
		return "Closed"
	case ThreadStatusByDesign:
		return "By Design"
	case ThreadStatusPending:
		return "Pending"
	default:
		return "Unknown"
	}
}

// IsResolved returns true if the thread is in a resolved state
func (s ThreadStatus) IsResolved() bool {
	switch s {
	case ThreadStatusFixed, ThreadStatusWontFix, ThreadStatusClosed, ThreadStatusByDesign:
		return true
	default:
		return false
	}
}

// CommentType represents the type of comment
type CommentType int

const (
	CommentTypeText CommentType = iota
	CommentTypeCodeChange
	CommentTypeSystem
)

// CanEdit checks if the given user can edit a comment
func (c *Comment) CanEdit(currentUserID string) bool {
	if c.IsDeleted {
		return false
	}
	if c.CommentType == CommentTypeSystem {
		return false
	}
	return c.Author.ID == currentUserID
}

// CanDelete checks if the given user can delete a comment
func (c *Comment) CanDelete(currentUserID string) bool {
	return c.CanEdit(currentUserID)
}

// CanReply checks if a reply can be added to this comment
func (c *Comment) CanReply() bool {
	return !c.IsDeleted
}

// GetActiveComments returns all non-deleted comments
func (t *Thread) GetActiveComments() []Comment {
	var active []Comment
	for _, c := range t.Comments {
		if !c.IsDeleted {
			active = append(active, c)
		}
	}
	return active
}

// CommentURL generates the URL for a specific comment
func CommentURL(org, project, repo string, prID, threadID, commentID int) string {
	return fmt.Sprintf(
		"https://dev.azure.com/%s/%s/_git/%s/pullrequest/%d?_a=files&discussionId=%d&commentId=%d",
		org, project, repo, prID, threadID, commentID,
	)
}

// ThreadURL generates the URL for a thread
func ThreadURL(org, project, repo string, prID, threadID int) string {
	return fmt.Sprintf(
		"https://dev.azure.com/%s/%s/_git/%s/pullrequest/%d?_a=files&discussionId=%d",
		org, project, repo, prID, threadID,
	)
}

// Provider defines the interface for accessing Azure DevOps data
type Provider interface {
	// Organization/Project level
	ListOrganizations(ctx context.Context) ([]Organization, error)
	ListRepositories(ctx context.Context, org, project string) ([]Repository, error)

	// Pull Request level
	ListPullRequests(ctx context.Context, org, project, repo string) ([]PullRequest, error)
	GetPullRequest(ctx context.Context, org, project, repo string, prID int) (*PullRequest, error)

	// Thread level
	ListThreads(ctx context.Context, org, project, repo string, prID int) ([]Thread, error)
	GetThread(ctx context.Context, org, project, repo string, prID, threadID int) (*Thread, error)

	// Comment operations
	UpdateComment(ctx context.Context, org, project, repo string, prID, threadID, commentID int, content string) (*Comment, error)
	CreateComment(ctx context.Context, org, project, repo string, prID, threadID int, content string, parentCommentID int) (*Comment, error)
	DeleteComment(ctx context.Context, org, project, repo string, prID, threadID, commentID int) error

	// Thread status
	UpdateThreadStatus(ctx context.Context, org, project, repo string, prID, threadID int, status ThreadStatus) error

	// User info
	GetCurrentUser(ctx context.Context) (*Author, error)
}

// ProviderConfig holds configuration for creating a provider
type ProviderConfig struct {
	Organization string
	Project      string
}
