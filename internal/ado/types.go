package ado

import (
	"time"
)

// Author represents a user who authored a comment
type Author struct {
	ID          string `json:"id"`
	DisplayName string `json:"displayName"`
	Email       string `json:"email"`
	AvatarURL   string `json:"avatarUrl"`
}

// CommentType represents the type of comment
type CommentType int

const (
	CommentTypeText CommentType = iota
	CommentTypeCodeChange
	CommentTypeSystem
)

// Comment represents a single comment in a thread
type Comment struct {
	ID              int         `json:"id"`
	ParentCommentID int         `json:"parentCommentId"`
	Content         string      `json:"content"`
	Author          Author      `json:"author"`
	PublishedDate   time.Time   `json:"publishedDate"`
	LastUpdatedDate time.Time   `json:"lastUpdatedDate"`
	CommentType     CommentType `json:"commentType"`
	IsDeleted       bool        `json:"isDeleted"`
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

// ThreadContext represents the code context of a thread
type ThreadContext struct {
	FilePath       string `json:"filePath"`
	LeftFileStart  int    `json:"leftFileStart"`
	LeftFileEnd    int    `json:"leftFileEnd"`
	RightFileStart int    `json:"rightFileStart"`
	RightFileEnd   int    `json:"rightFileEnd"`
}

// Thread represents a comment thread on a pull request
type Thread struct {
	ID              int           `json:"id"`
	Status          ThreadStatus  `json:"status"`
	Comments        []Comment     `json:"comments"`
	ThreadContext   *ThreadContext `json:"threadContext"`
	PublishedDate   time.Time     `json:"publishedDate"`
	LastUpdatedDate time.Time     `json:"lastUpdatedDate"`
	IsDeleted       bool          `json:"isDeleted"`
}

// PullRequest represents a pull request with basic info
type PullRequest struct {
	ID          int    `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description"`
	SourceRef   string `json:"sourceRef"`
	TargetRef   string `json:"targetRef"`
	Author      Author `json:"author"`
	Repository  string `json:"repository"`
}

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

// GetRootComments returns only the root-level comments (not replies)
func (t *Thread) GetRootComments() []Comment {
	var roots []Comment
	for _, c := range t.Comments {
		if c.ParentCommentID == 0 && !c.IsDeleted {
			roots = append(roots, c)
		}
	}
	return roots
}

// GetReplies returns replies to a specific comment
func (t *Thread) GetReplies(commentID int) []Comment {
	var replies []Comment
	for _, c := range t.Comments {
		if c.ParentCommentID == commentID && !c.IsDeleted {
			replies = append(replies, c)
		}
	}
	return replies
}

// GetActiveComments returns all non-deleted comments in order
func (t *Thread) GetActiveComments() []Comment {
	var active []Comment
	for _, c := range t.Comments {
		if !c.IsDeleted {
			active = append(active, c)
		}
	}
	return active
}

// IsResolved checks if the thread is in a resolved state
func (t *Thread) IsResolved() bool {
	switch t.Status {
	case ThreadStatusFixed, ThreadStatusWontFix, ThreadStatusClosed, ThreadStatusByDesign:
		return true
	default:
		return false
	}
}
