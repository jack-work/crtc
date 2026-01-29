package ado

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParseURL(t *testing.T) {
	tests := []struct {
		name     string
		url      string
		expected *ParsedURL
		wantErr  bool
	}{
		{
			name: "basic dev.azure.com PR URL",
			url:  "https://dev.azure.com/msazure/OneAgile/_git/PowerApps-Orchard/pullrequest/14384464",
			expected: &ParsedURL{
				Organization:  "msazure",
				Project:       "OneAgile",
				Repository:    "PowerApps-Orchard",
				PullRequestID: 14384464,
			},
		},
		{
			name: "dev.azure.com PR URL with discussionId",
			url:  "https://dev.azure.com/msazure/OneAgile/_git/PowerApps-Orchard/pullrequest/14384464?_a=files&discussionId=224990213",
			expected: &ParsedURL{
				Organization:  "msazure",
				Project:       "OneAgile",
				Repository:    "PowerApps-Orchard",
				PullRequestID: 14384464,
				ThreadID:      224990213,
			},
		},
		{
			name: "dev.azure.com PR URL with discussionId and commentId",
			url:  "https://dev.azure.com/msazure/OneAgile/_git/PowerApps-Orchard/pullrequest/14384464?_a=files&discussionId=224990213&commentId=123456",
			expected: &ParsedURL{
				Organization:  "msazure",
				Project:       "OneAgile",
				Repository:    "PowerApps-Orchard",
				PullRequestID: 14384464,
				ThreadID:      224990213,
				CommentID:     123456,
			},
		},
		{
			name: "dev.azure.com PR URL with path and discussionId",
			url:  "https://dev.azure.com/msazure/OneAgile/_git/PowerApps-Orchard/pullrequest/14384464?_a=files&path=/src/File.cs&discussionId=224990213",
			expected: &ParsedURL{
				Organization:  "msazure",
				Project:       "OneAgile",
				Repository:    "PowerApps-Orchard",
				PullRequestID: 14384464,
				ThreadID:      224990213,
				FilePath:      "/src/File.cs",
			},
		},
		{
			name: "visualstudio.com PR URL",
			url:  "https://contoso.visualstudio.com/MyProject/_git/MyRepo/pullrequest/42",
			expected: &ParsedURL{
				Organization:  "contoso",
				Project:       "MyProject",
				Repository:    "MyRepo",
				PullRequestID: 42,
			},
		},
		{
			name:    "invalid URL",
			url:     "https://github.com/user/repo/pull/123",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			parsed, err := ParseURL(tt.url)

			if tt.wantErr {
				assert.Error(t, err)
				return
			}

			require.NoError(t, err)
			assert.Equal(t, tt.expected.Organization, parsed.Organization)
			assert.Equal(t, tt.expected.Project, parsed.Project)
			assert.Equal(t, tt.expected.Repository, parsed.Repository)
			assert.Equal(t, tt.expected.PullRequestID, parsed.PullRequestID)
			assert.Equal(t, tt.expected.ThreadID, parsed.ThreadID)
			assert.Equal(t, tt.expected.CommentID, parsed.CommentID)
			if tt.expected.FilePath != "" {
				assert.Equal(t, tt.expected.FilePath, parsed.FilePath)
			}
		})
	}
}

func TestBuildPRURL(t *testing.T) {
	url := BuildPRURL("msazure", "OneAgile", "PowerApps-Orchard", 14384464)
	assert.Equal(t, "https://dev.azure.com/msazure/OneAgile/_git/PowerApps-Orchard/pullrequest/14384464", url)
}

func TestBuildThreadURL(t *testing.T) {
	url := BuildThreadURL("msazure", "OneAgile", "PowerApps-Orchard", 14384464, 224990213)
	assert.Contains(t, url, "discussionId=224990213")
}

func TestBuildCommentURL(t *testing.T) {
	url := BuildCommentURL("msazure", "OneAgile", "PowerApps-Orchard", 14384464, 224990213, 123456)
	assert.Contains(t, url, "discussionId=224990213")
	assert.Contains(t, url, "commentId=123456")
}
