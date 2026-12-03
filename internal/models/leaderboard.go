package models

import (
	"fmt"
	"sort"
	"strings"
)

const (
	LeaderboardViewAll   = "all"
	LeaderboardViewBench = "bench"
)

type LeaderboardRow struct {
	Rank          int
	User          User
	SeasonsPlayed int

	// Overall team outcomes (includes both drafted picks and sit-out bench pickups).
	// Winner and FTC are mutually exclusive: FTC counts Final Tribal Council finalists who did not win.
	SeasonWins     int
	FTCAppearances int

	// Drafted roster stats (added_episode <= 1).
	// Mutually exclusive partition: DraftedTotal == DraftedWins + DraftedFTC + DraftedJury + DraftedPreMerge.
	DraftedTotal     int
	DraftedWins      int
	DraftedFTC       int
	DraftedJury      int
	DraftedPreMerge  int
	DraftedEp1Boots  int
	DraftedAvgElimEp float64

	// Sit-Out Bench pickup stats (added_episode > 1).
	// Mutually exclusive partition: BenchClaims == BenchWins + BenchFTC + BenchJury + BenchPreMerge.
	BenchClaims      int
	BenchWins        int
	BenchFTC         int
	BenchJury        int
	BenchPreMerge    int
	BenchAvgElimEp   float64
	BenchAvgEpsOwned float64
}

type LeaderboardHighlight struct {
	Label   string
	Icon    string
	Winners string
	Value   string
	Subtext string
}

type LeaderboardData struct {
	View             string
	SortBy           string
	CompletedSeasons []Season
	Rows             []LeaderboardRow
	Highlights       []LeaderboardHighlight
}

func (d LeaderboardData) SeasonRangeLabel() string {
	n := len(d.CompletedSeasons)
	if n == 0 {
		return "No completed seasons yet"
	}
	if n == 1 {
		return fmt.Sprintf("Season %d · 1 Completed Season", d.CompletedSeasons[0].Season)
	}
	first := d.CompletedSeasons[0].Season
	last := d.CompletedSeasons[n-1].Season
	return fmt.Sprintf("Seasons %d–%d · %d Completed Seasons", first, last, n)
}

