media-rating-tui is a Terminal User Interface (TUI) application written in Go.
It replaces basic single-score reviews with a configurable, weighted multi-criteria evaluation system tailored for any media format defined via YAML.
Evaluated items are stored locally in an SQLite database with dynamically generated tables.

---

## Features
- **YAML-Driven Multi-Media Rating Engines**: Define unlimited media rating engines via `.yaml` / `.yml` files in `$HOME/.local/share/Media Rating/Engine/` (with built-in defaults `Anime.yaml` and `Comics.yaml` automatically seeded on first launch).
- **Dynamic SQLite Persistence**: Automatically creates and evolves SQLite tables (`CREATE TABLE IF NOT EXISTS` and column synchronization) matching each engine's required/optional metadata and questionnaire sections.
- **Configurable Scoring Scales**: Supports `Default` (0–100), `Decimal` (0–10), and `Stars` (0–5) scales with automatic normalization, bounds validation, and weighted block/section calculations.
- **Dynamic Multi-Pane UI**: Responsive panel layout (`Main`, `Side Top`, `Side Bottom`) that adapts dynamically to terminal dimensions, rendering metadata fields, weighted blocks/sections, guiding questions, and live benchmarks for any active engine.
- **Archive & Record Editor**: Browse past records directly inside the TUI, inspect metadata details, edit scores, or delete entries with confirmation.
- **Instant Submit & Validation Feedback**: Submit from any form field with `Enter`, featuring required-field highlighting (`*` / `[MISSING]`) and real-time weighted score previews.
- **Charm Suite UI**: Powered by [Bubble Tea](https://github.com/charmbracelet/bubbletea) and styled with [Lip Gloss](https://github.com/charmbracelet/lipgloss) in a clean ASCII aesthetic.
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
### Unit Tests
```bash
go test ./tests/...
```
---

## Keybindings

| Key | Context | Action |
| --- | --- | --- |
| `m` | Dashboard / Archive | Cycle active YAML media engine |
| `Enter` | Dashboard | Open evaluation questionnaire |
| `s` | Dashboard | Open SQLite Archive & Record Editor |
| `Tab` / `Left` / `Right` / `h` / `l` | Dashboard / Archive | Cycle active pane |
| `Tab` / `Down` | Form (Main pane) | Move to next input field (or cycle pane if in side pane) |
| `Shift+Tab` / `Up` | Form (Main pane) | Move to previous input field (or step back across panes) |
| `F1` | Form | Jump directly to Metadata fields (Required & Optional) |
| `F2` / `F3` / `F4` | Form | Jump directly to evaluation category block 1, 2, or 3 |
| `Alt+P` / `Ctrl+R` | Form | Cycle focus across Main, Guiding Questions, and Benchmark panes |
| `Enter` | Form | Validate and submit form immediately from any field |
| `j` / `k` or `Down` / `Up` | Archive | Move cursor Down / Up through stored entries |
| `e` / `Enter` | Archive | Edit selected entry |
| `d` / `Delete` / `Backspace` | Archive | Prompt confirmation (`y`/`n`) to delete selected entry |
| `?` | Global | Toggle Help view |
| `Esc` | Global | Cancel confirmation / Return to Dashboard |
| `Ctrl+C` | Global | Quit application |

## Configuration & Custom Engines
Upon startup, the application resolves $HOME/.local/share/Media Rating/Engine/ (or $XDG_DATA_HOME/Media Rating/Engine/). If the directory is empty, default Anime.yaml and Comics.yaml configurations are generated automatically.

You can add any custom .yaml or .yml file to the Engine/ directory to introduce a new media type without recompiling. Changing an engine's score scale (Default, Decimal, Stars) seamlessly adapts existing 0–100 database records on read and edit

A collection of ready-to-use YAML engine templates is available in the examples/engines/ folder of this repository.

To install any of these engines, copy the desired .yaml file(s) into your local engine directory and restart the application:

```bash
mkdir -p "${XDG_DATA_HOME:-$HOME/.local/share}/Media Rating/Engine"
cp examples/engines/*.yaml "${XDG_DATA_HOME:-$HOME/.local/share}/Media Rating/Engine/"
```
## Project Structure

```
.
├── go.mod
├── go.sum
├── main.go                       # Application bootstrap & entry point
├── schema.sql                    # SQLite base schema initializer
├── LICENSE
├── README.md
├── internal/
│   ├── calculator/               # Evaluation logic & weighting engines
│   │   └── engine.go             # Generic config-driven weighted scoring & scale engine
│   ├── config/                   # Configuration & YAML engine loaders
│   │   ├── config.go             # Global application paths & config loader
│   │   └── yaml_engine.go        # Engine YAML models, directory loader & validation
│   ├── db/                       # SQLite drivers, dynamic schemas & SQL queries
│   │   ├── queries.go            # Dynamic engine CRUD/stats queries & 0-100 normalization
│   │   ├── schema.go             # Identifier sanitization & dynamic CREATE TABLE builder
│   │   └── sqlite.go             # SQLite Store, schema sync & database initialization
│   ├── models/                   # Dynamic domain state models
│   │   └── engine_state.go       # EngineDefinition & EngineState for TUI/persistence
│   └── ui/                       # Bubble Tea TUI components & Lip Gloss styles
│       ├── model.go              # Core dynamic TUI state, scale adaptation & input builder
│       ├── styles.go             # Color palette & Lip Gloss styles
│       ├── update.go             # Key handlers, validation & dynamic form/archive events
│       └── view.go               # Unified Dashboard, Dynamic Form, Archive & Help views
└── tests/                        # Unit test suite
    ├── calculator_test.go        # Weighted block/section & score scale tests
    ├── db_store_test.go          # In-memory SQLite schema & CRUD tests
    └── engine_config_test.go     # YAML parsing, seeding & validation tests
```


