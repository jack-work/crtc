# ADO Review

A terminal user interface (TUI) for reviewing Azure DevOps pull request comment threads with markdown rendering, vim-style navigation, and inline editing capabilities.

## Features

- 📝 **Markdown Rendering** - Comment content is rendered with full markdown support using glamour
- ⌨️ **Vim-style Navigation** - Navigate comments with j/k/gg/G and other familiar keybindings
- ✏️ **Inline Editing** - Edit your own comments directly in the TUI
- 📤 **External Editor** - Open comments in your preferred editor (nvim, vim, VS Code, etc.)
- 📋 **Clipboard Integration** - Copy comment content (`yy`) or link (`yl`) to clipboard
- 👁️ **Visual Mode** - Vim-style visual selection for copying
- 🔍 **fzf Integration** - Interactive selection of orgs, repos, PRs, and threads
- 🎨 **Beautiful TUI** - Built with Bubble Tea for a responsive, colorful interface
- 🔐 **Azure CLI Auth** - Seamlessly uses your existing `az login` credentials

## Installation

```bash
# Clone and build
git clone https://github.com/jokellih/ado-review
cd ado-review
go build -o ado-review ./cmd/ado-review

# Or install directly
go install github.com/jokellih/ado-review/cmd/ado-review@latest
```

## Prerequisites

- Go 1.22 or later
- Azure CLI (`az`) installed and logged in (`az login`)
- [fzf](https://github.com/junegunn/fzf) (optional, for interactive selection)

## Usage

### Mock Mode (Testing)

Run with mock data to test the interface without connecting to Azure DevOps:

```bash
./ado-review --mock
```

### Interactive Selection (requires fzf)

If you run without all required parameters, fzf will guide you through selection:

```bash
./ado-review --org myorg --project myproject
# fzf will prompt for repo -> PR -> thread
```

### Direct Access

```bash
./ado-review --org myorg --project myproject --repo myrepo --pr 12345 --thread 67890
```

## Key Bindings

### Navigation

| Key | Action |
|-----|--------|
| `j` / `↓` / `Ctrl+j` | Move to next comment |
| `k` / `↑` / `Ctrl+k` | Move to previous comment |
| `gg` | Jump to first comment |
| `G` | Jump to last comment |

### Copy (Yank)

| Key | Action |
|-----|--------|
| `yy` / `Y` | Copy comment content to clipboard |
| `yl` | Copy link to comment |
| `v` | Enter visual mode |
| `V` | Copy entire comment (visual line) |

### Actions

| Key | Action | Context |
|-----|--------|---------|
| `e` | Edit comment (inline) | Own comments only |
| `E` | Edit comment (external editor) | Own comments only |
| `r` | Reply to comment | Any comment |
| `d` | Delete comment | Own comments only |

### Editing

| Key | Action |
|-----|--------|
| `Ctrl+s` | Submit edit/reply |
| `Esc` | Cancel edit |

### General

| Key | Action |
|-----|--------|
| `?` | Toggle full help |
| `q` / `Ctrl+c` | Quit |

## Configuration

Configuration file: `~/.config/ado-review/config.toml`

```toml
[azure]
organization = "myorg"
project = "myproject"

[editor]
command = "nvim"        # External editor command
prefer_external = false # Default to inline editing

[theme]
# Future: custom color overrides
```

## Project Structure

```
ado-review/
├── cmd/
│   └── ado-review/
│       └── main.go                 # Entry point
├── internal/
│   ├── provider/
│   │   ├── provider.go             # Provider interface & types
│   │   └── mock.go                 # Mock implementation
│   ├── selector/
│   │   └── selector.go             # fzf-based selection
│   ├── tui/
│   │   ├── model.go                # Main Bubble Tea model
│   │   ├── keymap.go               # Key bindings
│   │   ├── styles.go               # Lipgloss styles
│   │   ├── comment.go              # Comment rendering
│   │   ├── editor.go               # Inline editor component
│   │   └── hud.go                  # Context-sensitive HUD
│   ├── config/
│   │   └── config.go               # TOML config loading
│   ├── editor/
│   │   └── external.go             # External editor launcher
│   └── ado/
│       ├── client.go               # Azure DevOps API client
│       ├── auth.go                 # Azure CLI auth
│       └── types.go                # Legacy types (deprecated)
├── go.mod
└── README.md
```

## Architecture

The application follows a clean separation of concerns:

- **Provider Pattern**: `internal/provider` defines the interface for data access, with mock and real ADO implementations
- **Selector**: `internal/selector` handles fzf-based interactive selection, isolated from the TUI
- **TUI**: `internal/tui` contains all Bubble Tea UI components
- **Config**: Standard XDG-compliant configuration loading

## Development

```bash
# Run tests
go test ./...

# Build
go build ./cmd/ado-review

# Run with mock data
go run ./cmd/ado-review --mock
```

## Dependencies

- [Bubble Tea](https://github.com/charmbracelet/bubbletea) - TUI framework
- [Bubbles](https://github.com/charmbracelet/bubbles) - TUI components
- [Lipgloss](https://github.com/charmbracelet/lipgloss) - Terminal styling
- [Glamour](https://github.com/charmbracelet/glamour) - Markdown rendering
- [Azure DevOps Go SDK](https://github.com/microsoft/azure-devops-go-api) - ADO API client
- [fzf](https://github.com/junegunn/fzf) - Fuzzy finder (external dependency)

## License

MIT