// BuildLeaderboard computes all-time and sit-out bench stats strictly from completed seasons
// (seasons that have at least one contestant marked is_winner = true).
func BuildLeaderboard(users []User, seasons []Season, contestants []Contestant, viewMode, sortBy string) LeaderboardData {
	if viewMode != LeaderboardViewBench {
		viewMode = LeaderboardViewAll
	}

	seasonByID := make(map[int]Season, len(seasons))
	for _, s := range seasons {
		seasonByID[s.ID] = s
	}

	// Identify completed seasons (has winner) and each season's max elimination episode.
	hasWinner := make(map[int]bool)
	maxElimBySeason := make(map[int]int)
	for _, c := range contestants {
		if c.IsWinner {
			hasWinner[c.SeasonID] = true
		}
		if c.EliminationEpisode > maxElimBySeason[c.SeasonID] {
			maxElimBySeason[c.SeasonID] = c.EliminationEpisode
		}
	}

	completedSeasons := make([]Season, 0, len(hasWinner))
	completedSeasonIDs := make(map[int]bool, len(hasWinner))
	for seasonID := range hasWinner {
		completedSeasonIDs[seasonID] = true
		if s, ok := seasonByID[seasonID]; ok {
			completedSeasons = append(completedSeasons, s)
			if maxElimBySeason[seasonID] <= 0 && s.Episodes > 0 {
				maxElimBySeason[seasonID] = s.Episodes
			}
		}
	}
	sort.Slice(completedSeasons, func(i, j int) bool {
		return completedSeasons[i].Season < completedSeasons[j].Season
	})

	type accumulator struct {
		row              LeaderboardRow
		seasonsSet       map[int]bool
		draftedElimSum   int
		benchElimSum     int
		benchEpsOwnedSum int
	}

	accs := make(map[int]*accumulator, len(users))
	for _, u := range users {
		if u.Slug == "bench" {
			continue
		}
		accs[u.ID] = &accumulator{
			row:        LeaderboardRow{User: u},
			seasonsSet: make(map[int]bool),
		}
	}

	for _, c := range contestants {
		if !completedSeasonIDs[c.SeasonID] || c.OwnerID == nil {
			continue
		}
		acc, ok := accs[*c.OwnerID]
		if !ok {
			continue
		}

		acc.seasonsSet[c.SeasonID] = true

		// Classify into 4 mutually exclusive outcome buckets:
		// Winner | FTC (runner-up) | Jury | Pre-Merge Boot
		isWinner := c.IsWinner
		isFTCRunnerUp := !isWinner && c.EliminationEpisode <= 0
		isJuror := !isWinner && !isFTCRunnerUp && c.MadeJury
		isPreMerge := !isWinner && !isFTCRunnerUp && !isJuror

		ftcScore := maxElimBySeason[c.SeasonID] + 1
		effectiveElim := c.EliminationEpisode
		if isWinner || isFTCRunnerUp {
			effectiveElim = ftcScore
		}

		if isWinner {
			acc.row.SeasonWins++
		} else if isFTCRunnerUp {
			acc.row.FTCAppearances++
		}

		if c.AddedEpisode > 1 {
			acc.row.BenchClaims++
			switch {
			case isWinner:
				acc.row.BenchWins++
			case isFTCRunnerUp:
				acc.row.BenchFTC++
			case isJuror:
				acc.row.BenchJury++
			case isPreMerge:
				acc.row.BenchPreMerge++
			}
			acc.benchElimSum += effectiveElim
			epsOwned := effectiveElim - c.AddedEpisode + 1
			if epsOwned < 1 {
				epsOwned = 1
			}
			acc.benchEpsOwnedSum += epsOwned
		} else {
			acc.row.DraftedTotal++
			switch {
			case isWinner:
				acc.row.DraftedWins++
			case isFTCRunnerUp:
				acc.row.DraftedFTC++
			case isJuror:
				acc.row.DraftedJury++
			case isPreMerge:
				acc.row.DraftedPreMerge++
			}
			if c.EliminationEpisode == 1 {
				acc.row.DraftedEp1Boots++
			}
			acc.draftedElimSum += effectiveElim
		}
	}

	rows := make([]LeaderboardRow, 0, len(accs))
	for _, acc := range accs {
		if len(acc.seasonsSet) == 0 {
			continue
		}
		acc.row.SeasonsPlayed = len(acc.seasonsSet)
		if acc.row.DraftedTotal > 0 {
			acc.row.DraftedAvgElimEp = float64(acc.draftedElimSum) / float64(acc.row.DraftedTotal)
		}
		if acc.row.BenchClaims > 0 {
			acc.row.BenchAvgElimEp = float64(acc.benchElimSum) / float64(acc.row.BenchClaims)
			acc.row.BenchAvgEpsOwned = float64(acc.benchEpsOwnedSum) / float64(acc.row.BenchClaims)
		}
		rows = append(rows, acc.row)
	}

	sortBy = normalizeLeaderboardSort(viewMode, sortBy)
	sortLeaderboardRows(rows, viewMode, sortBy)
	for i := range rows {
		rows[i].Rank = i + 1
	}

	highlights := buildLeaderboardHighlights(rows, viewMode)

	return LeaderboardData{
		View:             viewMode,
		SortBy:           sortBy,
		CompletedSeasons: completedSeasons,
		Rows:             rows,
		Highlights:       highlights,
	}
}

func normalizeLeaderboardSort(viewMode, sortBy string) string {
	if viewMode == LeaderboardViewBench {
		switch sortBy {
		case "bench_wins", "bench_ftc", "bench_jury", "bench_pre_merge", "bench_claims", "bench_avg_elim", "bench_avg_owned":
			return sortBy
		default:
			return "bench_wins"
		}
	}
	switch sortBy {
	case "wins", "ftc", "jury", "pre_merge", "ep1", "avg_elim", "seasons":
		return sortBy
	default:
		return "wins"
	}
}

