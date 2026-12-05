package ui

import (
	"database/sql"
	"fmt"
	"strconv"
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"

	"media-rating-tui/internal/config"
	"media-rating-tui/internal/db"
	"media-rating-tui/internal/models"
)

// ViewState defines active navigation screens in the application.
type ViewState int

const (
	StateSelector ViewState = iota
	StateForm
	StateArchive
	StateHelp
)

// MediaType represents the active media category.
type MediaType int

const (
	MediaComic MediaType = iota
	MediaAnime
	MediaBook
	MediaMovie
)

// ActivePane identifies which panel has focus (Multi-pane views).
type ActivePane int

const (
	PaneMain ActivePane = iota
	PaneSideTop
	PaneSideBottom
)

// FieldSpec describes an input field, its required status, and its guiding prompts.
type FieldSpec struct {
	Label         string
	Required      bool
	IsScore       bool
	GuideQuestion string
	Criteria      []string
}

// GetScoreRange returns the minimum, maximum, and display hint string for score inputs based on config score type.
func GetScoreRange(scoreType string) (min, max float64, labelHint string) {
	switch strings.ToLower(scoreType) {
		case "decimal":
			return 0.0, 10.0, "(0-10)"
		case "stars":
			return 0.0, 5.0, "(0-5)"
		default:
			return 0.0, 100.0, "(0-100)"
	}
}

// Model holds the complete TUI runtime state.
type Model struct {
	DB            *sql.DB
	Cfg           config.Config
	State         ViewState
	MediaType     MediaType
	ActivePane    ActivePane
	FocusIndex    int
	Inputs        []textinput.Model
	FieldSpecs    []FieldSpec
	ComicModel    models.Comic
	AnimeModel    models.Anime
	ComicsList    []models.Comic
	AnimeList     []models.Anime
	ErrorMsg      string
	SuccessMsg    string
	Saved         bool
	Width         int
	Height        int
	EditingID     int64 // Non-zero if we are updating an existing record
	ArchiveCursor int   // Selected index in archive view
	ConfirmDelete bool  // True when awaiting confirmation to delete the selected archive entry
}

// Init satisfies the tea.Model interface requirement.
func (m Model) Init() tea.Cmd {
	return textinput.Blink
}

// NewModel instantiates the primary Bubble Tea model.
func NewModel(database *sql.DB, cfg config.Config) Model {
	m := Model{
		DB:         database,
		Cfg:        cfg,
		State:      StateSelector,
		MediaType:  MediaComic,
		ActivePane: PaneMain,
		Width:      120,
		Height:     36,
	}
	m.refreshLists()
	m.initInputs()
	return m
}

// refreshLists reloads stored records from SQLite for the active media type.
func (m *Model) refreshLists() {
	if m.DB == nil {
		return
	}
	if m.MediaType == MediaComic {
		if list, err := db.GetAllComics(m.DB); err == nil {
			m.ComicsList = list
		}
	} else if m.MediaType == MediaAnime {
		if list, err := db.GetAllAnime(m.DB); err == nil {
			m.AnimeList = list
		}
	}
}

// getMediaConfig retrieves the appropriate configuration block for the active media type based on config.yaml structure.
func (m *Model) getMediaConfig() config.MediaConfig {
	switch m.MediaType {
		case MediaComic:
			return m.Cfg.Settings.Comic
		case MediaAnime:
			return m.Cfg.Settings.Anime
		default:
			return config.MediaConfig{Score: "default"}
	}
}

