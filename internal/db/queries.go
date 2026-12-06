package db

import (
	"database/sql"
	"errors"
	"fmt"
	"math"
	"strings"

	"media-rating-tui/internal/config"
)

func (s *Store) resolveSchema(cfg config.EngineConfig) (*EngineSchema, error) {
	if s != nil {
		if sc, ok := s.GetSchema(cfg.Name); ok {
			return sc, nil
		}
	}
	return BuildEngineSchema(cfg)
}

func normalizeLookupMap[T any](src map[string]T) (map[string]T, error) {
	out := make(map[string]T, len(src))
	for k, v := range src {
		cleanKey, err := SanitizeIdentifier(k)
		if err != nil {
			return nil, fmt.Errorf("invalid field key %q: %w", k, err)
		}
		out[cleanKey] = v
	}
	return out, nil
}

func validateRequiredMetadata(schema *EngineSchema, meta map[string]any) error {
	for _, reqCol := range schema.RequiredMetaCol {
		val, exists := meta[reqCol]
		if !exists || val == nil {
			return fmt.Errorf("missing required metadata field %q for engine %q", reqCol, schema.EngineName)
		}
		if strVal, ok := val.(string); ok && strings.TrimSpace(strVal) == "" {
			return fmt.Errorf("required metadata field %q cannot be empty for engine %q", reqCol, schema.EngineName)
		}
	}
	return nil
}

// scoreBoundsForType returns the native numeric range for a configured score type.
func scoreBoundsForType(scoreType config.ScoreType) (minVal, maxVal float64) {
	switch strings.ToLower(strings.TrimSpace(string(scoreType))) {
		case strings.ToLower(string(config.ScoreTypeDecimal)):
			return 0.0, 10.0
		case strings.ToLower(string(config.ScoreTypeStars)):
			return 0.0, 5.0
		default:
			return 0.0, 100.0
	}
}

// NormalizeScoreTo100 converts a score from the engine's configured scale into the canonical 0-100 scale.
func NormalizeScoreTo100(val float64, scoreType config.ScoreType) float64 {
	if math.IsNaN(val) || math.IsInf(val, 0) {
		return 0.0
	}
	minVal, maxVal := scoreBoundsForType(scoreType)
	if maxVal <= minVal {
		return clamp100(val)
	}
	pct := ((val - minVal) / (maxVal - minVal)) * 100.0
	return clamp100(pct)
}

// ScaleScoreFrom100 converts a canonical 0-100 score into the engine's configured scale.
func ScaleScoreFrom100(score100 float64, scoreType config.ScoreType) float64 {
	if math.IsNaN(score100) || math.IsInf(score100, 0) {
		return 0.0
	}
	clamped100 := clamp100(score100)
	minVal, maxVal := scoreBoundsForType(scoreType)
	if maxVal <= minVal {
		return clamped100
	}
	scaled := minVal + (clamped100/100.0)*(maxVal-minVal)
	return math.Round(scaled*100.0) / 100.0
}

func clamp100(v float64) float64 {
	if v < 0.0 {
		return 0.0
	}
	if v > 100.0 {
		return 100.0
	}
	return math.Round(v*100.0) / 100.0
}

