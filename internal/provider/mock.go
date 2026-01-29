package provider

import (
	"context"
	"time"
)

// MockCurrentUserID is the ID used for the mock current user
const MockCurrentUserID = "user-123"

// MockProvider implements Provider with mock data for testing
type MockProvider struct {
	CurrentUser Author
}

// NewMockProvider creates a new mock provider
func NewMockProvider() *MockProvider {
	return &MockProvider{
		CurrentUser: Author{
			ID:          MockCurrentUserID,
			DisplayName: "Current User",
			Email:       "current.user@example.com",
		},
	}
}

// Ensure MockProvider implements Provider
var _ Provider = (*MockProvider)(nil)

func (m *MockProvider) ListOrganizations(ctx context.Context) ([]Organization, error) {
	return []Organization{
		{Name: "myorg", URL: "https://dev.azure.com/myorg"},
		{Name: "contoso", URL: "https://dev.azure.com/contoso"},
	}, nil
}

func (m *MockProvider) ListRepositories(ctx context.Context, org, project string) ([]Repository, error) {
	return []Repository{
		{ID: "repo-1", Name: "frontend", Project: project, DefaultBranch: "main"},
		{ID: "repo-2", Name: "backend", Project: project, DefaultBranch: "main"},
		{ID: "repo-3", Name: "shared-libs", Project: project, DefaultBranch: "main"},
	}, nil
}

func (m *MockProvider) ListPullRequests(ctx context.Context, org, project, repo string) ([]PullRequest, error) {
	now := time.Now()
	return []PullRequest{
		{
			ID:          101,
			Title:       "Add user authentication",
			Description: "Implements OAuth2 login flow",
			SourceRef:   "feature/auth",
			TargetRef:   "main",
			Author:      Author{ID: "user-456", DisplayName: "Alice Dev"},
			Repository:  repo,
			Status:      "active",
			CreatedDate: now.Add(-48 * time.Hour),
		},
		{
			ID:          102,
			Title:       "Fix button accessibility",
			Description: "Adds ARIA labels and keyboard navigation",
			SourceRef:   "fix/a11y",
			TargetRef:   "main",
			Author:      m.CurrentUser,
			Repository:  repo,
			Status:      "active",
			CreatedDate: now.Add(-24 * time.Hour),
		},
		{
			ID:          103,
			Title:       "Update dependencies",
			Description: "Bump all packages to latest versions",
			SourceRef:   "chore/deps",
			TargetRef:   "main",
			Author:      Author{ID: "user-789", DisplayName: "Bob Maintainer"},
			Repository:  repo,
			Status:      "active",
			CreatedDate: now.Add(-2 * time.Hour),
			IsDraft:     true,
		},
	}, nil
}

func (m *MockProvider) GetPullRequest(ctx context.Context, org, project, repo string, prID int) (*PullRequest, error) {
	prs, _ := m.ListPullRequests(ctx, org, project, repo)
	for _, pr := range prs {
		if pr.ID == prID {
			return &pr, nil
		}
	}
	return &PullRequest{
		ID:          prID,
		Title:       "Mock Pull Request",
		Repository:  repo,
		Author:      m.CurrentUser,
		CreatedDate: time.Now(),
	}, nil
}

func (m *MockProvider) ListThreads(ctx context.Context, org, project, repo string, prID int) ([]Thread, error) {
	now := time.Now()

	reviewer := Author{
		ID:          "user-789",
		DisplayName: "Senior Reviewer",
		Email:       "senior.reviewer@example.com",
	}

	otherUser := Author{
		ID:          "user-456",
		DisplayName: "Other Developer",
		Email:       "other.dev@example.com",
	}

	return []Thread{
		{
			ID:     1,
			Status: ThreadStatusActive,
			Context: &ThreadContext{
				FilePath:       "src/components/Button.tsx",
				RightFileStart: 42,
				RightFileEnd:   45,
			},
			PublishedDate:   now.Add(-2 * time.Hour),
			LastUpdatedDate: now.Add(-10 * time.Minute),
			Comments: []Comment{
				{
					ID:            1,
					Content:       "This button needs better accessibility handling.",
					Author:        reviewer,
					PublishedDate: now.Add(-2 * time.Hour),
					CommentType:   CommentTypeText,
				},
				{
					ID:              2,
					ParentCommentID: 1,
					Content:         "Good point! I'll add the aria attributes.",
					Author:          m.CurrentUser,
					PublishedDate:   now.Add(-1 * time.Hour),
					CommentType:     CommentTypeText,
				},
			},
		},
		{
			ID:     2,
			Status: ThreadStatusFixed,
			Context: &ThreadContext{
				FilePath:       "src/utils/helpers.ts",
				RightFileStart: 15,
				RightFileEnd:   20,
			},
			PublishedDate:   now.Add(-24 * time.Hour),
			LastUpdatedDate: now.Add(-12 * time.Hour),
			Comments: []Comment{
				{
					ID:            3,
					Content:       "Consider using a more descriptive name.",
					Author:        otherUser,
					PublishedDate: now.Add(-24 * time.Hour),
					CommentType:   CommentTypeText,
				},
			},
		},
		{
			ID:              3,
			Status:          ThreadStatusActive,
			PublishedDate:   now.Add(-1 * time.Hour),
			LastUpdatedDate: now.Add(-30 * time.Minute),
			Comments: []Comment{
				{
					ID:            4,
					Content:       "General comment: Great work on this PR!",
					Author:        reviewer,
					PublishedDate: now.Add(-1 * time.Hour),
					CommentType:   CommentTypeText,
				},
			},
		},
	}, nil
}

