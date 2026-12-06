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
| `m` | Dashboard / Archive | Toggle active media type (`Comic` / `Anime`) |
| `Enter` | Dashboard | Open evaluation questionnaire |
| `s` | Dashboard | Open SQLite Archive & Record Editor |
| `Tab` / `Left` / `Right` / `h` / `l` | Dashboard / Archive | Cycle active pane |
| `Tab` / `Down` | Form (Main pane) | Move to next input field (or cycle pane if in side pane) |
| `Shift+Tab` / `Up` | Form (Main pane) | Move to previous input field (or step back across panes) |
| `F1` / `F2` / `F3` | Form | Jump directly to evaluation category block |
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

You can add any custom .yaml or .yml file to the Engine/ directory to introduce a new media type without recompiling.
### Book (Fiction)
```yaml
name: Books
score: Stars
metadata:
  required:
    - Title
  optional:
    - Author
    - Publisher
    - Pages
    - Year
questionnaire:
  blocks:
    - id: prose_craft
      name: Prose & Voice
      weight: 1.5
      sections:
        - id: score_writing_style
          name: Prose & Style
          weight: 1.5
          questions:
            - Is the writing clear, evocative, and suited to the book's tone and genre?
        - id: score_pacing
          name: Structure & Pacing
          weight: 1.0
          questions:
            - Do chapters and transitions maintain momentum without dragging or rushing?
    - id: depth_world
      name: Ideas, World & Characters
      weight: 1.5
      sections:
        - id: score_concepts
          name: Core Concepts & World
          weight: 1.0
          questions:
            - Are the central ideas, arguments, or worldbuilding details thorough and compelling?
        - id: score_cast_depth
          name: Characters & Depth
          weight: 1.0
          questions:
            - Do characters or case studies feel nuanced, credible, and thoughtfully developed?
    - id: takeaway
      name: Resonance & Readability
      weight: 1.0
      sections:
        - id: score_resonance
          name: Emotional & Intellectual Takeaway
          weight: 1.0
          questions:
            - How strongly does the book reward the reader's time and prompt reflection?
```
### Games
```yaml
name: Games
score: Decimal
metadata:
  required:
    - Title
  optional:
    - Developer
    - Publisher
    - Platform
    - Year
questionnaire:
  blocks:
    - id: gameplay_loop
      name: Gameplay & Feel
      weight: 2.5
      sections:
        - id: score_mechanics
          name: Core Mechanics & Controls
          weight: 1.5
          questions:
            - Are controls responsive, intuitive, and satisfying in moment-to-moment play?
        - id: score_game_design
          name: Level Design & Progression
          weight: 1.0
          questions:
            - Does difficulty curve, progression, and level layout keep gameplay engaging?
    - id: world_art
      name: World, Narrative & Art
      weight: 1.0
      sections:
        - id: score_game_world
          name: Story & World
          weight: 1.0
          questions:
            - Does the setting and narrative enhance motivation without getting in the way?
        - id: score_game_av
          name: Art Direction & Audio
          weight: 1.0
          questions:
            - How cohesive are visual style, UI clarity, and audio/music cues?
    - id: technical_polish
      name: Performance & Polish
      weight: 1.0
      sections:
        - id: score_performance
          name: Stability & Performance
          weight: 1.0
          questions:
            - Is frame pacing, stability, and bug-free execution solid throughout play?
```
### Movies
```yaml
name: Movies
score: Decimal
metadata:
  required:
    - Title
  optional:
    - Director
    - Cast
    - Genre
    - Runtime
    - Year
questionnaire:
  blocks:
    - id: narrative
      name: Story & Screenplay
      weight: 2.0
      sections:
        - id: score_screenplay
          name: Screenplay & Structure
          weight: 1.5
          questions:
            - Is the narrative arc coherent, well-paced, and emotionally resonant?
            - Do dialogue and dramatic beats feel natural and purposeful?
        - id: score_characters
          name: Characters & Performances
          weight: 1.0
          questions:
            - Are character arcs clear and supported by strong lead and supporting performances?
    - id: filmmaking
      name: Direction & Cinematography
      weight: 1.5
      sections:
        - id: score_direction
          name: Direction & Blocking
          weight: 1.5
          questions:
            - How effectively does the director stage scenes and build tension?
        - id: score_cinematography
          name: Cinematography & Editing
          weight: 1.0
          questions:
            - Do lighting, framing, color palette, and editing rhythm elevate the visuals?
    - id: sound_impact
      name: Score & Lasting Impact
      weight: 1.0
      sections:
        - id: score_film_score
          name: Musical Score & Sound
          weight: 1.0
          questions:
            - Does the original score and sound design reinforce mood without overpowering scenes?
        - id: score_impact
          name: Thematic Impact
          weight: 1.0
          questions:
            - Does the film leave a memorable impression after the credits roll?
```
## Project Structure

```
.
├── go.mod
├── go.sum
├── main.go                       # Application bootstrap & entry point
├── schema.sql                    # Legacy SQLite base schema initializer
├── LICENSE
├── README.md
├── internal/
│   ├── calculator/               # Evaluation logic & weighting engines
│   │   ├── anime.go              # Legacy Anime score wrapper
│   │   ├── comic.go              # Legacy Comic score wrapper
│   │   └── engine.go             # Generic config-driven weighted scoring & scale engine
│   ├── config/                   # Configuration & YAML engine loaders
│   │   ├── config.go             # Global application paths & legacy config loader
│   │   └── yaml_engine.go        # Engine YAML models, directory loader & validation
│   ├── db/                       # SQLite drivers, dynamic schemas & SQL queries
│   │   ├── queries.go            # Dynamic engine CRUD/stats queries & legacy queries
│   │   ├── schema.go             # Identifier sanitization & dynamic CREATE TABLE builder
│   │   └── sqlite.go             # SQLite Store, schema sync & database initialization
│   ├── models/                   # Shared domain models
│   │   ├── anime.go              # Legacy Anime struct
│   │   ├── comic.go              # Legacy Comic struct
│   │   └── engine_state.go       # EngineDefinition & EngineState for TUI/persistence
│   └── ui/                       # Bubble Tea TUI components & Lip Gloss styles
│       ├── model.go              # Core dynamic TUI state & input builder
│       ├── styles.go             # Color palette & Lip Gloss styles
│       ├── update.go             # Key handlers, validation & dynamic form/archive events
│       └── view.go               # Unified Dashboard, Dynamic Form, Archive & Help views
└── tests/                        # Unit test suite
    ├── calculator_test.go        # Weighted block/section & score scale tests
    ├── db_store_test.go          # In-memory SQLite schema & CRUD tests
    └── engine_config_test.go     # YAML parsing, seeding & validation tests
```