// InsertEngineRecord inserts a dynamic evaluation record into the engine's SQLite table,
// persisting all category scores and final_score normalized on a 0-100 scale.
func (s *Store) InsertEngineRecord(cfg config.EngineConfig, rec *EngineRecord) error {
	if s == nil || s.DB == nil {
		return errors.New("database store is not initialized")
	}
	if rec == nil {
		return errors.New("record cannot be nil")
	}

	schema, err := s.resolveSchema(cfg)
	if err != nil {
		return err
	}

	quotedTable, err := QuoteIdentifier(schema.TableName)
	if err != nil {
		return err
	}

	metaMap, err := normalizeLookupMap(rec.Metadata)
	if err != nil {
		return err
	}
	if err := validateRequiredMetadata(schema, metaMap); err != nil {
		return err
	}

	scoreMap, err := normalizeLookupMap(rec.Scores)
	if err != nil {
		return err
	}

	var (
		cols         []string
		placeholders []string
		args         []any
	)

	allMetaCols := append(append([]string(nil), schema.RequiredMetaCol...), schema.OptionalMetaCol...)
	for _, col := range allMetaCols {
		qCol, err := QuoteIdentifier(col)
		if err != nil {
			return err
		}
		cols = append(cols, qCol)
		placeholders = append(placeholders, "?")
		args = append(args, metaMap[col])
	}

	for _, col := range schema.ScoreColumns {
		qCol, err := QuoteIdentifier(col)
		if err != nil {
			return err
		}
		cols = append(cols, qCol)
		placeholders = append(placeholders, "?")
		args = append(args, clamp100(scoreMap[col]))
	}

	cols = append(cols, `"final_score"`)
	placeholders = append(placeholders, "?")
	args = append(args, clamp100(rec.FinalScore))

	query := fmt.Sprintf(
		"INSERT INTO %s (%s) VALUES (%s)",
			     quotedTable,
			     strings.Join(cols, ", "),
			     strings.Join(placeholders, ", "),
	)

	res, err := s.DB.Exec(query, args...)
	if err != nil {
		return fmt.Errorf("failed to insert record into %q: %w", schema.TableName, err)
	}

	if id, idErr := res.LastInsertId(); idErr == nil {
		rec.ID = id
	}
	rec.EngineName = schema.EngineName
	rec.TableName = schema.TableName
	return nil
}

