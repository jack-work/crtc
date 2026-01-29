package tui

// KeyBinding represents a key binding with description
type KeyBinding struct {
	Keys []string
	Help string
}

// KeyMap holds all key bindings for the application
type KeyMap struct {
	// Navigation
	Up     KeyBinding
	Down   KeyBinding
	Top    KeyBinding
	Bottom KeyBinding

	// Actions
	Edit           KeyBinding
	EditExternal   KeyBinding
	Reply          KeyBinding
	Delete         KeyBinding
	Submit         KeyBinding
	Cancel         KeyBinding

	// General
	Quit KeyBinding
	Help KeyBinding
}

// DefaultKeyMap returns the default vim-style key bindings
func DefaultKeyMap() KeyMap {
	return KeyMap{
		Up: KeyBinding{
			Keys: []string{"k", "up", "ctrl+k"},
			Help: "move up",
		},
		Down: KeyBinding{
			Keys: []string{"j", "down", "ctrl+j"},
			Help: "move down",
		},
		Top: KeyBinding{
			Keys: []string{"g"},
			Help: "go to first",
		},
		Bottom: KeyBinding{
			Keys: []string{"G"},
			Help: "go to last",
		},
		Edit: KeyBinding{
			Keys: []string{"e"},
			Help: "edit comment",
		},
		EditExternal: KeyBinding{
			Keys: []string{"E"},
			Help: "edit in external editor",
		},
		Reply: KeyBinding{
			Keys: []string{"r"},
			Help: "reply",
		},
		Delete: KeyBinding{
			Keys: []string{"d"},
			Help: "delete comment",
		},
		Submit: KeyBinding{
			Keys: []string{"ctrl+s"},
			Help: "submit",
		},
		Cancel: KeyBinding{
			Keys: []string{"esc"},
			Help: "cancel",
		},
		Quit: KeyBinding{
			Keys: []string{"q", "ctrl+c"},
			Help: "quit",
		},
		Help: KeyBinding{
			Keys: []string{"?"},
			Help: "toggle help",
		},
	}
}

// ShortHelp returns key bindings for the short help view
func (k KeyMap) ShortHelp() []KeyBinding {
	return []KeyBinding{k.Up, k.Down, k.Edit, k.Reply, k.Quit, k.Help}
}

// FullHelp returns all key bindings for the full help view
func (k KeyMap) FullHelp() [][]KeyBinding {
	return [][]KeyBinding{
		{k.Up, k.Down, k.Top, k.Bottom},
		{k.Edit, k.EditExternal, k.Reply, k.Delete},
		{k.Submit, k.Cancel, k.Quit, k.Help},
	}
}
