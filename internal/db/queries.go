package db

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"media-rating-tui/internal/config"
	"media-rating-tui/internal/models"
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

// InsertEngineRecord inserts a dynamic evaluation record into the engine's SQLite table.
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
		args = append(args, scoreMap[col])
	}

	cols = append(cols, `"final_score"`)
	placeholders = append(placeholders, "?")
	args = append(args, rec.FinalScore)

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

// GetEngineRecordsByScoreRange fetches records ordered by closeness to targetScore.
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

// UpdateEngineRecord updates an existing record by ID in the engine's SQLite table.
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
		args = append(args, scoreMap[col])
	}

	assignments = append(assignments, `"final_score" = ?`)
	args = append(args, rec.FinalScore, rec.ID)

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

// GetEngineStats computes aggregate count and min/avg/max final_score statistics for an engine.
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

// InsertComic persists a comic record into the SQLite database.
func InsertComic(db *sql.DB, c *models.Comic) error {
	query := `INSERT INTO comics (title, author, artist, publisher, year, score_plot, score_worldbuilding, score_character, score_drawing, score_direction, score_inking_color, score_paneling, score_pacing, score_lettering, final_score) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`
	res, err := db.Exec(query, c.Title, c.Author, c.Artist, c.Publisher, c.Year, c.ScorePlot, c.ScoreWorldBuilding, c.ScoreCharacter, c.ScoreDrawing, c.ScoreDirection, c.ScoreInkingColor, c.ScorePaneling, c.ScorePacing, c.ScoreLettering, c.FinalScore)
	if err != nil {
		return err
	}
	id, err := res.LastInsertId()
	if err == nil {
		c.ID = id
	}
	return nil
}

// InsertAnime persists an anime record into the SQLite database.
func InsertAnime(db *sql.DB, a *models.Anime) error {
	query := `INSERT INTO anime (title, studio, director, episodes, year, score_plot, score_worldbuilding, score_character, score_char_design, score_animations, score_direction, score_backdrops, score_op, score_ost, score_ed, score_sync, final_score) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`
	res, err := db.Exec(query, a.Title, a.Studio, a.Director, a.Episodes, a.Year, a.ScorePlot, a.ScoreWorldBuilding, a.ScoreCharacter, a.ScoreCharDesign, a.ScoreAnimations, a.ScoreDirection, a.ScoreBackdrops, a.ScoreOP, a.ScoreOST, a.ScoreED, a.ScoreSync, a.FinalScore)
	if err != nil {
		return err
	}
	id, err := res.LastInsertId()
	if err == nil {
		a.ID = id
	}
	return nil
}