func comicFieldSpecs() []FieldSpec {
	return []FieldSpec{
		{
			Label:         "Title",
			Required:      true,
			GuideQuestion: "What is the official title of the comic or series?",
			Criteria:      []string{"Use exact title for clean archive indexing", "Required field before saving"},
		},
		{
			Label:         "Author",
			Required:      false,
			GuideQuestion: "Who wrote the story, script, or narrative concept?",
			Criteria:      []string{"List lead writer(s)", "Leave blank if unknown or anthology"},
		},
		{
			Label:         "Artist",
			Required:      false,
			GuideQuestion: "Who is responsible for the primary artwork or illustration?",
			Criteria:      []string{"Credit penciler/illustrator", "Useful for tracking visual collaborators"},
		},
		{
			Label:         "Publisher",
			Required:      false,
			GuideQuestion: "Which imprint or publisher released the work?",
			Criteria:      []string{"Helps group editions and regional releases"},
		},
		{
			Label:         "Year",
			Required:      false,
			GuideQuestion: "In what year was the work or volume published?",
			Criteria:      []string{"Enter a 4-digit year (e.g. 2024)", "Leave empty if unverified"},
		},
		{
			Label:         "Plot",
			Required:      true,
			IsScore:       true,
			GuideQuestion: "How cohesive, engaging, and well-structured is the main storyline?",
			Criteria:      []string{"Narrative hook, stakes, and twists", "Consistency and payoff across arcs"},
		},
		{
			Label:         "World Building",
			Required:      true,
			IsScore:       true,
			GuideQuestion: "How believable, rich, and internally consistent is the setting?",
			Criteria:      []string{"Lore depth, rules, and faction dynamics", "Integration of setting with daily life"},
		},
		{
			Label:         "Character Dev",
			Required:      true,
			IsScore:       true,
			GuideQuestion: "Do characters feel distinct, motivated, and meaningfully developed?",
			Criteria:      []string{"Protagonist arc and supporting cast", "Dialogue voice and interpersonal chemistry"},
		},
		{
			Label:         "Drawing",
			Required:      true,
			IsScore:       true,
			GuideQuestion: "What is the technical quality and expressiveness of the linework and anatomy?",
			Criteria:      []string{"Line precision, proportions, and detail", "Consistency under high-action or emotional scenes"},
		},
		{
			Label:         "Direction",
			Required:      true,
			IsScore:       true,
			GuideQuestion: "How effectively does page composition guide attention and mood?",
			Criteria:      []string{"Framing, camera angles, and focal points", "Dramatic emphasis on key reveals"},
		},
		{
			Label:         "Inking & Color",
			Required:      true,
			IsScore:       true,
			GuideQuestion: "How well do ink weights, screentones, or colors enhance depth and tone?",
			Criteria:      []string{"Contrast, shading, and palette harmony", "Atmosphere and visual separation"},
		},
		{
			Label:         "Paneling",
			Required:      true,
			IsScore:       true,
			GuideQuestion: "How readable, dynamic, and purposeful is the panel layout on each page?",
			Criteria:      []string{"Eye flow across panels and gutters", "Pacing variation via panel size and shape"},
		},
		{
			Label:         "Visual Pacing",
			Required:      true,
			IsScore:       true,
			GuideQuestion: "Does the story breathe naturally without rushing or dragging scenes?",
			Criteria:      []string{"Scene transitions and silent beats", "Tension buildup and release"},
		},
		{
			Label:         "Lettering",
			Required:      true,
			IsScore:       true,
			GuideQuestion: "Are speech bubbles, captions, and SFX clean, legible, and well placed?",
			Criteria:      []string{"Reading order clarity and bubble placement", "Integration of sound effects with art"},
		},
	}
}