func sortLeaderboardRows(rows []LeaderboardRow, viewMode, sortBy string) {
	sort.Slice(rows, func(i, j int) bool {
		a, b := rows[i], rows[j]

		if viewMode == LeaderboardViewBench {
			switch sortBy {
			case "bench_claims":
				if a.BenchClaims != b.BenchClaims {
					return a.BenchClaims > b.BenchClaims
				}
			case "bench_ftc":
				if a.BenchFTC != b.BenchFTC {
					return a.BenchFTC > b.BenchFTC
				}
			case "bench_jury":
				if a.BenchJury != b.BenchJury {
					return a.BenchJury > b.BenchJury
				}
			case "bench_pre_merge":
				if a.BenchPreMerge != b.BenchPreMerge {
					return a.BenchPreMerge > b.BenchPreMerge
				}
			case "bench_avg_elim":
				if a.BenchAvgElimEp != b.BenchAvgElimEp {
					return a.BenchAvgElimEp > b.BenchAvgElimEp
				}
			case "bench_avg_owned":
				if a.BenchAvgEpsOwned != b.BenchAvgEpsOwned {
					return a.BenchAvgEpsOwned > b.BenchAvgEpsOwned
				}
			}
			// Default & tie-breaker order for Sit-Out Bench view
			if a.BenchWins != b.BenchWins {
				return a.BenchWins > b.BenchWins
			}
			if a.BenchFTC != b.BenchFTC {
				return a.BenchFTC > b.BenchFTC
			}
			if a.BenchAvgElimEp != b.BenchAvgElimEp {
				return a.BenchAvgElimEp > b.BenchAvgElimEp
			}
			if a.BenchClaims != b.BenchClaims {
				return a.BenchClaims > b.BenchClaims
			}
			return a.User.Name < b.User.Name
		}

		// All-Time view sorting
		switch sortBy {
		case "seasons":
			if a.SeasonsPlayed != b.SeasonsPlayed {
				return a.SeasonsPlayed > b.SeasonsPlayed
			}
		case "ftc":
			if a.FTCAppearances != b.FTCAppearances {
				return a.FTCAppearances > b.FTCAppearances
			}
		case "jury":
			if a.DraftedJury != b.DraftedJury {
				return a.DraftedJury > b.DraftedJury
			}
		case "pre_merge":
			if a.DraftedPreMerge != b.DraftedPreMerge {
				return a.DraftedPreMerge > b.DraftedPreMerge
			}
		case "ep1":
			if a.DraftedEp1Boots != b.DraftedEp1Boots {
				return a.DraftedEp1Boots > b.DraftedEp1Boots
			}
		case "avg_elim":
			if a.DraftedAvgElimEp != b.DraftedAvgElimEp {
				return a.DraftedAvgElimEp > b.DraftedAvgElimEp
			}
		}

		// Default & tie-breaker order: Wins -> FTC -> Avg Elim Ep -> Jury Picks -> Name
		if a.SeasonWins != b.SeasonWins {
			return a.SeasonWins > b.SeasonWins
		}
		if a.FTCAppearances != b.FTCAppearances {
			return a.FTCAppearances > b.FTCAppearances
		}
		if a.DraftedAvgElimEp != b.DraftedAvgElimEp {
			return a.DraftedAvgElimEp > b.DraftedAvgElimEp
		}
		if a.DraftedJury != b.DraftedJury {
			return a.DraftedJury > b.DraftedJury
		}
		return a.User.Name < b.User.Name
	})
}

