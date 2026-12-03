package db

import (
	"testing"

	"survivor-app/internal/db/migrations"
	"survivor-app/internal/models"

	"github.com/golang-migrate/migrate/v4"
	"github.com/golang-migrate/migrate/v4/database/sqlite3"
	"github.com/golang-migrate/migrate/v4/source/iofs"
)

func TestMadeJuryMigrationAndUpdate(t *testing.T) {
	database, err := InitDB(":memory:")
	if err != nil {
		t.Fatalf("failed to init in-memory db: %v", err)
	}
	defer database.Close()

	sourceDriver, err := iofs.New(migrations.FS, ".")
	if err != nil {
		t.Fatalf("failed to create migration source driver: %v", err)
	}
	dbDriver, err := sqlite3.WithInstance(database.DB, &sqlite3.Config{})
	if err != nil {
		t.Fatalf("failed to create migration db driver: %v", err)
	}
	m, err := migrate.NewWithInstance("iofs", sourceDriver, "sqlite3", dbDriver)
	if err != nil {
		t.Fatalf("failed to create migrate instance: %v", err)
	}
	if err := m.Up(); err != nil && err != migrate.ErrNoChange {
		t.Fatalf("failed to apply migrations: %v", err)
	}

	store := NewSqliteStore(database)
	contestants, err := store.GetAllContestants()
	if err != nil {
		t.Fatalf("GetAllContestants failed: %v", err)
	}
	if len(contestants) == 0 {
		t.Fatalf("expected seeded contestants")
	}

	// Verify S47 jury backfill on seeded data (8 jurors: Sierra through Teeny)
	seasons, err := store.GetAllSeasons()
	if err != nil {
		t.Fatalf("GetAllSeasons failed: %v", err)
	}
	seasonNumByID := make(map[int]int)
	for _, s := range seasons {
		seasonNumByID[s.ID] = s.Season
	}

	juryCountsBySeason := make(map[int]int)
	for _, c := range contestants {
		if c.MadeJury {
			juryCountsBySeason[seasonNumByID[c.SeasonID]]++
		}
	}
	for _, seasonNum := range []int{47, 48, 49} {
		if juryCountsBySeason[seasonNum] != 8 {
			t.Errorf("expected 8 backfilled jurors for season %d, got %d", seasonNum, juryCountsBySeason[seasonNum])
		}
	}

	// Verify UpdateContestant persists MadeJury changes
	target := contestants[0]
	orig := target.MadeJury
	target.MadeJury = !orig
	if err := store.UpdateContestant(&target); err != nil {
		t.Fatalf("UpdateContestant failed: %v", err)
	}
	reloaded, err := store.GetContestantByID(target.ID)
	if err != nil {
		t.Fatalf("GetContestantByID failed: %v", err)
	}
	if reloaded.MadeJury != !orig {
		t.Errorf("expected MadeJury=%v after update, got %v", !orig, reloaded.MadeJury)
	}

	// Verify BuildLeaderboard produces rows cleanly from migrated DB
	users, err := store.GetAllUsersNonBench()
	if err != nil {
		t.Fatalf("GetAllUsersNonBench failed: %v", err)
	}
	lb := models.BuildLeaderboard(users, seasons, contestants, models.LeaderboardViewAll, "wins")
	if len(lb.Rows) == 0 {
		t.Errorf("expected leaderboard rows from seeded completed seasons")
	}
}