func animeFieldSpecs() []FieldSpec {
	return []FieldSpec{
		{
			Label:         "Title",
			Required:      true,
			GuideQuestion: "What is the title of the anime series or film?",
			Criteria:      []string{"Use primary title consistently", "Required field before saving"},
		},
		{
			Label:         "Studio",
			Required:      false,
			GuideQuestion: "Which animation studio produced the title?",
			Criteria:      []string{"Main production studio (e.g. Kyoto Animation, MAPPA)"},
		},
		{
			Label:         "Director",
			Required:      false,
			GuideQuestion: "Who served as series or film director?",
			Criteria:      []string{"Series director (Kantoku) or episode/film director"},
		},
		{
			Label:         "Episodes",
			Required:      false,
			GuideQuestion: "How many episodes are included in this entry?",
			Criteria:      []string{"Integer count (e.g. 12, 24, or 1 for movie)"},
		},
		{
			Label:         "Year",
			Required:      false,
			GuideQuestion: "In what year did the anime air or release?",
			Criteria:      []string{"4-digit release/premiere year (e.g. 2025)"},
		},
		{
			Label:         "Plot",
			Required:      true,
			IsScore:       true,
			GuideQuestion: "How compelling, coherent, and well-paced is the overarching plot?",
			Criteria:      []string{"Premise execution, conflict, and resolution", "Avoidance of plot holes or filler drag"},
		},
		{
			Label:         "World Building",
			Required:      true,
			IsScore:       true,
			GuideQuestion: "How immersive and logical is the universe, lore, and system design?",
			Criteria:      []string{"World rules, history, and cultural texture", "Environmental storytelling"},
		},
		{
			Label:         "Character Dev",
			Required:      true,
			IsScore:       true,
			GuideQuestion: "How resonant are character motivations, growth, and relationships?",
			Criteria:      []string{"Emotional depth and arc progression", "Believable choices under pressure"},
		},
		{
			Label:         "Character Design",
			Required:      true,
			IsScore:       true,
			GuideQuestion: "Are character silhouettes, outfits, and expressions distinctive and faithful?",
			Criteria:      []string{"Visual identity and readability", "Consistency with source material or tone"},
		},
		{
			Label:         "Animations",
			Required:      true,
			IsScore:       true,
			GuideQuestion: "How fluid, impactful, and well-executed is the movement and sakuga?",
			Criteria:      []string{"Key animation, timing, and weight", "Action choreography or expressive acting"},
		},
		{
			Label:         "Direction",
			Required:      true,
			IsScore:       true,
			GuideQuestion: "How strong is the episode/scene staging, storyboard, and visual storytelling?",
			Criteria:      []string{"Shot composition, cuts, and visual metaphors", "Emotional framing of key moments"},
		},
		{
			Label:         "Backdrops",
			Required:      true,
			IsScore:       true,
			GuideQuestion: "How detailed, atmospheric, and cohesive are the background paintings?",
			Criteria:      []string{"Lighting, depth, and scenery detail", "Harmony with foreground characters"},
		},
		{
			Label:         "Opening / OP",
			Required:      true,
			IsScore:       true,
			GuideQuestion: "How effective are the opening song, visuals, and thematic mood?",
			Criteria:      []string{"Musical catchiness and editing sync", "Visual symbolism and tone setting"},
		},
		{
			Label:         "OST",
			Required:      true,
			IsScore:       true,
			GuideQuestion: "How well does the background score support scenes and evoke emotion?",
			Criteria:      []string{"Leitmotifs, instrumentation, and variety", "Placement during tense or emotional beats"},
		},
		{
			Label:         "Ending / ED",
			Required:      true,
			IsScore:       true,
			GuideQuestion: "How memorable is the ending sequence as a wind-down after each episode?",
			Criteria:      []string{"Song quality and visual concept", "Transition from main episode climax"},
		},
		{
			Label:         "Sync & SFX",
			Required:      true,
			IsScore:       true,
			GuideQuestion: "How crisp are sound effects, foley, and audio-visual synchronization?",
			Criteria:      []string{"Impact weight of SFX and ambience", "Lip-sync and audio cue alignment"},
		},
	}
}

func genericFieldSpecs() []FieldSpec {
	return []FieldSpec{
		{
			Label:         "Title",
			Required:      true,
			GuideQuestion: "What is the title of the work being evaluated?",
			Criteria:      []string{"Required field before saving"},
		},
		{
			Label:         "Creator",
			Required:      false,
			GuideQuestion: "Who is the primary creator, author, or director?",
			Criteria:      []string{"Optional metadata field"},
		},
		{
			Label:         "Year",
			Required:      false,
			GuideQuestion: "In what year was the work released?",
			Criteria:      []string{"Optional 4-digit year"},
		},
		{
			Label:         "Score",
			Required:      true,
			IsScore:       true,
			GuideQuestion: "What overall score does this work deserve?",
			Criteria:      []string{"Required score within configured scale"},
		},
	}
}

// initInputs initializes the form input fields dynamically based on the active media configuration.
func (m *Model) initInputs() {
	mediaCfg := m.getMediaConfig()
	_, _, scoreHint := GetScoreRange(mediaCfg.Score)

	if m.MediaType == MediaComic {
		m.FieldSpecs = comicFieldSpecs()
	} else if m.MediaType == MediaAnime {
		m.FieldSpecs = animeFieldSpecs()
	} else {
		m.FieldSpecs = genericFieldSpecs()
	}

	inputWidth := m.formInputWidth()
	inputs := make([]textinput.Model, 0, len(m.FieldSpecs))

	for i, spec := range m.FieldSpecs {
		t := textinput.New()
		reqMarker := ""
		if spec.Required {
			reqMarker = " *"
		}
		placeholder := spec.Label + reqMarker
		if spec.IsScore {
			placeholder = fmt.Sprintf("%s %s%s", spec.Label, scoreHint, reqMarker)
		}
		t.Placeholder = placeholder
		t.CharLimit = 100
		t.Width = inputWidth
		if i == 0 {
			t.Focus()
		}
		inputs = append(inputs, t)
	}

	m.Inputs = inputs
	m.FocusIndex = 0
	m.ActivePane = PaneMain
}