// GetComicsByScoreRange fetches comics within a score delta for benchmarking.
func GetComicsByScoreRange(db *sql.DB, score float64, limit int) ([]models.Comic, error) {
	query := `SELECT id, title, author, artist, publisher, year, final_score, created_at FROM comics ORDER BY ABS(final_score - ?) ASC LIMIT ?`
	rows, err := db.Query(query, score, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var comics []models.Comic
	for rows.Next() {
		var c models.Comic
		if err := rows.Scan(&c.ID, &c.Title, &c.Author, &c.Artist, &c.Publisher, &c.Year, &c.FinalScore, &c.CreatedAt); err != nil {
			return nil, err
		}
		comics = append(comics, c)
	}
	return comics, nil
}

// GetAnimeByScoreRange fetches anime within a score delta for benchmarking.
func GetAnimeByScoreRange(db *sql.DB, score float64, limit int) ([]models.Anime, error) {
	query := `SELECT id, title, studio, director, episodes, year, final_score, created_at FROM anime ORDER BY ABS(final_score - ?) ASC LIMIT ?`
	rows, err := db.Query(query, score, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var animeList []models.Anime
	for rows.Next() {
		var a models.Anime
		if err := rows.Scan(&a.ID, &a.Title, &a.Studio, &a.Director, &a.Episodes, &a.Year, &a.FinalScore, &a.CreatedAt); err != nil {
			return nil, err
		}
		animeList = append(animeList, a)
	}
	return animeList, nil
}

// GetAllComics retrieves all recorded comics including all category scores.
func GetAllComics(db *sql.DB) ([]models.Comic, error) {
	query := `SELECT id, title, author, artist, publisher, year, score_plot, score_worldbuilding, score_character, score_drawing, score_direction, score_inking_color, score_paneling, score_pacing, score_lettering, final_score, created_at FROM comics ORDER BY created_at DESC`
	rows, err := db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var comics []models.Comic
	for rows.Next() {
		var c models.Comic
		if err := rows.Scan(&c.ID, &c.Title, &c.Author, &c.Artist, &c.Publisher, &c.Year, &c.ScorePlot, &c.ScoreWorldBuilding, &c.ScoreCharacter, &c.ScoreDrawing, &c.ScoreDirection, &c.ScoreInkingColor, &c.ScorePaneling, &c.ScorePacing, &c.ScoreLettering, &c.FinalScore, &c.CreatedAt); err != nil {
			return nil, err
		}
		comics = append(comics, c)
	}
	return comics, nil
}

// GetAllAnime retrieves all recorded anime including all category scores.
func GetAllAnime(db *sql.DB) ([]models.Anime, error) {
	query := `SELECT id, title, studio, director, episodes, year, score_plot, score_worldbuilding, score_character, score_char_design, score_animations, score_direction, score_backdrops, score_op, score_ost, score_ed, score_sync, final_score, created_at FROM anime ORDER BY created_at DESC`
	rows, err := db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var animeList []models.Anime
	for rows.Next() {
		var a models.Anime
		if err := rows.Scan(&a.ID, &a.Title, &a.Studio, &a.Director, &a.Episodes, &a.Year, &a.ScorePlot, &a.ScoreWorldBuilding, &a.ScoreCharacter, &a.ScoreCharDesign, &a.ScoreAnimations, &a.ScoreDirection, &a.ScoreBackdrops, &a.ScoreOP, &a.ScoreOST, &a.ScoreED, &a.ScoreSync, &a.FinalScore, &a.CreatedAt); err != nil {
			return nil, err
		}
		animeList = append(animeList, a)
	}
	return animeList, nil
}

// UpdateComic updates an existing comic record in SQLite.
func UpdateComic(db *sql.DB, c *models.Comic) error {
	query := `
	UPDATE comics SET
	title = ?, author = ?, artist = ?, publisher = ?, year = ?,
	score_plot = ?, score_worldbuilding = ?, score_character = ?,
	score_drawing = ?, score_direction = ?, score_inking_color = ?,
	score_paneling = ?, score_pacing = ?, score_lettering = ?, final_score = ?
	WHERE id = ?
	`
	_, err := db.Exec(query,
			  c.Title, c.Author, c.Artist, c.Publisher, c.Year,
		   c.ScorePlot, c.ScoreWorldBuilding, c.ScoreCharacter,
		   c.ScoreDrawing, c.ScoreDirection, c.ScoreInkingColor,
		   c.ScorePaneling, c.ScorePacing, c.ScoreLettering, c.FinalScore,
		   c.ID,
	)
	return err
}

// UpdateAnime updates an existing anime record in SQLite.
func UpdateAnime(db *sql.DB, a *models.Anime) error {
	query := `
	UPDATE anime SET
	title = ?, studio = ?, director = ?, episodes = ?, year = ?,
	score_plot = ?, score_worldbuilding = ?, score_character = ?,
	score_char_design = ?, score_animations = ?, score_direction = ?, score_backdrops = ?,
	score_op = ?, score_ost = ?, score_ed = ?, score_sync = ?, final_score = ?
	WHERE id = ?
	`
	_, err := db.Exec(query,
			  a.Title, a.Studio, a.Director, a.Episodes, a.Year,
		   a.ScorePlot, a.ScoreWorldBuilding, a.ScoreCharacter,
		   a.ScoreCharDesign, a.ScoreAnimations, a.ScoreDirection, a.ScoreBackdrops,
		   a.ScoreOP, a.ScoreOST, a.ScoreED, a.ScoreSync, a.FinalScore,
		   a.ID,
	)
	return err
}

// DeleteComic removes an existing comic record from SQLite by ID.
func DeleteComic(db *sql.DB, id int64) error {
	query := `DELETE FROM comics WHERE id = ?`
	_, err := db.Exec(query, id)
	return err
}

// DeleteAnime removes an existing anime record from SQLite by ID.
func DeleteAnime(db *sql.DB, id int64) error {
	query := `DELETE FROM anime WHERE id = ?`
	_, err := db.Exec(query, id)
	return err
}
