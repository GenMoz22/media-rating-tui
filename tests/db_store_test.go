package tests

import (
	"database/sql"
	"math"
	"strings"
	"testing"

	_ "github.com/mattn/go-sqlite3"

	"media-rating-tui/internal/config"
	"media-rating-tui/internal/db"
)

func openMemorySQLite(t *testing.T) *sql.DB {
	t.Helper()
	sqlDB, err := sql.Open("sqlite3", ":memory:")
	if err != nil {
		t.Fatalf("failed to open in-memory sqlite database: %v", err)
	}
	t.Cleanup(func() {
		_ = sqlDB.Close()
	})
	return sqlDB
}

func TestDynamicSchemaAndCRUD_InMemorySQLite(t *testing.T) {
	sqlDB := openMemorySQLite(t)
	store := db.NewStore(sqlDB)

	cfg := config.EngineConfig{
		Name:  "Podcast",
		Score: string(config.ScoreTypeDecimal),
		Metadata: config.MetadataConfig{
			Required: []string{"Title"},
			Optional: []string{"Host", "Year"},
		},
		Questionnaire: config.QuestionnaireConfig{
			Blocks: []config.BlockConfig{
				{
					ID:     "content",
					Name:   "Content",
					Weight: 2.0,
					Sections: []config.SectionConfig{
						{ID: "score_guests", Name: "Guests & Topics", Weight: 1.0},
						{ID: "score_pacing", Name: "Pacing & Flow", Weight: 1.0},
					},
				},
			},
		},
	}

	schema, err := db.BuildEngineSchema(cfg)
	if err != nil {
		t.Fatalf("BuildEngineSchema failed: %v", err)
	}

	createSQL, err := db.BuildCreateTableSQL(schema)
	if err != nil {
		t.Fatalf("BuildCreateTableSQL failed: %v", err)
	}
	if !strings.HasPrefix(createSQL, "CREATE TABLE IF NOT EXISTS ") {
		t.Fatalf("expected CREATE TABLE IF NOT EXISTS statement, got: %s", createSQL)
	}
	if !strings.Contains(createSQL, `"title" TEXT NOT NULL`) {
		t.Errorf("expected required title column NOT NULL in SQL:\n%s", createSQL)
	}
	if !strings.Contains(createSQL, `"final_score" REAL NOT NULL DEFAULT 0`) {
		t.Errorf("expected final_score column in SQL:\n%s", createSQL)
	}

	if _, err := store.EnsureEngineTable(cfg); err != nil {
		t.Fatalf("EnsureEngineTable failed: %v", err)
	}

	// Insert record.
	rec := &db.EngineRecord{
		Metadata: map[string]any{
			"title": "Go Engineering Weekly",
			"host":  "Alex",
			"year":  2026,
		},
		Scores: map[string]float64{
			"score_guests": 9.0,
			"score_pacing": 8.0,
		},
		FinalScore: 8.5,
	}
	if err := store.InsertEngineRecord(cfg, rec); err != nil {
		t.Fatalf("InsertEngineRecord failed: %v", err)
	}
	if rec.ID <= 0 {
		t.Fatalf("expected inserted record ID > 0, got %d", rec.ID)
	}

	// Read all records.
	all, err := store.GetAllEngineRecords(cfg)
	if err != nil {
		t.Fatalf("GetAllEngineRecords failed: %v", err)
	}
	if len(all) != 1 {
		t.Fatalf("expected 1 record in table, got %d", len(all))
	}
	if math.Abs(all[0].FinalScore-8.5) > 1e-6 {
		t.Errorf("expected FinalScore 8.5, got %.2f", all[0].FinalScore)
	}

	// Update record.
	rec.Metadata["host"] = "Alex & Sam"
	rec.Scores["score_guests"] = 9.5
	rec.FinalScore = 8.75
	if err := store.UpdateEngineRecord(cfg, rec); err != nil {
		t.Fatalf("UpdateEngineRecord failed: %v", err)
	}

	updatedList, err := store.GetAllEngineRecords(cfg)
	if err != nil {
		t.Fatalf("GetAllEngineRecords after update failed: %v", err)
	}
	if math.Abs(updatedList[0].FinalScore-8.75) > 1e-6 {
		t.Errorf("expected updated FinalScore 8.75, got %.2f", updatedList[0].FinalScore)
	}

	// Stats query.
	stats, err := store.GetEngineStats(cfg)
	if err != nil {
		t.Fatalf("GetEngineStats failed: %v", err)
	}
	if stats.TotalCount != 1 || math.Abs(stats.AvgScore-8.75) > 1e-6 {
		t.Errorf("unexpected stats: count=%d avg=%.2f", stats.TotalCount, stats.AvgScore)
	}

	// Delete record.
	if err := store.DeleteEngineRecord(cfg, rec.ID); err != nil {
		t.Fatalf("DeleteEngineRecord failed: %v", err)
	}

	afterDelete, err := store.GetAllEngineRecords(cfg)
	if err != nil {
		t.Fatalf("GetAllEngineRecords after delete failed: %v", err)
	}
	if len(afterDelete) != 0 {
		t.Errorf("expected 0 records after delete, got %d", len(afterDelete))
	}
}