// formInputWidth computes a responsive textinput width based on current terminal width.
func (m Model) formInputWidth() int {
	if m.Width <= 0 {
		return 34
	}
	mainW := m.mainPaneWidth(m.Width)
	w := mainW - 14
	if w < 18 {
		return 18
	}
	if w > 54 {
		return 54
	}
	return w
}

// resizeInputs updates input widths when the terminal is resized.
func (m *Model) resizeInputs() {
	w := m.formInputWidth()
	for i := range m.Inputs {
		m.Inputs[i].Width = w
	}
}

// loadComicInputs populates form inputs with existing comic record values for editing.
func (m *Model) loadComicInputs(c models.Comic) {
	if len(m.Inputs) < 14 {
		return
	}
	m.Inputs[0].SetValue(c.Title)
	m.Inputs[1].SetValue(c.Author)
	m.Inputs[2].SetValue(c.Artist)
	m.Inputs[3].SetValue(c.Publisher)
	if c.Year > 0 {
		m.Inputs[4].SetValue(strconv.Itoa(c.Year))
	} else {
		m.Inputs[4].SetValue("")
	}
	m.Inputs[5].SetValue(fmt.Sprintf("%.1f", c.ScorePlot))
	m.Inputs[6].SetValue(fmt.Sprintf("%.1f", c.ScoreWorldBuilding))
	m.Inputs[7].SetValue(fmt.Sprintf("%.1f", c.ScoreCharacter))
	m.Inputs[8].SetValue(fmt.Sprintf("%.1f", c.ScoreDrawing))
	m.Inputs[9].SetValue(fmt.Sprintf("%.1f", c.ScoreDirection))
	m.Inputs[10].SetValue(fmt.Sprintf("%.1f", c.ScoreInkingColor))
	m.Inputs[11].SetValue(fmt.Sprintf("%.1f", c.ScorePaneling))
	m.Inputs[12].SetValue(fmt.Sprintf("%.1f", c.ScorePacing))
	m.Inputs[13].SetValue(fmt.Sprintf("%.1f", c.ScoreLettering))
}

// loadAnimeInputs populates form inputs with existing anime record values for editing.
func (m *Model) loadAnimeInputs(a models.Anime) {
	if len(m.Inputs) < 16 {
		return
	}
	m.Inputs[0].SetValue(a.Title)
	m.Inputs[1].SetValue(a.Studio)
	m.Inputs[2].SetValue(a.Director)
	if a.Episodes > 0 {
		m.Inputs[3].SetValue(strconv.Itoa(a.Episodes))
	} else {
		m.Inputs[3].SetValue("")
	}
	if a.Year > 0 {
		m.Inputs[4].SetValue(strconv.Itoa(a.Year))
	} else {
		m.Inputs[4].SetValue("")
	}
	m.Inputs[5].SetValue(fmt.Sprintf("%.1f", a.ScorePlot))
	m.Inputs[6].SetValue(fmt.Sprintf("%.1f", a.ScoreWorldBuilding))
	m.Inputs[7].SetValue(fmt.Sprintf("%.1f", a.ScoreCharacter))
	m.Inputs[8].SetValue(fmt.Sprintf("%.1f", a.ScoreCharDesign))
	m.Inputs[9].SetValue(fmt.Sprintf("%.1f", a.ScoreAnimations))
	m.Inputs[10].SetValue(fmt.Sprintf("%.1f", a.ScoreDirection))
	m.Inputs[11].SetValue(fmt.Sprintf("%.1f", a.ScoreBackdrops))
	m.Inputs[12].SetValue(fmt.Sprintf("%.1f", a.ScoreOP))
	m.Inputs[13].SetValue(fmt.Sprintf("%.1f", a.ScoreOST))
	m.Inputs[14].SetValue(fmt.Sprintf("%.1f", a.ScoreED))
	m.Inputs[15].SetValue(fmt.Sprintf("%.1f", a.ScoreSync))
}
