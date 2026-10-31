package models

import "time"

type Anime struct {
	ID                 int64     `json:"id"`
	Title              string    `json:"title"`
	Studio             string    `json:"studio"`
	Director           string    `json:"director"`
	Episodes           int       `json:"episodes"`
	Year               int       `json:"year"`
	ScorePlot          float64   `json:"score_plot"`
	ScoreWorldBuilding float64   `json:"score_worldbuilding"`
	ScoreCharacter     float64   `json:"score_character"`
	ScoreCharDesign    float64   `json:"score_char_design"`
	ScoreAnimations    float64   `json:"score_animations"`
	ScoreDirection     float64   `json:"score_direction"`
	ScoreBackdrops     float64   `json:"score_backdrops"`
	ScoreOP            float64   `json:"score_op"`
	ScoreOST           float64   `json:"score_ost"`
	ScoreED            float64   `json:"score_ed"`
	ScoreSync          float64   `json:"score_sync"`
	FinalScore         float64   `json:"final_score"`
	CreatedAt          time.Time `json:"created_at"`
}
