# CRTC
## *Code Review Terminal Client*
### "Everybody's a critic"

```
   ██████╗██████╗ ████████╗ ██████╗
  ██╔════╝██╔══██╗╚══██╔══╝██╔════╝
  ██║     ██████╔╝   ██║   ██║
  ██║     ██╔══██╗   ██║   ██║
  ╚██████╗██║  ██║   ██║   ╚██████╗
   ╚═════╝╚═╝  ╚═╝   ╚═╝    ╚═════╝
```

---

## 🎬 The Review

**SISKEL:** Well Roger, I just spent the last hour reviewing code reviews in my terminal, and I have to say... *adjusts glasses* ...this is what happens when someone lets an AI loose on a codebase at 2 AM.

**EBERT:** Gene, you're being too kind. This thing was vibe coded. I mean that literally. Someone typed "make me a TUI for Azure DevOps" and just... kept hitting enter. And you know what? *It actually works.*

**SISKEL:** The audacity. They've got vim keybindings, markdown rendering, even little spinners. It's like someone read the Charm documentation and said "yes, all of it."

**EBERT:** I counted at least three different filter modes. THREE. You can filter by author, by "my PRs," by search text. Did we need all that? Absolutely not. Am I going to use all of it? ...Also no. But I *could*.

**SISKEL:** The ASCII art during loading is a nice touch. Very "I learned to code in the 80s even though this was clearly written last week."

**EBERT:** 👍 Thumbs up. It's overengineered, it's got more layers than a Thanksgiving trifle, but when I wanted to read a PR comment without opening a browser? It delivered.

**SISKEL:** 👍 Reluctant thumbs up. I hate that I like it.

---

## Installation

```bash
# The one time you'll actually clone something
git clone https://github.com/jack-work/crtc
cd crtc
go build -o crtc ./cmd/crtc

# Or if you trust the vibe
go install github.com/jack-work/crtc/cmd/crtc@latest
```

## Prerequisites

- Go 1.22+ (because we're not animals)
- Azure CLI, logged in (`az login`, you know the drill)
- A burning desire to avoid the Azure DevOps web UI

## Usage

### Explorer Mode (The Full Experience™)

```bash
# Browse your repos like it's 1999
crtc --org myorg --project myproject

# With tracing, for the paranoid
crtc --org myorg --project myproject --trace
```

### Direct Access (I Know What I Want)

```bash
# Open a specific PR
crtc --url "https://dev.azure.com/org/project/_git/repo/pullrequest/12345"

# The verbose way
crtc --org myorg --project myproject --repo myrepo --pr 12345

# Jump straight to a thread
crtc --org myorg --project myproject --repo myrepo --pr 12345 --thread 67890
```

### Mock Mode (Trust Issues)

```bash
# See what it does without touching anything real
crtc --mock
```

## Key Bindings

Because we put vim bindings on everything now. It's the law.

### Explorer View

| Key | What It Does |
|-----|--------------|
| `j/k` | Navigate (groundbreaking, I know) |
| `m` | My PRs only (narcissist mode) |
| `a` | Filter by author (stalk your colleagues) |
| `/` | Search (it's fuzzy! everything is fuzzy!) |
| `enter` | Select thing |
| `esc` | Go back / clear filter / existential escape |
| `r` | Refresh |
| `?` | Help (you'll need it) |
| `q` | Quit (the coward's way out) |

### Thread View

| Key | What It Does |
|-----|--------------|
| `j/k` | Navigate comments |
| `gg` | First comment |
| `G` | Last comment |
| `yy` | Copy comment content |
| `yl` | Copy link to comment |
| `e` | Edit your comment (inline) |
| `E` | Edit in external editor (fancy) |
| `r` | Reply |
| `d` | Delete (with confirmation, we're not monsters) |
| `?` | Full help overlay |

## Telemetry

Yes, we have telemetry. No, it doesn't phone home. It writes to `~/.crtc/traces/` so you can obsess over how long your API calls take.

```bash
# Enable tracing
crtc --org myorg --project myproject --trace

# See where the traces live
crtc --show-traces
```

The trace files are JSONL, because we're cultured. Each entry includes:
- Operation name
- Start/end times
- Duration (in case you want to complain about Azure)
- Whether it hit the network
- Any errors (there will be errors)

## Configuration

`~/.config/crtc/config.toml` — or wherever XDG says it should be.

```toml
[azure]
organization = "myorg"
project = "myproject"

[editor]
command = "nvim"  # or "code --wait" if you're that person
```

## Architecture

```
crtc/
├── cmd/crtc/           # Entry point (it's a main.go, what did you expect)
├── internal/
│   ├── ado/            # Azure DevOps client, auth, queries
│   ├── config/         # TOML loading with defaults
│   ├── editor/         # External editor launching
│   ├── provider/       # Interface + mock (for testing AND production, somehow)
│   ├── selector/       # fzf integration that we barely use
│   ├── telemetry/      # Tracing that definitely works
│   └── tui/            # The whole Bubble Tea situation
│       ├── explorer.go # Repo/PR browsing
│       ├── prview.go   # Thread list with search
│       ├── model.go    # Single thread view
│       └── styles.go   # Purple. So much purple.
```

## Dependencies

We use the entire Charm ecosystem because why choose when you can have it all:

- [Bubble Tea](https://github.com/charmbracelet/bubbletea) — The Elm Architecture, in your terminal
- [Bubbles](https://github.com/charmbracelet/bubbles) — Pre-built components
- [Lipgloss](https://github.com/charmbracelet/lipgloss) — CSS but make it terminal
- [Glamour](https://github.com/charmbracelet/glamour) — Markdown rendering
- [Azure DevOps Go SDK](https://github.com/microsoft/azure-devops-go-api) — Microsoft's gift to us

## The Vibe Code Disclaimer

This project was developed using what the industry now calls "vibe coding" — a methodology where you describe what you want, an AI writes it, and you hope for the best.

Was any of this manually reviewed? *Sort of.*

Does it work? *Surprisingly, yes.*

Will there be bugs? *Absolutely.*

Is the code beautiful? *Beauty is in the eye of the beholder, and the beholder was a large language model at 2 AM.*

## Contributing

Found a bug? Of course you did. Open an issue. Or don't. We're all just doing our best here.

## License

MIT — Do whatever you want. We certainly did.

---

*"Two thumbs up, would vibe code again"* — Not Actually Siskel & Ebert
