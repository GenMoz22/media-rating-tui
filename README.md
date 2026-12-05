media-rating-tui is a Terminal User Interface (TUI) application written in Go.
It replaces basic single-score reviews with a weighted multi-criteria calculation system tailored for different media formats. 
Evaluated items are stored locally in an SQLite database.

---

## Features
- **Multi-Media Rating Engine**: Weighted formulas for different media types.
- **SQLite Storage**: Saves evaluations locally with metadata and calculated final scores.
- **Archive & Editor**: Browse past records directly inside the TUI and update existing scores.
- **Fast Block Navigation**: Quickly navigate through evaluation blocks using dedicated hotkeys.
- **YAML-Based Configuration System**: Full control over scoring scales (`Default`, `Decimal`, `Stars`) and custom block/section weighting profiles via `config.yaml`
- **Charm Suite UI**: Powered by [Bubble Tea](https://github.com/charmbracelet/bubbletea) and styled with [Lip Gloss](https://github.com/charmbracelet/lipgloss).

---

## Installation

### Prerequisites
- [Go](https://go.dev/doc/install) 1.21 or higher
- CGO enabled (required for `mattn/go-sqlite3`)

### Build from source

```bash
# Clone the repository
git clone https://github.com/GenMoz22/media-rating-tui.git

# Navigate into the directory
cd media-rating-tui

# Build the binary
go build -o media-rating-tui main.go

# Run the TUI
./media-rating-tui
```
### Configuration
The application automatically checks for a config.yaml file in the current working directory or creates a default one in `$HOME/.local/share/Media Rating` upon initial startup.

---

## Keybindings

| Key | Context | Action |
| :--- | :--- | :--- |
| `m` | Dashboard | Toggle active media type|
| `Enter` | Dashboard | Open evaluation questionnaire |
| `s` | Dashboard | Open SQLite Archive & Record Editor |
| `Tab` / `Down` | Form | Move to next input field |
| `Shift+Tab` / `Up` | Form | Move to previous input field |
| `F1` / `F2` / `F3` | Form | Jump directly to evaluation category block |
| `Enter` | Form (Last field) | Submit form and record entry into SQLite |
| `j` / `k` | Archive | Move cursor Down / Up through stored entries |
| `e` | Archive | Edit selected entry |
| `d` | Archive | Delete selected entry (with confirmation) |
| `?` | Global | Toggle Help Overlay |
| `Esc` | Global | Return to Dashboard / Cancel current view |
| `Ctrl+C` | Global | Quit application |


## Project Structure

```
.
├── go.mod
├── go.sum
├── main.go               # Application entry point
├── schema.sql            # SQLite database schema initializer
├── LICENSE
└── internal/
    ├── calculator/       # Evaluation logic & weighting engines
    │   ├── anime.go
    │   ├── comic.go
    │   └── engine.go
    ├── config/           # Configuration loader
    ├── db/               # SQLite drivers & SQL queries
    │   ├── queries.go
    │   └── sqlite.go
    ├── models/           # Data structs for media types
    │   ├── anime.go
    │   └── comic.go
    └── ui/               # Bubble Tea TUI components & Lip Gloss styles
        ├── model.go       # Core state management
        ├── styles.go      # Color palette & Lip Gloss styles
        ├── update.go      # Key handlers & event loop
        ├── view_anime.go   # Anime form component
        ├── view_comic.go   # Comic form component
        └── view_compare.go # Dashboard, Archive & Help views
```


