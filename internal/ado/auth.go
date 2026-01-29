package ado

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os/exec"
	"strings"
	"time"
)

// AzureToken represents an Azure access token
type AzureToken struct {
	AccessToken string    `json:"accessToken"`
	ExpiresOn   time.Time `json:"expiresOn"`
	TokenType   string    `json:"tokenType"`
}

// azTokenResponse is the JSON response from az account get-access-token
type azTokenResponse struct {
	AccessToken string `json:"accessToken"`
	ExpiresOn   string `json:"expiresOn"`
	TokenType   string `json:"tokenType"`
}

// GetAccessToken retrieves an access token using the Azure CLI
// Requires the user to be logged in via `az login`
func GetAccessToken() (*AzureToken, error) {
	// Azure DevOps resource ID
	resource := "499b84ac-1321-427f-aa17-267ca6975798"

	cmd := exec.Command("az", "account", "get-access-token", "--resource", resource, "--output", "json")
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		errMsg := strings.TrimSpace(stderr.String())
		if errMsg == "" {
			errMsg = err.Error()
		}
		return nil, fmt.Errorf("failed to get access token: %s", errMsg)
	}

	var resp azTokenResponse
	if err := json.Unmarshal(stdout.Bytes(), &resp); err != nil {
		return nil, fmt.Errorf("failed to parse token response: %w", err)
	}

	// Parse expiration time
	expiresOn, err := parseAzureTime(resp.ExpiresOn)
	if err != nil {
		// If parsing fails, set expiration to 1 hour from now
		expiresOn = time.Now().Add(1 * time.Hour)
	}

	return &AzureToken{
		AccessToken: resp.AccessToken,
		ExpiresOn:   expiresOn,
		TokenType:   resp.TokenType,
	}, nil
}

// parseAzureTime parses the Azure CLI time format
func parseAzureTime(s string) (time.Time, error) {
	// Azure CLI returns time in format like "2024-01-15 10:30:00.000000"
	layouts := []string{
		"2006-01-02 15:04:05.000000",
		"2006-01-02T15:04:05.000000Z",
		"2006-01-02T15:04:05Z",
		time.RFC3339,
	}

	for _, layout := range layouts {
		if t, err := time.Parse(layout, s); err == nil {
			return t, nil
		}
	}

	return time.Time{}, fmt.Errorf("unable to parse time: %s", s)
}

// IsExpired checks if the token is expired or about to expire
func (t *AzureToken) IsExpired() bool {
	// Consider expired if less than 5 minutes remaining
	return time.Now().Add(5 * time.Minute).After(t.ExpiresOn)
}

// AuthorizationHeader returns the Authorization header value
func (t *AzureToken) AuthorizationHeader() string {
	return fmt.Sprintf("Bearer %s", t.AccessToken)
}

// CheckAzureCLI verifies that the Azure CLI is installed and logged in
func CheckAzureCLI() error {
	// Check if az command exists
	_, err := exec.LookPath("az")
	if err != nil {
		return fmt.Errorf("Azure CLI not found. Install it from https://docs.microsoft.com/cli/azure/install-azure-cli")
	}

	// Check if logged in
	cmd := exec.Command("az", "account", "show", "--output", "json")
	var stderr bytes.Buffer
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		return fmt.Errorf("not logged in to Azure CLI. Run 'az login' first")
	}

	return nil
}

// GetCurrentUserInfo retrieves information about the current Azure user
type AzureUserInfo struct {
	Name  string `json:"name"`
	Type  string `json:"type"`
	ID    string `json:"id"`
}

func GetCurrentUserInfo() (*AzureUserInfo, error) {
	cmd := exec.Command("az", "account", "show", "--output", "json")
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("failed to get account info: %s", stderr.String())
	}

	var info struct {
		User struct {
			Name string `json:"name"`
			Type string `json:"type"`
		} `json:"user"`
		ID string `json:"id"`
	}

	if err := json.Unmarshal(stdout.Bytes(), &info); err != nil {
		return nil, fmt.Errorf("failed to parse account info: %w", err)
	}

	return &AzureUserInfo{
		Name: info.User.Name,
		Type: info.User.Type,
		ID:   info.ID,
	}, nil
}