// GetAllEngineRecords retrieves all records for an engine ordered by creation timestamp descending.
// Scores in SQLite are stored on a 0-100 scale and returned directly for caller scale adaptation.
func (s *Store) GetAllEngineRecords(cfg config.EngineConfig) ([]EngineRecord, error) {
	if s == nil || s.DB == nil {
		return nil, errors.New("database store is not initialized")
	}

	schema, err := s.resolveSchema(cfg)
	if err != nil {
		return nil, err
	}

	quotedTable, err := QuoteIdentifier(schema.TableName)
	if err != nil {
		return nil, err
	}

	allMetaCols := append(append([]string(nil), schema.RequiredMetaCol...), schema.OptionalMetaCol...)
	selectCols := []string{`"id"`}
	for _, col := range allMetaCols {
		qCol, err := QuoteIdentifier(col)
		if err != nil {
			return nil, err
		}
		selectCols = append(selectCols, qCol)
	}
	for _, col := range schema.ScoreColumns {
		qCol, err := QuoteIdentifier(col)
		if err != nil {
			return nil, err
		}
		selectCols = append(selectCols, qCol)
	}
	selectCols = append(selectCols, `"final_score"`, `"created_at"`)

	query := fmt.Sprintf(
		"SELECT %s FROM %s ORDER BY created_at DESC, id DESC",
		strings.Join(selectCols, ", "),
			     quotedTable,
	)

	rows, err := s.DB.Query(query)
	if err != nil {
		return nil, fmt.Errorf("failed to query records from %q: %w", schema.TableName, err)
	}
	defer rows.Close()

	var records []EngineRecord
	for rows.Next() {
		var (
			id         int64
			metaVals   = make([]any, len(allMetaCols))
			scoreVals  = make([]sql.NullFloat64, len(schema.ScoreColumns))
			finalScore float64
			rawCreated any
			scanDest   = make([]any, 0, 1+len(allMetaCols)+len(schema.ScoreColumns)+2)
		)

		scanDest = append(scanDest, &id)
		for i := range allMetaCols {
			scanDest = append(scanDest, &metaVals[i])
		}
		for i := range schema.ScoreColumns {
			scanDest = append(scanDest, &scoreVals[i])
		}
		scanDest = append(scanDest, &finalScore, &rawCreated)

		if err := rows.Scan(scanDest...); err != nil {
			return nil, fmt.Errorf("failed to scan row from %q: %w", schema.TableName, err)
		}

		rec := EngineRecord{
			ID:         id,
			EngineName: schema.EngineName,
			TableName:  schema.TableName,
			Metadata:   make(map[string]any, len(allMetaCols)),
			Scores:     make(map[string]float64, len(schema.ScoreColumns)),
			FinalScore: finalScore,
			CreatedAt:  parseSQLiteTimestamp(rawCreated),
		}

		for i, col := range allMetaCols {
			if b, ok := metaVals[i].([]byte); ok {
				rec.Metadata[col] = string(b)
			} else {
				rec.Metadata[col] = metaVals[i]
			}
		}

		for i, col := range schema.ScoreColumns {
			if scoreVals[i].Valid {
				rec.Scores[col] = scoreVals[i].Float64
			} else {
				rec.Scores[col] = 0.0
			}
		}

		records = append(records, rec)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return records, nil
}

// GetEngineRecordsByScoreRange fetches records ordered by closeness to targetScore (on 0-100 scale).
func (s *Store) GetEngineRecordsByScoreRange(cfg config.EngineConfig, targetScore float64, limit int) ([]EngineRecord, error) {
	if s == nil || s.DB == nil {
		return nil, errors.New("database store is not initialized")
	}
	if limit <= 0 {
		limit = 5
	}

	schema, err := s.resolveSchema(cfg)
	if err != nil {
		return nil, err
	}

	quotedTable, err := QuoteIdentifier(schema.TableName)
	if err != nil {
		return nil, err
	}

	allMetaCols := append(append([]string(nil), schema.RequiredMetaCol...), schema.OptionalMetaCol...)
	selectCols := []string{`"id"`}
	for _, col := range allMetaCols {
		qCol, err := QuoteIdentifier(col)
		if err != nil {
			return nil, err
		}
		selectCols = append(selectCols, qCol)
	}
	selectCols = append(selectCols, `"final_score"`, `"created_at"`)

	query := fmt.Sprintf(
		"SELECT %s FROM %s ORDER BY ABS(final_score - ?) ASC LIMIT ?",
			     strings.Join(selectCols, ", "),
			     quotedTable,
	)

	rows, err := s.DB.Query(query, targetScore, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to query benchmark records from %q: %w", schema.TableName, err)
	}
	defer rows.Close()

	var records []EngineRecord
	for rows.Next() {
		var (
			id         int64
			metaVals   = make([]any, len(allMetaCols))
			finalScore float64
			rawCreated any
			scanDest   = make([]any, 0, 1+len(allMetaCols)+2)
		)

		scanDest = append(scanDest, &id)
		for i := range allMetaCols {
			scanDest = append(scanDest, &metaVals[i])
		}
		scanDest = append(scanDest, &finalScore, &rawCreated)

		if err := rows.Scan(scanDest...); err != nil {
			return nil, fmt.Errorf("failed to scan benchmark row from %q: %w", schema.TableName, err)
		}

		rec := EngineRecord{
			ID:         id,
			EngineName: schema.EngineName,
			TableName:  schema.TableName,
			Metadata:   make(map[string]any, len(allMetaCols)),
			Scores:     make(map[string]float64),
			FinalScore: finalScore,
			CreatedAt:  parseSQLiteTimestamp(rawCreated),
		}

		for i, col := range allMetaCols {
			if b, ok := metaVals[i].([]byte); ok {
				rec.Metadata[col] = string(b)
			} else {
				rec.Metadata[col] = metaVals[i]
			}
		}

		records = append(records, rec)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return records, nil
}

// UpdateEngineRecord updates an existing record by ID in the engine's SQLite table,
// storing scores and final_score normalized on a 0-100 scale.
func (s *Store) UpdateEngineRecord(cfg config.EngineConfig, rec *EngineRecord) error {
	if s == nil || s.DB == nil {
		return errors.New("database store is not initialized")
	}
	if rec == nil || rec.ID <= 0 {
		return errors.New("record with valid ID is required for update")
	}

	schema, err := s.resolveSchema(cfg)
	if err != nil {
		return err
	}

	quotedTable, err := QuoteIdentifier(schema.TableName)
	if err != nil {
		return err
	}

	metaMap, err := normalizeLookupMap(rec.Metadata)
	if err != nil {
		return err
	}
	if err := validateRequiredMetadata(schema, metaMap); err != nil {
		return err
	}

	scoreMap, err := normalizeLookupMap(rec.Scores)
	if err != nil {
		return err
	}

	var (
		assignments []string
		args        []any
	)

	allMetaCols := append(append([]string(nil), schema.RequiredMetaCol...), schema.OptionalMetaCol...)
	for _, col := range allMetaCols {
		qCol, err := QuoteIdentifier(col)
		if err != nil {
			return err
		}
		assignments = append(assignments, fmt.Sprintf("%s = ?", qCol))
		args = append(args, metaMap[col])
	}

	for _, col := range schema.ScoreColumns {
		qCol, err := QuoteIdentifier(col)
		if err != nil {
			return err
		}
		assignments = append(assignments, fmt.Sprintf("%s = ?", qCol))
		args = append(args, clamp100(scoreMap[col]))
	}

	assignments = append(assignments, `"final_score" = ?`)
	args = append(args, clamp100(rec.FinalScore), rec.ID)

	query := fmt.Sprintf(
		"UPDATE %s SET %s WHERE id = ?",
		quotedTable,
		strings.Join(assignments, ", "),
	)

	res, err := s.DB.Exec(query, args...)
	if err != nil {
		return fmt.Errorf("failed to update record %d in %q: %w", rec.ID, schema.TableName, err)
	}

	affected, err := res.RowsAffected()
	if err == nil && affected == 0 {
		return fmt.Errorf("record %d not found in %q", rec.ID, schema.TableName)
	}

	return nil
}

// DeleteEngineRecord deletes a record by ID from the engine's SQLite table.
func (s *Store) DeleteEngineRecord(cfg config.EngineConfig, id int64) error {
	if s == nil || s.DB == nil {
		return errors.New("database store is not initialized")
	}
	if id <= 0 {
		return errors.New("record ID must be greater than zero")
	}

	schema, err := s.resolveSchema(cfg)
	if err != nil {
		return err
	}

	quotedTable, err := QuoteIdentifier(schema.TableName)
	if err != nil {
		return err
	}

	query := fmt.Sprintf("DELETE FROM %s WHERE id = ?", quotedTable)
	res, err := s.DB.Exec(query, id)
	if err != nil {
		return fmt.Errorf("failed to delete record %d from %q: %w", id, schema.TableName, err)
	}

	affected, err := res.RowsAffected()
	if err == nil && affected == 0 {
		return fmt.Errorf("record %d not found in %q", id, schema.TableName)
	}

	return nil
}

// GetEngineStats computes aggregate count and min/avg/max final_score statistics (on 0-100 scale) for an engine.
func (s *Store) GetEngineStats(cfg config.EngineConfig) (*EngineStats, error) {
	if s == nil || s.DB == nil {
		return nil, errors.New("database store is not initialized")
	}

	schema, err := s.resolveSchema(cfg)
	if err != nil {
		return nil, err
	}

	quotedTable, err := QuoteIdentifier(schema.TableName)
	if err != nil {
		return nil, err
	}

	query := fmt.Sprintf(
		"SELECT COUNT(*), COALESCE(AVG(final_score), 0), COALESCE(MIN(final_score), 0), COALESCE(MAX(final_score), 0) FROM %s",
			     quotedTable,
	)

	var stats EngineStats
	stats.EngineName = schema.EngineName
	stats.TableName = schema.TableName

	if err := s.DB.QueryRow(query).Scan(&stats.TotalCount, &stats.AvgScore, &stats.MinScore, &stats.MaxScore); err != nil {
		return nil, fmt.Errorf("failed to compute statistics for %q: %w", schema.TableName, err)
	}

	return &stats, nil
}
