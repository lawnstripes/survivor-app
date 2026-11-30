package models

import "time"

type Draft struct {
	Season      Season
	Contestants []Contestant
	Teams       map[User][]string // key: user value: contestant.knownby
}

const (
	BenchClaimStatusPending   = "pending"
	BenchClaimStatusCompleted = "completed"
)

type BenchClaim struct {
	ID                          int       `db:"id"`
	SeasonID                    int       `db:"season_id"`
	UserID                      int       `db:"user_id"`
	EliminatedContestantID      int       `db:"eliminated_contestant_id"`
	EliminationEpisode          int       `db:"elimination_episode"`
	ClaimedContestantID         *int      `db:"claimed_contestant_id"`
	Status                      string    `db:"status"`
	CreatedAt                   time.Time `db:"created_at"`
	UserName                    string    `db:"user_name"`
	UserSlug                    string    `db:"user_slug"`
	EliminatedContestantName    string    `db:"eliminated_contestant_name"`
	EliminatedContestantKnownBy string    `db:"eliminated_contestant_known_by"`
}

type BenchWaiverState struct {
	SeasonID       int
	PendingClaims  []BenchClaim
	AvailableBench []Contestant
}

func (b BenchWaiverState) HasActiveWaiver() bool {
	return len(b.PendingClaims) > 0 && len(b.AvailableBench) > 0
}

func (b BenchWaiverState) CurrentClaim() (BenchClaim, bool) {
	if !b.HasActiveWaiver() {
		return BenchClaim{}, false
	}
	return b.PendingClaims[0], true
}

func (b BenchWaiverState) CanUserClaim(currentUser User) bool {
	claim, ok := b.CurrentClaim()
	if !ok || currentUser.ID == 0 {
		return false
	}
	return currentUser.IsAdmin || currentUser.ID == claim.UserID
}

type AppData struct {
	CurrentSeason Season
	IsDraftActive bool `db:"draft_active"`
	Seasons       []Season
}

type TimelineRow struct {
	User          User
	ActivePlayers []Contestant
	Eliminations  map[int][]Contestant // Key = Episode Number. Value = Slice of contestants eliminated that episode
	Contestants   []Contestant         // used for the table view
	UserHasWinner bool
}

type UserProfile struct {
	User     User
	Seasons  []UserSeasonRecord
	BackPath string
}

type UserSeasonRecord struct {
	Season      Season
	Contestants []Contestant
	HasWinner   bool
}
