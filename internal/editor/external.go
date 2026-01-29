package editor

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

// ExternalEditor handles launching external editors
type ExternalEditor struct {
	Command string
}

// NewExternalEditor creates a new external editor with the given command
// If command is empty, it uses the EDITOR environment variable or a sensible default
func NewExternalEditor(command string) *ExternalEditor {
	if command == "" {
		command = os.Getenv("EDITOR")
	}
	if command == "" {
		command = os.Getenv("VISUAL")
	}
	if command == "" {
		// Default based on OS
		if runtime.GOOS == "windows" {
			command = "notepad"
		} else {
			command = "vim"
		}
	}

	return &ExternalEditor{
		Command: command,
	}
}

// Edit opens the content in an external editor and returns the modified content
// Returns the edited content, whether changes were made, and any error
func (e *ExternalEditor) Edit(content string, filename string) (string, bool, error) {
	// Create temp file with .md extension for markdown support
	if filename == "" {
		filename = "comment-*.md"
	}
	if !strings.HasSuffix(filename, ".md") {
		filename += ".md"
	}

	tmpDir := os.TempDir()
	tmpFile, err := os.CreateTemp(tmpDir, filename)
	if err != nil {
		return content, false, err
	}
	tmpPath := tmpFile.Name()

	// Write content to temp file
	if _, err := tmpFile.WriteString(content); err != nil {
		tmpFile.Close()
		os.Remove(tmpPath)
		return content, false, err
	}
	tmpFile.Close()

	// Get file info for comparison later
	originalStat, err := os.Stat(tmpPath)
	if err != nil {
		os.Remove(tmpPath)
		return content, false, err
	}

	// Launch editor
	if err := e.launchEditor(tmpPath); err != nil {
		os.Remove(tmpPath)
		return content, false, err
	}

	// Read modified content
	modifiedContent, err := os.ReadFile(tmpPath)
	if err != nil {
		os.Remove(tmpPath)
		return content, false, err
	}

	// Check if file was modified
	newStat, _ := os.Stat(tmpPath)
	changed := newStat.ModTime().After(originalStat.ModTime()) || string(modifiedContent) != content

	// Clean up
	os.Remove(tmpPath)

	return string(modifiedContent), changed, nil
}

// launchEditor launches the editor as a subprocess
func (e *ExternalEditor) launchEditor(filepath string) error {
	// Parse the editor command (might include flags like "code --wait")
	parts := strings.Fields(e.Command)
	if len(parts) == 0 {
		parts = []string{"vim"}
	}

	cmdName := parts[0]
	args := append(parts[1:], filepath)

	cmd := exec.Command(cmdName, args...)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	return cmd.Run()
}

// ValidateEditor checks if the editor command is available
func (e *ExternalEditor) ValidateEditor() bool {
	parts := strings.Fields(e.Command)
	if len(parts) == 0 {
		return false
	}

	_, err := exec.LookPath(parts[0])
	return err == nil
}

// GetEditorForOS returns a sensible default editor for the current OS
func GetEditorForOS() string {
	switch runtime.GOOS {
	case "windows":
		// Try VS Code first, then notepad
		if _, err := exec.LookPath("code"); err == nil {
			return "code --wait"
		}
		return "notepad"
	case "darwin":
		// Try VS Code, then vim
		if _, err := exec.LookPath("code"); err == nil {
			return "code --wait"
		}
		return "vim"
	default:
		// Linux and others - vim is usually available
		return "vim"
	}
}

// RecommendedEditors returns a list of recommended editors for the current OS
func RecommendedEditors() []string {
	base := []string{"vim", "nvim", "nano", "code --wait", "emacs"}

	if runtime.GOOS == "windows" {
		return append([]string{"notepad", "notepad++"}, base...)
	}

	return base
}

// CreateTempFileWithContent creates a temporary file with the given content
// and returns the path. Caller is responsible for cleanup.
func CreateTempFileWithContent(content, prefix string) (string, error) {
	if prefix == "" {
		prefix = "ado-review-"
	}

	tmpFile, err := os.CreateTemp("", prefix+"*.md")
	if err != nil {
		return "", err
	}

	if _, err := tmpFile.WriteString(content); err != nil {
		tmpFile.Close()
		os.Remove(tmpFile.Name())
		return "", err
	}

	tmpFile.Close()
	return tmpFile.Name(), nil
}

// GetAbsolutePath returns the absolute path of the editor if it's a relative path
func GetAbsolutePath(editorCmd string) string {
	parts := strings.Fields(editorCmd)
	if len(parts) == 0 {
		return editorCmd
	}

	cmdPath, err := exec.LookPath(parts[0])
	if err != nil {
		return editorCmd
	}

	absPath, err := filepath.Abs(cmdPath)
	if err != nil {
		return editorCmd
	}

	parts[0] = absPath
	return strings.Join(parts, " ")
}
