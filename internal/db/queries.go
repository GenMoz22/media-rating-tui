package db

import (
	"database/sql"
	"media-rating-tui/internal/models"
)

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
