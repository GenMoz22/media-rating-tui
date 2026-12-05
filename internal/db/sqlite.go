package db

import (
	"database/sql"
	"errors"
	"fmt"
	"os"
	"strings"
	"sync"
	"time"

	"media-rating-tui/internal/config"
	_ "github.com/mattn/go-sqlite3"
)

// Store manages SQLite connections and dynamic schemas for YAML-configured engines.
type Store struct {
	DB       *sql.DB
	mu       sync.RWMutex
	schemas  map[string]*EngineSchema
}

// NewStore creates a Store wrapping an existing *sql.DB connection.
func NewStore(sqlDB *sql.DB) *Store {
	return &Store{
		DB:      sqlDB,
		schemas: make(map[string]*EngineSchema),
	}
}

// GetSchema returns the registered schema for an engine name or table name.
func (s *Store) GetSchema(nameOrTable string) (*EngineSchema, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	key := strings.ToLower(strings.TrimSpace(nameOrTable))
	if sc, ok := s.schemas[key]; ok {
		return sc, true
	}
	for _, sc := range s.schemas {
		if strings.EqualFold(sc.EngineName, nameOrTable) || strings.EqualFold(sc.TableName, nameOrTable) {
			return sc, true
		}
	}
	return nil, false
}

// EnsureEngineTable creates or evolves the SQLite table for a single EngineConfig.
func (s *Store) EnsureEngineTable(cfg config.EngineConfig) (*EngineSchema, error) {
	schema, err := BuildEngineSchema(cfg)
	if err != nil {
		return nil, err
	}

	createSQL, err := BuildCreateTableSQL(schema)
	if err != nil {
		return nil, err
	}

	if _, err := s.DB.Exec(createSQL); err != nil {
		return nil, fmt.Errorf("failed to create table %q for engine %q: %w", schema.TableName, cfg.Name, err)
	}

	// Add any newly introduced columns if the YAML engine was expanded after initial creation.
	if err := s.syncMissingColumns(schema); err != nil {
		return nil, fmt.Errorf("failed to sync columns for table %q: %w", schema.TableName, err)
	}

	s.mu.Lock()
	s.schemas[strings.ToLower(strings.TrimSpace(cfg.Name))] = schema
	s.schemas[strings.ToLower(schema.TableName)] = schema
	s.mu.Unlock()

	return schema, nil
}

// SyncEngines ensures tables exist and are up to date for all loaded engine configurations.
func (s *Store) SyncEngines(engines []config.EngineConfig) error {
	var errs []error
	for _, eng := range engines {
		if _, err := s.EnsureEngineTable(eng); err != nil {
			errs = append(errs, err)
		}
	}
	return errors.Join(errs...)
}

// ReloadEnginesFromDir loads YAML engines from dir (seeding defaults if empty) and syncs their tables.
func (s *Store) ReloadEnginesFromDir(dir string) ([]config.EngineConfig, error) {
	engines, err := config.LoadEnginesFromDir(dir)
	if err != nil {
		return nil, err
	}
	if err := s.SyncEngines(engines); err != nil {
		return nil, err
	}
	return engines, nil
}

// ReloadEngines reloads YAML engines from the default Engine/ directory and syncs their tables.
func (s *Store) ReloadEngines() ([]config.EngineConfig, error) {
	return s.ReloadEnginesFromDir(config.ResolveEngineDir())
}

func (s *Store) syncMissingColumns(schema *EngineSchema) error {
	quotedTable, err := QuoteIdentifier(schema.TableName)
	if err != nil {
		return err
	}

	rows, err := s.DB.Query(fmt.Sprintf("PRAGMA table_info(%s)", quotedTable))
	if err != nil {
		return err
	}
	defer rows.Close()

	existingCols := make(map[string]struct{})
	for rows.Next() {
		var (
			cid        int
			name       string
			colType    string
			notNull    int
			dfltValue  sql.NullString
			pk         int
		)
		if err := rows.Scan(&cid, &name, &colType, &notNull, &dfltValue, &pk); err != nil {
			return err
		}
		existingCols[strings.ToLower(strings.TrimSpace(name))] = struct{}{}
	}
	if err := rows.Err(); err != nil {
		return err
	}

	type colSpec struct {
		name string
		def  string
	}

	var desired []colSpec
	for _, col := range schema.RequiredMetaCol {
		sqlType := schema.MetaColumnTypes[col]
		if sqlType == "" {
			sqlType = "TEXT"
		}
		// SQLite requires a default or constant expression when adding NOT NULL columns via ALTER TABLE.
		defaultClause := "DEFAULT ''"
			if sqlType == "INTEGER" || sqlType == "REAL" {
				defaultClause = "DEFAULT 0"
			}
			desired = append(desired, colSpec{name: col, def: fmt.Sprintf("%s NOT NULL %s", sqlType, defaultClause)})
	}

	for _, col := range schema.OptionalMetaCol {
		sqlType := schema.MetaColumnTypes[col]
		if sqlType == "" {
			sqlType = "TEXT"
		}
		desired = append(desired, colSpec{name: col, def: sqlType})
	}

	for _, col := range schema.ScoreColumns {
		desired = append(desired, colSpec{name: col, def: "REAL NOT NULL DEFAULT 0"})
	}

	for _, item := range desired {
		if _, exists := existingCols[strings.ToLower(item.name)]; exists {
			continue
		}
		qCol, err := QuoteIdentifier(item.name)
		if err != nil {
			return err
		}
		alterSQL := fmt.Sprintf("ALTER TABLE %s ADD COLUMN %s %s", quotedTable, qCol, item.def)
		if _, err := s.DB.Exec(alterSQL); err != nil {
			return err
		}
	}

	return nil
}

// InitDB opens the SQLite database connection, runs base schema initialization if present,
// and dynamically creates/syncs tables for all YAML engines when available.
func InitDB(dataSourceName string) (*sql.DB, error) {
	db, err := sql.Open("sqlite3", dataSourceName)
	if err != nil {
		return nil, err
	}

	if err := db.Ping(); err != nil {
		_ = db.Close()
		return nil, err
	}

	if schema, readErr := os.ReadFile("schema.sql"); readErr == nil {
		statements := strings.Split(string(schema), ";")
		for _, stmt := range statements {
			trimmed := strings.TrimSpace(stmt)
			if trimmed == "" {
				continue
			}
			if _, execErr := db.Exec(trimmed); execErr != nil {
				_ = db.Close()
				return nil, execErr
			}
		}
	}

	store := NewStore(db)
	if engines, engineErr := config.LoadEngines(); engineErr == nil {
		if syncErr := store.SyncEngines(engines); syncErr != nil {
			_ = db.Close()
			return nil, syncErr
		}
	}

	return db, nil
}

func parseSQLiteTimestamp(raw any) time.Time {
	switch v := raw.(type) {
		case time.Time:
			return v
		case string:
			formats := []string{
				time.RFC3339Nano,
				time.RFC3339,
				"2006-01-02 15:04:05.999999999-07:00",
				"2006-01-02 15:04:05",
				"2006-01-02",
			}
			for _, layout := range formats {
				if parsed, err := time.Parse(layout, strings.TrimSpace(v)); err == nil {
					return parsed
				}
			}
		case []byte:
			return parseSQLiteTimestamp(string(v))
	}
	return time.Time{}
}