func buildLeaderboardHighlights(rows []LeaderboardRow, viewMode string) []LeaderboardHighlight {
	if len(rows) == 0 {
		return nil
	}

	if viewMode == LeaderboardViewBench {
		highlights := make([]LeaderboardHighlight, 0, 4)

		if names, val := maxIntLeaders(rows, func(r LeaderboardRow) int { return r.BenchClaims }); val > 0 {
			highlights = append(highlights, LeaderboardHighlight{
				Label:   "Most Bench Claims",
				Icon:    "🪑",
				Winners: names,
				Value:   fmt.Sprintf("%d", val),
				Subtext: "total waiver pickups",
			})
		}
		if names, val := maxIntLeaders(rows, func(r LeaderboardRow) int { return r.BenchWins }); val > 0 {
			highlights = append(highlights, LeaderboardHighlight{
				Label:   "Bench Champion",
				Icon:    "👑",
				Winners: names,
				Value:   fmt.Sprintf("%d", val),
				Subtext: "winner claimed off bench",
			})
		}
		if names, val := maxFloatLeaders(rows, func(r LeaderboardRow) (float64, bool) {
			return r.BenchAvgElimEp, r.BenchClaims > 0
		}); val > 0 {
			highlights = append(highlights, LeaderboardHighlight{
				Label:   "Best Waiver Eye",
				Icon:    "🔥",
				Winners: names,
				Value:   fmt.Sprintf("Ep %.1f", val),
				Subtext: "avg bench elimination",
			})
		}
		if names, val := maxIntLeaders(rows, func(r LeaderboardRow) int { return r.BenchJury }); val > 0 {
			highlights = append(highlights, LeaderboardHighlight{
				Label:   "Bench Jury Picks",
				Icon:    "⚖️",
				Winners: names,
				Value:   fmt.Sprintf("%d", val),
				Subtext: "bench picks on the jury",
			})
		}
		return highlights
	}

	highlights := make([]LeaderboardHighlight, 0, 4)
	if names, val := maxIntLeaders(rows, func(r LeaderboardRow) int { return r.SeasonWins }); val > 0 {
		highlights = append(highlights, LeaderboardHighlight{
			Label:   "All-Time Champ",
			Icon:    "👑",
			Winners: names,
			Value:   fmt.Sprintf("%d", val),
			Subtext: "season wins",
		})
	}
	if names, val := maxFloatLeaders(rows, func(r LeaderboardRow) (float64, bool) {
		return r.DraftedAvgElimEp, r.DraftedTotal > 0
	}); val > 0 {
		highlights = append(highlights, LeaderboardHighlight{
			Label:   "Sharpest Drafter",
			Icon:    "🎯",
			Winners: names,
			Value:   fmt.Sprintf("Ep %.1f", val),
			Subtext: "avg drafted elimination",
		})
	}
	if names, val := maxIntLeaders(rows, func(r LeaderboardRow) int { return r.DraftedJury }); val > 0 {
		highlights = append(highlights, LeaderboardHighlight{
			Label:   "Most Jury Picks",
			Icon:    "⚖️",
			Winners: names,
			Value:   fmt.Sprintf("%d", val),
			Subtext: "drafted picks on the jury",
		})
	}
	if names, val := maxIntLeaders(rows, func(r LeaderboardRow) int { return r.DraftedEp1Boots }); val > 0 {
		highlights = append(highlights, LeaderboardHighlight{
			Label:   "Ep 1 Curse",
			Icon:    "💀",
			Winners: names,
			Value:   fmt.Sprintf("%d", val),
			Subtext: "first-episode boots",
		})
	}
	return highlights
}

func maxIntLeaders(rows []LeaderboardRow, getter func(LeaderboardRow) int) (string, int) {
	maxVal := 0
	var names []string
	for _, r := range rows {
		v := getter(r)
		if v > maxVal {
			maxVal = v
			names = []string{r.User.Name}
		} else if v == maxVal && v > 0 {
			names = append(names, r.User.Name)
		}
	}
	sort.Strings(names)
	return strings.Join(names, " & "), maxVal
}

func maxFloatLeaders(rows []LeaderboardRow, getter func(LeaderboardRow) (float64, bool)) (string, float64) {
	const eps = 1e-6
	maxVal := 0.0
	var names []string
	for _, r := range rows {
		v, ok := getter(r)
		if !ok {
			continue
		}
		if v > maxVal+eps {
			maxVal = v
			names = []string{r.User.Name}
		} else if maxVal > 0 && v >= maxVal-eps {
			names = append(names, r.User.Name)
		}
	}
	sort.Strings(names)
	return strings.Join(names, " & "), maxVal
}
