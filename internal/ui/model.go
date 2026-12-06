package ui

import (
	"database/sql"
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"

	"media-rating-tui/internal/calculator"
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

// ActivePane identifies which panel has focus (Multi-pane views).
type ActivePane int

const (
	PaneMain ActivePane = iota
	PaneSideTop
	PaneSideBottom
)

// FieldKind distinguishes metadata fields from questionnaire score sections.
type FieldKind int

const (
	FieldMetadata FieldKind = iota
	FieldScore
)

// FieldSpec describes a dynamic input field generated from an EngineDefinition.
type FieldSpec struct {
	Kind          FieldKind
	Key           string
	Label         string
	Required      bool
	IsScore       bool
	BlockIndex    int
	BlockID       string
	BlockName     string
	BlockWeight   float64
	SectionID     string
	SectionName   string
	SectionWeight float64
	Questions     []string
}

// GetScoreRange returns the minimum, maximum, and display hint string for a score scale.
func GetScoreRange(scoreType config.ScoreType) (minVal, maxVal float64, labelHint string) {
	switch strings.ToLower(strings.TrimSpace(string(scoreType))) {
		case strings.ToLower(string(config.ScoreTypeDecimal)):
			return 0.0, 10.0, "(0-10)"
		case strings.ToLower(string(config.ScoreTypeStars)):
			return 0.0, 5.0, "(0-5)"
		default:
			return 0.0, 100.0, "(0-100)"
	}
}

// Model holds the complete TUI runtime state driven by YAML engine definitions.
type Model struct {
	DB            *sql.DB
	Store         *db.Store
	Cfg           config.Config
	EngineState   *models.EngineState
	State         ViewState
	ActivePane    ActivePane
	FocusIndex    int
	Inputs        []textinput.Model
	FieldSpecs    []FieldSpec
	Records       []db.EngineRecord
	Stats         *db.EngineStats
	ErrorMsg      string
	SuccessMsg    string
	Width         int
	Height        int
	EditingID     int64 // Non-zero when updating an existing record
	ArchiveCursor int   // Selected index in archive view
	ConfirmDelete bool  // True when awaiting confirmation to delete selected record
}

// Init satisfies the tea.Model interface requirement.
func (m Model) Init() tea.Cmd {
	return textinput.Blink
}

// NewModel instantiates the primary Bubble Tea model using dynamic YAML engines.
func NewModel(database *sql.DB, cfg config.Config, engineState *models.EngineState) Model {
	store := db.NewStore(database)
	state := engineState
	if state == nil || len(state.Engines) == 0 {
		engines, err := store.ReloadEngines()
		if err == nil && len(engines) > 0 {
			defs := make([]models.EngineDefinition, 0, len(engines))
			for _, eng := range engines {
				tbl, tblErr := db.SanitizeTableName(eng.Name)
				if tblErr != nil {
					continue
				}
				if _, ensureErr := store.EnsureEngineTable(eng); ensureErr != nil {
					continue
				}
				if def, defErr := models.NewEngineDefinition(eng, tbl); defErr == nil {
					defs = append(defs, def)
				}
			}
			if built, buildErr := models.NewEngineState(defs); buildErr == nil {
				state = built
			}
		}
	}

	m := Model{
		DB:          database,
		Store:       store,
		Cfg:         cfg,
		EngineState: state,
		State:       StateSelector,
		ActivePane:  PaneMain,
		Width:       120,
		Height:      36,
	}
	m.refreshActiveEngineData()
	m.initInputs()
	return m
}

// activeEngine returns the currently selected EngineDefinition, or a safe fallback if none is loaded.
func (m Model) activeEngine() models.EngineDefinition {
	if m.EngineState != nil {
		if eng, ok := m.EngineState.ActiveEngine(); ok {
			return eng
		}
	}
	return models.EngineDefinition{
		Name:      "Default",
		TableName: "defaults",
		ScoreType: config.ScoreTypeDefault,
		MinScore:  0,
		MaxScore:  100,
		RequiredMeta: []models.MetadataField{
			{Key: "title", Label: "Title", Required: true},
		},
		Blocks: []models.BlockDefinition{
			{
				ID:     "general",
				Name:   "General Evaluation",
				Weight: 1.0,
				Sections: []models.SectionDefinition{
					{
						ID:        "score_overall",
						Name:      "Overall Score",
						Weight:    1.0,
						Questions: []string{"How would you rate this item overall?"},
					},
				},
			},
		},
		SectionIDsOrder: []string{"score_overall"},
	}
}

// refreshActiveEngineData reloads records and aggregate statistics from SQLite for the active engine.
func (m *Model) refreshActiveEngineData() {
	eng := m.activeEngine()
	if m.Store == nil || m.DB == nil {
		m.Records = nil
		m.Stats = &db.EngineStats{EngineName: eng.Name, TableName: eng.TableName}
		return
	}

	cfg := eng.ToEngineConfig()
	if records, err := m.Store.GetAllEngineRecords(cfg); err == nil {
		m.Records = records
	} else {
		m.Records = nil
	}

	if stats, err := m.Store.GetEngineStats(cfg); err == nil {
		m.Stats = stats
	} else {
		m.Stats = &db.EngineStats{EngineName: eng.Name, TableName: eng.TableName}
	}
}

// initInputs builds textinputs and FieldSpecs dynamically from the active EngineDefinition.
func (m *Model) initInputs() {
	eng := m.activeEngine()
	_, _, scoreHint := GetScoreRange(eng.ScoreType)

	var specs []FieldSpec
	for _, meta := range eng.AllMetadata() {
		specs = append(specs, FieldSpec{
			Kind:     FieldMetadata,
			Key:      strings.ToLower(strings.TrimSpace(meta.Key)),
			       Label:    strings.TrimSpace(meta.Label),
			       Required: meta.Required,
			       IsScore:  false,
			       Questions: []string{
				       fmt.Sprintf("Enter %s metadata for %s.", strings.TrimSpace(meta.Label), eng.Name),
			       },
		})
	}

	for bIdx, block := range eng.Blocks {
		for _, sec := range block.Sections {
			var qs []string
			for _, q := range sec.Questions {
				cleaned := strings.TrimSpace(q)
				if cleaned != "" {
					qs = append(qs, cleaned)
				}
			}
			if len(qs) == 0 {
				qs = []string{fmt.Sprintf("Evaluate %s within %s.", strings.TrimSpace(sec.Name), strings.TrimSpace(block.Name))}
			}
			secKey := strings.ToLower(strings.TrimSpace(sec.ID))
			if sanitized, err := db.SanitizeIdentifier(sec.ID); err == nil && sanitized != "" {
				secKey = sanitized
			}
			specs = append(specs, FieldSpec{
				Kind:          FieldScore,
				Key:           secKey,
				Label:         strings.TrimSpace(sec.Name),
				       Required:      true,
				       IsScore:       true,
				       BlockIndex:    bIdx,
				       BlockID:       block.ID,
				       BlockName:     strings.TrimSpace(block.Name),
				       BlockWeight:   block.Weight,
				       SectionID:     sec.ID,
				       SectionName:   strings.TrimSpace(sec.Name),
				       SectionWeight: sec.Weight,
				       Questions:     qs,
			})
		}
	}

	m.FieldSpecs = specs
	inputWidth := m.formInputWidth()
	inputs := make([]textinput.Model, 0, len(specs))

	for i, spec := range specs {
		t := textinput.New()
		t.Prompt = ""
		reqMarker := ""
		if spec.Required {
			reqMarker = " *"
		}
		if spec.IsScore {
			t.Placeholder = fmt.Sprintf("%s %s%s", spec.Label, scoreHint, reqMarker)
		} else {
			t.Placeholder = spec.Label + reqMarker
		}
		t.CharLimit = 120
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
		return 28
	}
	mainW := m.mainPaneWidth(m.Width)
	w := mainW - 22
	if w < 14 {
		return 14
	}
	if w > 38 {
		return 38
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

// loadRecordInputs populates dynamic inputs from an existing EngineRecord for editing,
// scaling scores from the canonical 0-100 DB representation to the active engine scale.
func (m *Model) loadRecordInputs(rec db.EngineRecord) {
	eng := m.activeEngine()
	metaLookup := make(map[string]any, len(rec.Metadata))
	for k, v := range rec.Metadata {
		cleanK := strings.ToLower(strings.TrimSpace(k))
		if sanitized, err := db.SanitizeIdentifier(k); err == nil && sanitized != "" {
			cleanK = sanitized
		}
		metaLookup[cleanK] = v
	}
	scoreLookup := make(map[string]float64, len(rec.Scores))
	for k, v := range rec.Scores {
		cleanK := strings.ToLower(strings.TrimSpace(k))
		if sanitized, err := db.SanitizeIdentifier(k); err == nil && sanitized != "" {
			cleanK = sanitized
		}
		scoreLookup[cleanK] = v
	}

	for i, spec := range m.FieldSpecs {
		if i >= len(m.Inputs) {
			break
		}
		if spec.Kind == FieldMetadata {
			val, ok := metaLookup[spec.Key]
			if !ok || val == nil {
				if rawVal, rawOK := rec.Metadata[spec.Key]; rawOK && rawVal != nil {
					val = rawVal
					ok = true
				}
			}
			if ok && val != nil {
				switch typed := val.(type) {
					case string:
						m.Inputs[i].SetValue(typed)
					case int:
						if typed != 0 {
							m.Inputs[i].SetValue(strconv.Itoa(typed))
						} else {
							m.Inputs[i].SetValue("")
						}
					case int64:
						if typed != 0 {
							m.Inputs[i].SetValue(strconv.FormatInt(typed, 10))
						} else {
							m.Inputs[i].SetValue("")
						}
					case float64:
						if typed != 0 {
							m.Inputs[i].SetValue(strconv.FormatFloat(typed, 'f', -1, 64))
						} else {
							m.Inputs[i].SetValue("")
						}
					default:
						m.Inputs[i].SetValue(fmt.Sprint(typed))
				}
			}
		} else if spec.Kind == FieldScore {
			raw100, ok := scoreLookup[spec.Key]
			if !ok {
				if secKey, err := db.SanitizeIdentifier(spec.SectionID); err == nil {
					raw100 = scoreLookup[secKey]
				}
			}
			scaled := db.ScaleScoreFrom100(raw100, eng.ScoreType)
			m.Inputs[i].SetValue(formatInputScore(scaled, eng.ScoreType))
		}
	}
}

func formatInputScore(val float64, scoreType config.ScoreType) string {
	switch strings.ToLower(strings.TrimSpace(string(scoreType))) {
		case strings.ToLower(string(config.ScoreTypeDefault)):
			if math.Abs(val-math.Round(val)) < 1e-6 {
				return fmt.Sprintf("%.0f", math.Round(val))
			}
			return fmt.Sprintf("%.1f", val)
		default:
			if math.Abs(val-math.Round(val)) < 1e-6 {
				return fmt.Sprintf("%.0f", math.Round(val))
			}
			return fmt.Sprintf("%.1f", val)
	}
}

// metadataStartIndex returns the first FieldSpec index belonging to metadata fields.
func (m Model) metadataStartIndex() int {
	for i, spec := range m.FieldSpecs {
		if spec.Kind == FieldMetadata {
			return i
		}
	}
	return 0
}

// blockStartIndex returns the first FieldSpec index belonging to questionnaire block blockIdx.
func (m Model) blockStartIndex(blockIdx int) int {
	if blockIdx < 0 {
		return 0
	}
	for i, spec := range m.FieldSpecs {
		if spec.Kind == FieldScore && spec.BlockIndex == blockIdx {
			return i
		}
	}
	return 0
}

// collectMissingRequired checks all required fields and returns their labels and indices.
func (m Model) collectMissingRequired() ([]string, []int) {
	var missingLabels []string
	var missingIndices []int

	for i, spec := range m.FieldSpecs {
		if !spec.Required || i >= len(m.Inputs) {
			continue
		}
		if strings.TrimSpace(m.Inputs[i].Value()) == "" {
			missingLabels = append(missingLabels, spec.Label)
			missingIndices = append(missingIndices, i)
		}
	}
	return missingLabels, missingIndices
}

func (m Model) missingIndexSet() ([]int, map[int]bool) {
	return m.collectMissingRequiredIndexSet()
}

func (m Model) collectMissingRequiredIndexSet() ([]int, map[int]bool) {
	indices, _ := m.collectMissingRequiredIndices()
	set := make(map[int]bool, len(indices))
	for _, idx := range indices {
		set[idx] = true
	}
	return indices, set
}

func (m Model) collectMissingRequiredIndices() ([]int, []string) {
	var indices []int
	var labels []string
	for i, spec := range m.FieldSpecs {
		if !spec.Required || i >= len(m.Inputs) {
			continue
		}
		if strings.TrimSpace(m.Inputs[i].Value()) == "" {
			indices = append(indices, i)
			labels = append(labels, spec.Label)
		}
	}
	return indices, labels
}

// computeFinalScore100 evaluates scores given in the engine's configured scale
// and returns the final score normalized onto the canonical 0-100 scale.
func (m Model) computeFinalScore100(configuredScores map[string]float64) (float64, error) {
	eng := m.activeEngine()
	cfg := eng.ToEngineConfig()
	res, err := calculator.EvaluateEngine(cfg, configuredScores)
	if err != nil {
		return 0, err
	}
	// EvaluateEngine produces a normalized 0-10 summary score; convert to 0-100.
	score100 := res.FinalScore10 * 10.0
	if score100 < 0.0 {
		return 0.0, nil
	}
	if score100 > 100.0 {
		return 100.0, nil
	}
	return math.Round(score100*100.0) / 100.0, nil
}

// estimateLiveScore evaluates currently entered numeric scores (in the engine's configured scale)
// and returns the live score normalized on a 0-100 scale.
func (m Model) estimateLiveScore() (float64, bool) {
	eng := m.activeEngine()
	minVal, maxVal, _ := GetScoreRange(eng.ScoreType)
	configuredScores := make(map[string]float64)
	validCount := 0

	for i, spec := range m.FieldSpecs {
		if !spec.IsScore || i >= len(m.Inputs) {
			continue
		}
		rawStr := strings.TrimSpace(m.Inputs[i].Value())
		if rawStr == "" {
			continue
		}
		v, err := strconv.ParseFloat(rawStr, 64)
		if err != nil || math.IsNaN(v) || math.IsInf(v, 0) || v < minVal || v > maxVal {
			continue
		}
		configuredScores[spec.SectionID] = v
		validCount++
	}

	if validCount == 0 {
		return 0, false
	}

	score100, err := m.computeFinalScore100(configuredScores)
	if err != nil {
		return 0, false
	}
	return score100, true
}

// findSimilarRecords returns records from the active engine ordered by closeness to targetScore100.
// Returned SimilarTitle items have Score and Diff adapted to the active engine's scale.
func (m Model) findSimilarRecords(targetScore100 float64, limit int) []SimilarTitle {
	if limit <= 0 {
		limit = 5
	}
	if len(m.Records) == 0 {
		return nil
	}

	eng := m.activeEngine()
	scaledTarget := db.ScaleScoreFrom100(targetScore100, eng.ScoreType)

	items := make([]SimilarTitle, 0, len(m.Records))
	for _, rec := range m.Records {
		if m.EditingID > 0 && rec.ID == m.EditingID {
			continue
		}
		title := extractRecordTitle(rec)
		year := extractRecordYear(rec)
		scaledRecScore := db.ScaleScoreFrom100(rec.FinalScore, eng.ScoreType)
		items = append(items, SimilarTitle{
			Title: title,
			Year:  year,
			Score: scaledRecScore,
			Diff:  math.Abs(scaledRecScore - scaledTarget),
		})
	}

	sort.Slice(items, func(i, j int) bool {
		if items[i].Diff != items[j].Diff {
			return items[i].Diff < items[j].Diff
		}
		return items[i].Title < items[j].Title
	})

	if len(items) > limit {
		return items[:limit]
	}
	return items
}

func extractRecordTitle(rec db.EngineRecord) string {
	for _, key := range []string{"title", "name"} {
		if val, ok := rec.Metadata[key]; ok && val != nil {
			s := strings.TrimSpace(fmt.Sprint(val))
			if s != "" {
				return s
			}
		}
	}
	for _, val := range rec.Metadata {
		if val != nil {
			s := strings.TrimSpace(fmt.Sprint(val))
			if s != "" {
				return s
			}
		}
	}
	return fmt.Sprintf("Record #%d", rec.ID)
}

func extractRecordYear(rec db.EngineRecord) int {
	val, ok := rec.Metadata["year"]
	if !ok || val == nil {
		return 0
	}
	switch v := val.(type) {
		case int:
			return v
		case int64:
			return int(v)
		case float64:
			return int(v)
		case string:
			parsed, err := strconv.Atoi(strings.TrimSpace(v))
			if err == nil {
				return parsed
			}
	}
	return 0
}
