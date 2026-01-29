package tui

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/jokellih/ado-review/internal/config"
	"github.com/jokellih/ado-review/internal/provider"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewModel(t *testing.T) {
	cfg := config.DefaultConfig()
	opts := Options{MockMode: true}
	p := provider.NewMockProvider()

	model := NewModel(cfg, opts, p)

	assert.NotNil(t, model)
	assert.Equal(t, ModeViewing, model.mode)
	assert.Equal(t, 0, model.cursor)
	assert.NotNil(t, model.styles)
	assert.NotNil(t, model.keymap)
}

func TestNewModel_WithProvider(t *testing.T) {
	cfg := config.DefaultConfig()
	opts := Options{MockMode: true}
	p := provider.NewMockProvider()

	model := NewModel(cfg, opts, p)

	assert.Equal(t, provider.MockCurrentUserID, model.currentUserID)
}

func TestModel_Init(t *testing.T) {
	model := createTestModel()
	cmd := model.Init()

	assert.Nil(t, cmd)
}

func TestModel_Update_WindowSize(t *testing.T) {
	model := createTestModel()

	newModel, _ := model.Update(tea.WindowSizeMsg{Width: 100, Height: 50})
	m := newModel.(*Model)

	assert.Equal(t, 100, m.width)
	assert.Equal(t, 50, m.height)
	assert.True(t, m.ready)
}

func TestModel_Update_QuitKey(t *testing.T) {
	model := createTestModel()
	model.Update(tea.WindowSizeMsg{Width: 100, Height: 50})

	_, cmd := model.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("q")})

	assert.NotNil(t, cmd)
}

func TestModel_Update_Navigation_Down(t *testing.T) {
	model := createTestModel()
	model.Update(tea.WindowSizeMsg{Width: 100, Height: 50})

	assert.Equal(t, 0, model.cursor)

	model.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("j")})

	assert.Equal(t, 1, model.cursor)
}

func TestModel_Update_Navigation_Up(t *testing.T) {
	model := createTestModel()
	model.Update(tea.WindowSizeMsg{Width: 100, Height: 50})
	model.cursor = 2

	model.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("k")})

	assert.Equal(t, 1, model.cursor)
}

func TestModel_Update_Navigation_BoundsCheck(t *testing.T) {
	model := createTestModel()
	model.Update(tea.WindowSizeMsg{Width: 100, Height: 50})

	model.cursor = 0
	model.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("k")})
	assert.Equal(t, 0, model.cursor, "Should not go below 0")

	comments := model.thread.GetActiveComments()
	model.cursor = len(comments) - 1
	model.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("j")})
	assert.Equal(t, len(comments)-1, model.cursor, "Should not exceed max")
}

func TestModel_Update_JumpToTop(t *testing.T) {
	model := createTestModel()
	model.Update(tea.WindowSizeMsg{Width: 100, Height: 50})
	model.cursor = 3

	model.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("g")})

	assert.Equal(t, 0, model.cursor)
}

func TestModel_Update_JumpToBottom(t *testing.T) {
	model := createTestModel()
	model.Update(tea.WindowSizeMsg{Width: 100, Height: 50})
	model.cursor = 0

	model.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("G")})

	comments := model.thread.GetActiveComments()
	assert.Equal(t, len(comments)-1, model.cursor)
}

func TestModel_Update_ToggleHelp(t *testing.T) {
	model := createTestModel()
	model.Update(tea.WindowSizeMsg{Width: 100, Height: 50})

	assert.False(t, model.showFullHelp)

	model.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("?")})
	assert.True(t, model.showFullHelp)

	model.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("?")})
	assert.False(t, model.showFullHelp)
}

func TestModel_ModeTransitions_Edit(t *testing.T) {
	model := createTestModel()
	model.Update(tea.WindowSizeMsg{Width: 100, Height: 50})

	// Move to a comment owned by current user
	model.cursor = 1

	model.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("e")})

	assert.Equal(t, ModeEditing, model.mode)
}

func TestModel_ModeTransitions_EditNonOwnComment(t *testing.T) {
	model := createTestModel()
	model.Update(tea.WindowSizeMsg{Width: 100, Height: 50})

	model.cursor = 0

	model.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("e")})

	assert.Equal(t, ModeViewing, model.mode)
	assert.Contains(t, model.statusMessage, "Cannot edit")
}

func TestModel_ModeTransitions_Reply(t *testing.T) {
	model := createTestModel()
	model.Update(tea.WindowSizeMsg{Width: 100, Height: 50})

	model.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("r")})

	assert.Equal(t, ModeReplying, model.mode)
}

func TestModel_ModeTransitions_Delete(t *testing.T) {
	model := createTestModel()
	model.Update(tea.WindowSizeMsg{Width: 100, Height: 50})

	model.cursor = 1

	model.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("d")})

	assert.Equal(t, ModeConfirmDelete, model.mode)
}

func TestModel_ModeTransitions_CancelEdit(t *testing.T) {
	model := createTestModel()
	model.Update(tea.WindowSizeMsg{Width: 100, Height: 50})
	model.cursor = 1
	model.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("e")})
	require.Equal(t, ModeEditing, model.mode)

	model.Update(tea.KeyMsg{Type: tea.KeyEscape})

	assert.Equal(t, ModeViewing, model.mode)
}

func TestModel_ModeTransitions_ConfirmDelete_Yes(t *testing.T) {
	model := createTestModel()
	model.Update(tea.WindowSizeMsg{Width: 100, Height: 50})
	model.cursor = 1
	model.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("d")})
	require.Equal(t, ModeConfirmDelete, model.mode)

	model.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("y")})

	assert.Equal(t, ModeViewing, model.mode)
	assert.Contains(t, model.statusMessage, "deleted")
}

func TestModel_ModeTransitions_ConfirmDelete_No(t *testing.T) {
	model := createTestModel()
	model.Update(tea.WindowSizeMsg{Width: 100, Height: 50})
	model.cursor = 1
	model.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("d")})
	require.Equal(t, ModeConfirmDelete, model.mode)

	model.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("n")})

	assert.Equal(t, ModeViewing, model.mode)
}

func TestModel_ModeTransitions_Visual(t *testing.T) {
	model := createTestModel()
	model.Update(tea.WindowSizeMsg{Width: 100, Height: 50})

	model.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("v")})

	assert.Equal(t, ModeVisual, model.mode)
	assert.Contains(t, model.statusMessage, "VISUAL")
}

func TestModel_ModeTransitions_VisualExit(t *testing.T) {
	model := createTestModel()
	model.Update(tea.WindowSizeMsg{Width: 100, Height: 50})
	model.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("v")})
	require.Equal(t, ModeVisual, model.mode)

	model.Update(tea.KeyMsg{Type: tea.KeyEscape})

	assert.Equal(t, ModeViewing, model.mode)
}

func TestModel_View_NotReady(t *testing.T) {
	model := createTestModel()

	view := model.View()

	assert.Contains(t, view, "Initializing")
}

func TestModel_View_Ready(t *testing.T) {
	model := createTestModel()
	model.Update(tea.WindowSizeMsg{Width: 100, Height: 50})

	view := model.View()

	assert.NotContains(t, view, "Initializing")
	assert.NotEmpty(t, view)
}

// Helper to create a test model with mock data
func createTestModel() *Model {
	cfg := config.DefaultConfig()
	opts := Options{MockMode: true}
	p := provider.NewMockProvider()
	model := NewModel(cfg, opts, p)

	// Load mock thread
	thread, _ := p.GetThread(nil, "", "", "", 0, 0)
	model.SetThread(*thread)

	return model
}
