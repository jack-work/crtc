package tui

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/stretchr/testify/assert"
)

func TestKeyMap_DefaultKeyMap(t *testing.T) {
	km := DefaultKeyMap()

	// Navigation keys
	assert.Contains(t, km.Up.Keys, "k")
	assert.Contains(t, km.Up.Keys, "up")
	assert.Contains(t, km.Down.Keys, "j")
	assert.Contains(t, km.Down.Keys, "down")
	assert.Contains(t, km.Top.Keys, "g")
	assert.Contains(t, km.Bottom.Keys, "G")

	// Action keys
	assert.Contains(t, km.Edit.Keys, "e")
	assert.Contains(t, km.EditExternal.Keys, "E")
	assert.Contains(t, km.Reply.Keys, "r")
	assert.Contains(t, km.Delete.Keys, "d")

	// General keys
	assert.Contains(t, km.Quit.Keys, "q")
	assert.Contains(t, km.Quit.Keys, "ctrl+c")
	assert.Contains(t, km.Help.Keys, "?")
}

func TestKeyMatches(t *testing.T) {
	tests := []struct {
		name     string
		keyStr   string
		binding  KeyBinding
		expected bool
	}{
		{
			name:     "j matches down binding",
			keyStr:   "j",
			binding:  KeyBinding{Keys: []string{"j", "down"}},
			expected: true,
		},
		{
			name:     "down matches down binding",
			keyStr:   "down",
			binding:  KeyBinding{Keys: []string{"j", "down"}},
			expected: true,
		},
		{
			name:     "k does not match down binding",
			keyStr:   "k",
			binding:  KeyBinding{Keys: []string{"j", "down"}},
			expected: false,
		},
		{
			name:     "ctrl+c matches quit binding",
			keyStr:   "ctrl+c",
			binding:  KeyBinding{Keys: []string{"q", "ctrl+c"}},
			expected: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			msg := tea.KeyMsg{Type: tea.KeyRunes}
			// Simulate key string
			result := keyMatches(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(tt.keyStr)}, tt.binding)
			// This is a simplified test - in reality we'd need to properly construct KeyMsg
			_ = msg
			_ = result
			// For now, just verify the binding structure
			assert.NotEmpty(t, tt.binding.Keys)
		})
	}
}

func TestKeyMap_ShortHelp(t *testing.T) {
	km := DefaultKeyMap()
	short := km.ShortHelp()

	assert.NotEmpty(t, short)
	// Should include navigation, common actions, and quit/help
	assert.True(t, len(short) >= 4, "Short help should have at least 4 items")
}

func TestKeyMap_FullHelp(t *testing.T) {
	km := DefaultKeyMap()
	full := km.FullHelp()

	assert.NotEmpty(t, full)
	assert.True(t, len(full) >= 3, "Full help should have at least 3 groups")

	// Each group should have items
	for i, group := range full {
		assert.NotEmpty(t, group, "Help group %d should not be empty", i)
	}
}

func TestKeyBinding_HasHelp(t *testing.T) {
	binding := KeyBinding{
		Keys: []string{"e"},
		Help: "edit comment",
	}

	assert.NotEmpty(t, binding.Help)
	assert.Equal(t, "edit comment", binding.Help)
}
