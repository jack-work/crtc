package ado

import (
	"time"
)

// MockCurrentUserID is the ID used for the mock current user
const MockCurrentUserID = "user-123"

// MockCurrentUser returns a mock current user for testing
func MockCurrentUser() Author {
	return Author{
		ID:          MockCurrentUserID,
		DisplayName: "Current User",
		Email:       "current.user@example.com",
		AvatarURL:   "",
	}
}

// MockThread returns a sample thread with comments for testing
func MockThread() Thread {
	now := time.Now()

	currentUser := MockCurrentUser()

	otherUser := Author{
		ID:          "user-456",
		DisplayName: "Other Developer",
		Email:       "other.dev@example.com",
		AvatarURL:   "",
	}

	reviewer := Author{
		ID:          "user-789",
		DisplayName: "Senior Reviewer",
		Email:       "senior.reviewer@example.com",
		AvatarURL:   "",
	}

	return Thread{
		ID:     1,
		Status: ThreadStatusActive,
		ThreadContext: &ThreadContext{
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
				Author:          currentUser,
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
				Author:          currentUser,
				PublishedDate:   now.Add(-30 * time.Minute),
				CommentType:     CommentTypeText,
			},
		},
	}
}

// MockEmptyThread returns an empty thread for edge case testing
func MockEmptyThread() Thread {
	now := time.Now()

	return Thread{
		ID:              2,
		Status:          ThreadStatusActive,
		PublishedDate:   now,
		LastUpdatedDate: now,
		Comments:        []Comment{},
	}
}

// MockResolvedThread returns a resolved thread for testing
func MockResolvedThread() Thread {
	now := time.Now()

	user := Author{
		ID:          "user-999",
		DisplayName: "Resolver",
		Email:       "resolver@example.com",
	}

	return Thread{
		ID:              3,
		Status:          ThreadStatusFixed,
		PublishedDate:   now.Add(-24 * time.Hour),
		LastUpdatedDate: now.Add(-1 * time.Hour),
		Comments: []Comment{
			{
				ID:            1,
				Content:       "Fixed the issue as discussed.",
				Author:        user,
				PublishedDate: now.Add(-24 * time.Hour),
				CommentType:   CommentTypeText,
			},
		},
	}
}
