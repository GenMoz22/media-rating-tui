package db

import (
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"
	"unicode"

	"media-rating-tui/internal/config"
)

var nonAlnumRegex = regexp.MustCompile(`[^a-z0-9_]+`)

// EngineRecord represents a single dynamically stored evaluation row for a YAML engine.
type EngineRecord struct {
	ID         int64
	EngineName string
	TableName  string
	Metadata   map[string]any
	Scores     map[string]float64
	FinalScore float64
	CreatedAt  time.Time
}

// EngineStats holds aggregate benchmark statistics for a dynamic engine table.
type EngineStats struct {
	EngineName string
	TableName  string
	TotalCount int
	AvgScore   float64
	MinScore   float64
	MaxScore   float64
}

// EngineSchema describes the sanitized SQL table structure derived from an EngineConfig.
type EngineSchema struct {
	EngineName      string
	TableName       string
	RequiredMetaCol []string
	OptionalMetaCol []string
	MetaColumnTypes map[string]string
	ScoreColumns    []string
}

// SanitizeIdentifier normalizes a raw engine, metadata, or section name into a safe
// lowercase snake_case SQL identifier containing only [a-z0-9_].
func SanitizeIdentifier(raw string) (string, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return "", errors.New("identifier cannot be empty")
	}

	var b strings.Builder
	b.Grow(len(trimmed))

	prevUnderscore := false
	for _, r := range strings.ToLower(trimmed) {
		switch {
			case unicode.IsLetter(r) && r <= unicode.MaxASCII:
				b.WriteRune(r)
				prevUnderscore = false
			case unicode.IsDigit(r) && r <= unicode.MaxASCII:
				b.WriteRune(r)
				prevUnderscore = false
			default:
				if !prevUnderscore && b.Len() > 0 {
					b.WriteByte('_')
					prevUnderscore = true
				}
		}
	}

	ident := nonAlnumRegex.ReplaceAllString(b.String(), "_")
	ident = strings.Trim(ident, "_")
	if ident == "" {
		return "", fmt.Errorf("identifier %q contains no valid ASCII alphanumeric characters", raw)
	}

	if ident[0] >= '0' && ident[0] <= '9' {
		ident = "col_" + ident
	}

	return ident, nil
}

// QuoteIdentifier wraps a sanitized SQL identifier in double quotes for safe SQLite interpolation.
func QuoteIdentifier(ident string) (string, error) {
	clean, err := SanitizeIdentifier(ident)
	if err != nil {
		return "", err
	}
	return `"` + clean + `"`, nil
}

// SanitizeTableName derives a pluralized, safe SQLite table name from an engine configuration.
func SanitizeTableName(engineName string) (string, error) {
	base, err := SanitizeIdentifier(engineName)
	if err != nil {
		return "", fmt.Errorf("invalid engine name for table: %w", err)
	}

	// Keep conventional pluralization for known media names while avoiding double 's'.
	switch base {
		case "anime", "comics":
			return base, nil
		case "comic":
			return "comics", nil
		default:
			if strings.HasSuffix(base, "s") {
				return base, nil
			}
			return base + "s", nil
	}
}

// inferMetaSQLType maps common metadata field names to SQLite column types.
func inferMetaSQLType(colName string) string {
	switch colName {
		case "year", "episodes", "volumes", "chapters", "season", "count":
			return "INTEGER"
		default:
			return "TEXT"
	}
}

