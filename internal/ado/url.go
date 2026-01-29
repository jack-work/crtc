package ado

import (
	"fmt"
	"regexp"
	"strconv"
)

// ParsedURL holds components parsed from an Azure DevOps PR URL
type ParsedURL struct {
	Organization  string
	Project       string
	Repository    string
	PullRequestID int
	ThreadID      int
	CommentID     int
	FilePath      string
}

// ParseURL extracts components from various Azure DevOps URL formats
// Supports:
//   - https://dev.azure.com/{org}/{project}/_git/{repo}/pullrequest/{prID}
//   - https://dev.azure.com/{org}/{project}/_git/{repo}/pullrequest/{prID}?discussionId={threadID}
//   - https://dev.azure.com/{org}/{project}/_git/{repo}/pullrequest/{prID}?_a=files&path={path}&discussionId={threadID}&commentId={commentID}
//   - https://{org}.visualstudio.com/{project}/_git/{repo}/pullrequest/{prID}
func ParseURL(url string) (*ParsedURL, error) {
	// Try dev.azure.com format
	if parsed := parseDevAzureURL(url); parsed != nil {
		return parsed, nil
	}

	// Try visualstudio.com format
	if parsed := parseVisualStudioURL(url); parsed != nil {
		return parsed, nil
	}

	return nil, fmt.Errorf("unrecognized Azure DevOps URL format: %s", url)
}

func parseDevAzureURL(url string) *ParsedURL {
	// Pattern: https://dev.azure.com/{org}/{project}/_git/{repo}/pullrequest/{prID}?...
	pattern := regexp.MustCompile(
		`https://dev\.azure\.com/([^/]+)/([^/]+)/_git/([^/]+)/pullrequest/(\d+)`,
	)

	matches := pattern.FindStringSubmatch(url)
	if matches == nil {
		return nil
	}

	prID, _ := strconv.Atoi(matches[4])
	parsed := &ParsedURL{
		Organization:  matches[1],
		Project:       matches[2],
		Repository:    matches[3],
		PullRequestID: prID,
	}

	// Extract optional query parameters
	extractQueryParams(url, parsed)

	return parsed
}

func parseVisualStudioURL(url string) *ParsedURL {
	// Pattern: https://{org}.visualstudio.com/{project}/_git/{repo}/pullrequest/{prID}
	pattern := regexp.MustCompile(
		`https://([^.]+)\.visualstudio\.com/([^/]+)/_git/([^/]+)/pullrequest/(\d+)`,
	)

	matches := pattern.FindStringSubmatch(url)
	if matches == nil {
		return nil
	}

	prID, _ := strconv.Atoi(matches[4])
	parsed := &ParsedURL{
		Organization:  matches[1],
		Project:       matches[2],
		Repository:    matches[3],
		PullRequestID: prID,
	}

	extractQueryParams(url, parsed)

	return parsed
}

func extractQueryParams(url string, parsed *ParsedURL) {
	// Extract discussionId (threadID)
	threadPattern := regexp.MustCompile(`discussionId=(\d+)`)
	if matches := threadPattern.FindStringSubmatch(url); matches != nil {
		parsed.ThreadID, _ = strconv.Atoi(matches[1])
	}

	// Extract commentId
	commentPattern := regexp.MustCompile(`commentId=(\d+)`)
	if matches := commentPattern.FindStringSubmatch(url); matches != nil {
		parsed.CommentID, _ = strconv.Atoi(matches[1])
	}

	// Extract file path
	pathPattern := regexp.MustCompile(`path=([^&]+)`)
	if matches := pathPattern.FindStringSubmatch(url); matches != nil {
		parsed.FilePath = matches[1]
	}
}

// BuildPRURL constructs a PR URL from components
func BuildPRURL(org, project, repo string, prID int) string {
	return fmt.Sprintf("https://dev.azure.com/%s/%s/_git/%s/pullrequest/%d", org, project, repo, prID)
}

// BuildThreadURL constructs a thread URL from components
func BuildThreadURL(org, project, repo string, prID, threadID int) string {
	return fmt.Sprintf("https://dev.azure.com/%s/%s/_git/%s/pullrequest/%d?_a=files&discussionId=%d",
		org, project, repo, prID, threadID)
}

// BuildCommentURL constructs a comment URL from components
func BuildCommentURL(org, project, repo string, prID, threadID, commentID int) string {
	return fmt.Sprintf("https://dev.azure.com/%s/%s/_git/%s/pullrequest/%d?_a=files&discussionId=%d&commentId=%d",
		org, project, repo, prID, threadID, commentID)
}

// BuildFileThreadURL constructs a URL for a thread on a specific file
func BuildFileThreadURL(org, project, repo string, prID int, filePath string, threadID int) string {
	return fmt.Sprintf("https://dev.azure.com/%s/%s/_git/%s/pullrequest/%d?_a=files&path=%s&discussionId=%d",
		org, project, repo, prID, filePath, threadID)
}
