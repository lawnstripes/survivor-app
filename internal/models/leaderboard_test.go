package models

import (
	"math"
	"testing"
)

func intPtr(v int) *int { return &v }

func TestBuildLeaderboardExcludesInProgressSeasonAndMutuallyExclusiveBuckets(t *testing.T) {
	users := []User{
		{ID: 1, Name: "Alex", Slug: "alex"},
		{ID: 2, Name: "Jen", Slug: "jen"},
		{ID: 99, Name: "Sit-Out Bench", Slug: "bench"},
	}

	seasons := []Season{
		{ID: 1, Season: 47, Episodes: 14, Title: "Survivor 47"},
		{ID: 2, Season: 51, Episodes: 13, Title: "Survivor 51"}, // in progress (no winner)
	}

	contestants := []Contestant{
		// Season 47 (completed, max elim = 14, so FTC/Winner score = 15)
		// Alex: drafted Ep 1 boot (pre-merge), drafted Ep 10 juror, drafted Ep 14 juror
		{ID: 1, SeasonID: 1, OwnerID: intPtr(1), AddedEpisode: 1, EliminationEpisode: 1, MadeJury: false},
		{ID: 2, SeasonID: 1, OwnerID: intPtr(1), AddedEpisode: 1, EliminationEpisode: 10, MadeJury: true},
		{ID: 3, SeasonID: 1, OwnerID: intPtr(1), AddedEpisode: 1, EliminationEpisode: 14, MadeJury: true},

		// Jen: drafted Ep 2 pre-merge, drafted FTC runner-up (elim 0, not winner -> FTC only, NOT jury),
		//      bench pickup Ep 3 who WON (elim 0, is_winner true -> Win only, NOT FTC, NOT jury)
		{ID: 4, SeasonID: 1, OwnerID: intPtr(2), AddedEpisode: 1, EliminationEpisode: 2, MadeJury: false},
		{ID: 5, SeasonID: 1, OwnerID: intPtr(2), AddedEpisode: 1, EliminationEpisode: 0, MadeJury: false, IsWinner: false},
		{ID: 6, SeasonID: 1, OwnerID: intPtr(2), AddedEpisode: 3, EliminationEpisode: 0, MadeJury: false, IsWinner: true},

		// Season 51 (in progress: no winner -> must be excluded entirely!)
		{ID: 7, SeasonID: 2, OwnerID: intPtr(1), AddedEpisode: 1, EliminationEpisode: 1, MadeJury: false},
		{ID: 8, SeasonID: 2, OwnerID: intPtr(2), AddedEpisode: 1, EliminationEpisode: -1, MadeJury: false},
	}

	data := BuildLeaderboard(users, seasons, contestants, LeaderboardViewAll, "wins")

	if len(data.CompletedSeasons) != 1 || data.CompletedSeasons[0].Season != 47 {
		t.Fatalf("expected only Season 47 completed, got %+v", data.CompletedSeasons)
	}
	if len(data.Rows) != 2 {
		t.Fatalf("expected 2 non-bench rows, got %d", len(data.Rows))
	}

	// Jen should rank #1: 1 Win (bench), 1 FTC runner-up (drafted) — no double counting!
	jen := data.Rows[0]
	if jen.User.Name != "Jen" || jen.Rank != 1 {
		t.Fatalf("expected Jen at rank 1, got %s (rank %d)", jen.User.Name, jen.Rank)
	}
	if jen.SeasonWins != 1 || jen.FTCAppearances != 1 {
		t.Errorf("expected Jen wins=1 ftc=1 (no double count), got wins=%d ftc=%d", jen.SeasonWins, jen.FTCAppearances)
	}
	// Drafted partition for Jen: 0 wins + 1 FTC + 0 jury + 1 pre-merge == 2 drafted total
	if jen.DraftedTotal != 2 || jen.DraftedWins != 0 || jen.DraftedFTC != 1 || jen.DraftedJury != 0 || jen.DraftedPreMerge != 1 {
		t.Errorf("unexpected Jen drafted partition: %+v", jen)
	}
	if jen.DraftedWins+jen.DraftedFTC+jen.DraftedJury+jen.DraftedPreMerge != jen.DraftedTotal {
		t.Errorf("Jen drafted buckets do not sum to DraftedTotal")
	}
	if math.Abs(jen.DraftedAvgElimEp-8.5) > 1e-6 {
		t.Errorf("expected Jen drafted avg elim 8.5, got %.2f", jen.DraftedAvgElimEp)
	}

	// Bench partition for Jen: 1 win + 0 FTC + 0 jury + 0 pre-merge == 1 claim
	if jen.BenchClaims != 1 || jen.BenchWins != 1 || jen.BenchFTC != 0 || jen.BenchJury != 0 || jen.BenchPreMerge != 0 {
		t.Errorf("unexpected Jen bench partition: %+v", jen)
	}
	if jen.BenchWins+jen.BenchFTC+jen.BenchJury+jen.BenchPreMerge != jen.BenchClaims {
		t.Errorf("Jen bench buckets do not sum to BenchClaims")
	}
	if math.Abs(jen.BenchAvgElimEp-15.0) > 1e-6 || math.Abs(jen.BenchAvgEpsOwned-13.0) > 1e-6 {
		t.Errorf("expected Jen bench avg elim 15.0 and avg owned 13.0, got %.2f / %.2f", jen.BenchAvgElimEp, jen.BenchAvgEpsOwned)
	}

	// Alex should rank #2: 0 wins, 0 FTC, 2 jury, 1 pre-merge (Ep 1) == 3 drafted total
	alex := data.Rows[1]
	if alex.User.Name != "Alex" || alex.Rank != 2 {
		t.Fatalf("expected Alex at rank 2, got %s (rank %d)", alex.User.Name, alex.Rank)
	}
	if alex.DraftedTotal != 3 || alex.DraftedWins != 0 || alex.DraftedFTC != 0 || alex.DraftedJury != 2 || alex.DraftedPreMerge != 1 || alex.DraftedEp1Boots != 1 {
		t.Errorf("unexpected Alex drafted partition: %+v", alex)
	}
	if alex.DraftedWins+alex.DraftedFTC+alex.DraftedJury+alex.DraftedPreMerge != alex.DraftedTotal {
		t.Errorf("Alex drafted buckets do not sum to DraftedTotal")
	}
	if math.Abs(alex.DraftedAvgElimEp-(25.0/3.0)) > 1e-6 {
		t.Errorf("expected Alex avg elim 8.333, got %.4f", alex.DraftedAvgElimEp)
	}

	// Verify sorting by jury puts Alex #1
	jurySorted := BuildLeaderboard(users, seasons, contestants, LeaderboardViewAll, "jury")
	if jurySorted.Rows[0].User.Name != "Alex" {
		t.Errorf("expected Alex #1 when sorted by jury, got %s", jurySorted.Rows[0].User.Name)
	}

	// Verify sorting by ep1 puts Alex #1
	ep1Sorted := BuildLeaderboard(users, seasons, contestants, LeaderboardViewAll, "ep1")
	if ep1Sorted.Rows[0].User.Name != "Alex" {
		t.Errorf("expected Alex #1 when sorted by ep1, got %s", ep1Sorted.Rows[0].User.Name)
	}

	// Verify bench view defaults to bench_wins and ranks Jen #1
	benchView := BuildLeaderboard(users, seasons, contestants, LeaderboardViewBench, "")
	if benchView.SortBy != "bench_wins" || benchView.Rows[0].User.Name != "Jen" {
		t.Errorf("unexpected bench view sort/order: sort=%s top=%s", benchView.SortBy, benchView.Rows[0].User.Name)
	}
}