// BuildEngineSchema builds a validated, deduplicated SQLite schema definition from an EngineConfig.
func BuildEngineSchema(cfg config.EngineConfig) (*EngineSchema, error) {
	if err := cfg.Validate(); err != nil {
		return nil, fmt.Errorf("invalid engine config: %w", err)
	}

	tableName, err := SanitizeTableName(cfg.Name)
	if err != nil {
		return nil, err
	}

	reserved := map[string]struct{}{
		"id":          {},
		"final_score": {},
		"created_at":  {},
	}

	seenCols := make(map[string]string)
	schema := &EngineSchema{
		EngineName:      cfg.Name,
		TableName:       tableName,
		RequiredMetaCol: make([]string, 0, len(cfg.Metadata.Required)),
		OptionalMetaCol: make([]string, 0, len(cfg.Metadata.Optional)),
		MetaColumnTypes: make(map[string]string),
		ScoreColumns:    make([]string, 0),
	}

	for _, field := range cfg.Metadata.Required {
		col, err := SanitizeIdentifier(field)
		if err != nil {
			return nil, fmt.Errorf("invalid required metadata field %q: %w", field, err)
		}
		if _, isReserved := reserved[col]; isReserved {
			return nil, fmt.Errorf("metadata field %q maps to reserved column %q", field, col)
		}
		if prevField, dup := seenCols[col]; dup {
			return nil, fmt.Errorf("duplicate column mapping %q from metadata fields %q and %q", col, prevField, field)
		}
		seenCols[col] = field
		schema.RequiredMetaCol = append(schema.RequiredMetaCol, col)
		schema.MetaColumnTypes[col] = inferMetaSQLType(col)
	}

	for _, field := range cfg.Metadata.Optional {
		col, err := SanitizeIdentifier(field)
		if err != nil {
			return nil, fmt.Errorf("invalid optional metadata field %q: %w", field, err)
		}
		if _, isReserved := reserved[col]; isReserved {
			return nil, fmt.Errorf("metadata field %q maps to reserved column %q", field, col)
		}
		if prevField, dup := seenCols[col]; dup {
			return nil, fmt.Errorf("duplicate column mapping %q from metadata fields %q and %q", col, prevField, field)
		}
		seenCols[col] = field
		schema.OptionalMetaCol = append(schema.OptionalMetaCol, col)
		schema.MetaColumnTypes[col] = inferMetaSQLType(col)
	}

	for _, block := range cfg.Questionnaire.Blocks {
		for _, sec := range block.Sections {
			rawID := sec.ID
			if strings.TrimSpace(rawID) == "" {
				rawID = sec.Name
			}
			col, err := SanitizeIdentifier(rawID)
			if err != nil {
				return nil, fmt.Errorf("invalid section identifier %q: %w", rawID, err)
			}
			if _, isReserved := reserved[col]; isReserved {
				return nil, fmt.Errorf("section %q maps to reserved column %q", rawID, col)
			}
			if prevSec, dup := seenCols[col]; dup {
				return nil, fmt.Errorf("duplicate score column %q across sections (%q and %q)", col, prevSec, rawID)
			}
			seenCols[col] = rawID
			schema.ScoreColumns = append(schema.ScoreColumns, col)
		}
	}

	if len(schema.ScoreColumns) == 0 {
		return nil, fmt.Errorf("engine %q defines no score columns", cfg.Name)
	}

	return schema, nil
}

// BuildCreateTableSQL generates a safe CREATE TABLE IF NOT EXISTS statement for an EngineSchema.
func BuildCreateTableSQL(schema *EngineSchema) (string, error) {
	if schema == nil {
		return "", errors.New("engine schema cannot be nil")
	}

	quotedTable, err := QuoteIdentifier(schema.TableName)
	if err != nil {
		return "", err
	}

	colDefs := []string{`"id" INTEGER PRIMARY KEY AUTOINCREMENT`}

	for _, col := range schema.RequiredMetaCol {
		qCol, err := QuoteIdentifier(col)
		if err != nil {
			return "", err
		}
		sqlType := schema.MetaColumnTypes[col]
		if sqlType == "" {
			sqlType = "TEXT"
		}
		colDefs = append(colDefs, fmt.Sprintf("%s %s NOT NULL", qCol, sqlType))
	}

	for _, col := range schema.OptionalMetaCol {
		qCol, err := QuoteIdentifier(col)
		if err != nil {
			return "", err
		}
		sqlType := schema.MetaColumnTypes[col]
		if sqlType == "" {
			sqlType = "TEXT"
		}
		colDefs = append(colDefs, fmt.Sprintf("%s %s", qCol, sqlType))
	}

	for _, col := range schema.ScoreColumns {
		qCol, err := QuoteIdentifier(col)
		if err != nil {
			return "", err
		}
		colDefs = append(colDefs, fmt.Sprintf("%s REAL NOT NULL DEFAULT 0", qCol))
	}

	colDefs = append(
		colDefs,
		`"final_score" REAL NOT NULL DEFAULT 0`,
		`"created_at" DATETIME DEFAULT CURRENT_TIMESTAMP`,
	)

	return fmt.Sprintf("CREATE TABLE IF NOT EXISTS %s (\n\t%s\n);", quotedTable, strings.Join(colDefs, ",\n\t")), nil
}