func (m *MockProvider) GetThread(ctx context.Context, org, project, repo string, prID, threadID int) (*Thread, error) {
	threads, _ := m.ListThreads(ctx, org, project, repo, prID)
	for _, t := range threads {
		if t.ID == threadID {
			return &t, nil
		}
	}

	// Return default mock thread
	return m.getMockThread(), nil
}

func (m *MockProvider) getMockThread() *Thread {
	now := time.Now()

	reviewer := Author{
		ID:          "user-789",
		DisplayName: "Senior Reviewer",
		Email:       "senior.reviewer@example.com",
	}

	otherUser := Author{
		ID:          "user-456",
		DisplayName: "Other Developer",
		Email:       "other.dev@example.com",
	}

	return &Thread{
		ID:     1,
		Status: ThreadStatusActive,
		Context: &ThreadContext{
			FilePath:       "src/components/Button.tsx",
			RightFileStart: 42,
			RightFileEnd:   45,
		},
		PublishedDate:   now.Add(-2 * time.Hour),
		LastUpdatedDate: now.Add(-10 * time.Minute),
		Comments: []Comment{
			{
				ID:            1,
				Content:       "This button component needs better **accessibility** handling.\n\n```tsx\n// Consider adding:\naria-label={label}\nrole=\"button\"\n```\n\nAlso, we should add keyboard navigation support.",
				Author:        reviewer,
				PublishedDate: now.Add(-2 * time.Hour),
				CommentType:   CommentTypeText,
			},
			{
				ID:              2,
				ParentCommentID: 1,
				Content:         "Good point! I'll add the aria attributes.\n\nDo you think we also need `aria-pressed` for toggle buttons?",
				Author:          m.CurrentUser,
				PublishedDate:   now.Add(-1*time.Hour - 30*time.Minute),
				CommentType:     CommentTypeText,
			},
			{
				ID:              3,
				ParentCommentID: 1,
				Content:         "Yes, `aria-pressed` would be great for toggle buttons. Here's a reference:\n\n> The aria-pressed attribute indicates the current \"pressed\" state of toggle buttons.\n\nSee [MDN docs](https://developer.mozilla.org/en-US/docs/Web/Accessibility/ARIA/Attributes/aria-pressed) for more details.",
				Author:          reviewer,
				PublishedDate:   now.Add(-1 * time.Hour),
				CommentType:     CommentTypeText,
			},
			{
				ID:              4,
				ParentCommentID: 1,
				Content:         "I've also noticed the hover state doesn't have enough contrast. The current implementation:\n\n```css\n.button:hover {\n  background: #f0f0f0;\n  color: #666;\n}\n```\n\nShould probably use darker colors for WCAG compliance.",
				Author:          otherUser,
				PublishedDate:   now.Add(-45 * time.Minute),
				CommentType:     CommentTypeText,
			},
			{
				ID:              5,
				ParentCommentID: 4,
				Content:         "Agreed! I'll update the contrast ratio. Thanks for catching that.\n\n- [ ] Update hover background\n- [ ] Update hover text color\n- [ ] Run contrast checker",
				Author:          m.CurrentUser,
				PublishedDate:   now.Add(-30 * time.Minute),
				CommentType:     CommentTypeText,
			},
		},
	}
}

func (m *MockProvider) UpdateComment(ctx context.Context, org, project, repo string, prID, threadID, commentID int, content string) (*Comment, error) {
	return &Comment{
		ID:              commentID,
		Content:         content,
		Author:          m.CurrentUser,
		LastUpdatedDate: time.Now(),
		CommentType:     CommentTypeText,
	}, nil
}

func (m *MockProvider) CreateComment(ctx context.Context, org, project, repo string, prID, threadID int, content string, parentCommentID int) (*Comment, error) {
	return &Comment{
		ID:              100, // New comment ID
		ParentCommentID: parentCommentID,
		Content:         content,
		Author:          m.CurrentUser,
		PublishedDate:   time.Now(),
		CommentType:     CommentTypeText,
	}, nil
}

func (m *MockProvider) DeleteComment(ctx context.Context, org, project, repo string, prID, threadID, commentID int) error {
	return nil
}

func (m *MockProvider) UpdateThreadStatus(ctx context.Context, org, project, repo string, prID, threadID int, status ThreadStatus) error {
	return nil
}

func (m *MockProvider) GetCurrentUser(ctx context.Context) (*Author, error) {
	return &m.CurrentUser, nil
}
