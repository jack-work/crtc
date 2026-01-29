package ado

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestComment_CanEdit(t *testing.T) {
	tests := []struct {
		name          string
		comment       Comment
		currentUserID string
		expected      bool
	}{
		{
			name: "own comment can edit",
			comment: Comment{
				ID:          1,
				Author:      Author{ID: "user-123"},
				CommentType: CommentTypeText,
				IsDeleted:   false,
			},
			currentUserID: "user-123",
			expected:      true,
		},
		{
			name: "other user's comment cannot edit",
			comment: Comment{
				ID:          1,
				Author:      Author{ID: "user-456"},
				CommentType: CommentTypeText,
				IsDeleted:   false,
			},
			currentUserID: "user-123",
			expected:      false,
		},
		{
			name: "deleted comment cannot edit",
			comment: Comment{
				ID:          1,
				Author:      Author{ID: "user-123"},
				CommentType: CommentTypeText,
				IsDeleted:   true,
			},
			currentUserID: "user-123",
			expected:      false,
		},
		{
			name: "system comment cannot edit",
			comment: Comment{
				ID:          1,
				Author:      Author{ID: "user-123"},
				CommentType: CommentTypeSystem,
				IsDeleted:   false,
			},
			currentUserID: "user-123",
			expected:      false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.comment.CanEdit(tt.currentUserID)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestComment_CanDelete(t *testing.T) {
	comment := Comment{
		ID:          1,
		Author:      Author{ID: "user-123"},
		CommentType: CommentTypeText,
		IsDeleted:   false,
	}

	assert.True(t, comment.CanDelete("user-123"))
	assert.False(t, comment.CanDelete("user-456"))
}

func TestComment_CanReply(t *testing.T) {
	activeComment := Comment{
		ID:        1,
		IsDeleted: false,
	}
	deletedComment := Comment{
		ID:        2,
		IsDeleted: true,
	}

	assert.True(t, activeComment.CanReply())
	assert.False(t, deletedComment.CanReply())
}

func TestThread_GetActiveComments(t *testing.T) {
	thread := Thread{
		Comments: []Comment{
			{ID: 1, IsDeleted: false},
			{ID: 2, IsDeleted: true},
			{ID: 3, IsDeleted: false},
		},
	}

	active := thread.GetActiveComments()
	assert.Len(t, active, 2)
	assert.Equal(t, 1, active[0].ID)
	assert.Equal(t, 3, active[1].ID)
}

func TestThread_GetRootComments(t *testing.T) {
	thread := Thread{
		Comments: []Comment{
			{ID: 1, ParentCommentID: 0, IsDeleted: false},
			{ID: 2, ParentCommentID: 1, IsDeleted: false},
			{ID: 3, ParentCommentID: 0, IsDeleted: false},
			{ID: 4, ParentCommentID: 0, IsDeleted: true},
		},
	}

	roots := thread.GetRootComments()
	assert.Len(t, roots, 2)
	assert.Equal(t, 1, roots[0].ID)
	assert.Equal(t, 3, roots[1].ID)
}

func TestThread_GetReplies(t *testing.T) {
	thread := Thread{
		Comments: []Comment{
			{ID: 1, ParentCommentID: 0, IsDeleted: false},
			{ID: 2, ParentCommentID: 1, IsDeleted: false},
			{ID: 3, ParentCommentID: 1, IsDeleted: false},
			{ID: 4, ParentCommentID: 1, IsDeleted: true},
			{ID: 5, ParentCommentID: 2, IsDeleted: false},
		},
	}

	replies := thread.GetReplies(1)
	assert.Len(t, replies, 2)
	assert.Equal(t, 2, replies[0].ID)
	assert.Equal(t, 3, replies[1].ID)
}

func TestThread_IsResolved(t *testing.T) {
	tests := []struct {
		status   ThreadStatus
		expected bool
	}{
		{ThreadStatusActive, false},
		{ThreadStatusPending, false},
		{ThreadStatusUnknown, false},
		{ThreadStatusFixed, true},
		{ThreadStatusWontFix, true},
		{ThreadStatusClosed, true},
		{ThreadStatusByDesign, true},
	}

	for _, tt := range tests {
		t.Run(tt.status.String(), func(t *testing.T) {
			thread := Thread{Status: tt.status}
			assert.Equal(t, tt.expected, thread.IsResolved())
		})
	}
}

func TestThreadStatus_String(t *testing.T) {
	tests := []struct {
		status   ThreadStatus
		expected string
	}{
		{ThreadStatusUnknown, "Unknown"},
		{ThreadStatusActive, "Active"},
		{ThreadStatusFixed, "Fixed"},
		{ThreadStatusWontFix, "Won't Fix"},
		{ThreadStatusClosed, "Closed"},
		{ThreadStatusByDesign, "By Design"},
		{ThreadStatusPending, "Pending"},
	}

	for _, tt := range tests {
		t.Run(tt.expected, func(t *testing.T) {
			assert.Equal(t, tt.expected, tt.status.String())
		})
	}
}

func TestMockThread(t *testing.T) {
	thread := MockThread()

	assert.Equal(t, 1, thread.ID)
	assert.Equal(t, ThreadStatusActive, thread.Status)
	assert.NotNil(t, thread.ThreadContext)
	assert.Equal(t, "src/components/Button.tsx", thread.ThreadContext.FilePath)
	assert.Len(t, thread.Comments, 5)

	// Verify mock current user owns some comments
	ownComments := 0
	for _, c := range thread.Comments {
		if c.CanEdit(MockCurrentUserID) {
			ownComments++
		}
	}
	assert.Equal(t, 2, ownComments, "Should have 2 editable comments for current user")
}

func TestMockEmptyThread(t *testing.T) {
	thread := MockEmptyThread()

	assert.Equal(t, 2, thread.ID)
	assert.Empty(t, thread.Comments)
}

func TestMockResolvedThread(t *testing.T) {
	thread := MockResolvedThread()

	assert.Equal(t, 3, thread.ID)
	assert.Equal(t, ThreadStatusFixed, thread.Status)
	assert.True(t, thread.IsResolved())
}

func TestMockCurrentUser(t *testing.T) {
	user := MockCurrentUser()

	assert.Equal(t, MockCurrentUserID, user.ID)
	assert.NotEmpty(t, user.DisplayName)
	assert.NotEmpty(t, user.Email)
}

func TestAuthor(t *testing.T) {
	author := Author{
		ID:          "123",
		DisplayName: "John Doe",
		Email:       "john@example.com",
		AvatarURL:   "https://example.com/avatar.png",
	}

	assert.Equal(t, "123", author.ID)
	assert.Equal(t, "John Doe", author.DisplayName)
}

func TestComment_Fields(t *testing.T) {
	now := time.Now()
	comment := Comment{
		ID:              1,
		ParentCommentID: 0,
		Content:         "Test content",
		Author:          Author{ID: "user-1", DisplayName: "Test User"},
		PublishedDate:   now,
		LastUpdatedDate: now,
		CommentType:     CommentTypeText,
		IsDeleted:       false,
	}

	assert.Equal(t, 1, comment.ID)
	assert.Equal(t, 0, comment.ParentCommentID)
	assert.Equal(t, "Test content", comment.Content)
	assert.Equal(t, "Test User", comment.Author.DisplayName)
	assert.Equal(t, CommentTypeText, comment.CommentType)
}
