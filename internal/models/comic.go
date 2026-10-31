package models

import "time"

type Comic struct {
	ID                 int64     `json:"id"`
	Title              string    `json:"title"`
	Author             string    `json:"author"`
	Artist             string    `json:"artist"`
	Publisher          string    `json:"publisher"`
	Year               int       `json:"year"`
	ScorePlot          float64   `json:"score_plot"`
	ScoreWorldBuilding float64   `json:"score_worldbuilding"`
	ScoreCharacter     float64   `json:"score_character"`
	ScoreDrawing       float64   `json:"score_drawing"`
	ScoreDirection     float64   `json:"score_direction"`
	ScoreInkingColor   float64   `json:"score_inking_color"`
	ScorePaneling      float64   `json:"score_paneling"`
	ScorePacing        float64   `json:"score_pacing"`
	ScoreLettering     float64   `json:"score_lettering"`
	FinalScore         float64   `json:"final_score"`
	CreatedAt          time.Time `json:"created_at"`
}
