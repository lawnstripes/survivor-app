package handlers

import (
	"net/http"

	"survivor-app/internal/models"
	"survivor-app/view"
)

func (h *Handler) HandleLeaderboard(w http.ResponseWriter, r *http.Request) {
	users, err := h.Store.GetAllUsersNonBench()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	seasons, err := h.Store.GetAllSeasons()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	contestants, err := h.Store.GetAllContestants()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	viewMode := r.URL.Query().Get("view")
	sortBy := r.URL.Query().Get("sort")

	data := models.BuildLeaderboard(users, seasons, contestants, viewMode, sortBy)
	component := view.LeaderboardPage(data)

	if r.Header.Get("HX-Request") == "true" {
		component.Render(r.Context(), w)
		return
	}

	currentUser, _ := r.Context().Value(userKey).(models.User)
	pageData := h.pageDataForRequest(r)
	view.Layout("All-Time Leaderboard", component, pageData, currentUser, r.URL.Path).Render(r.Context(), w)
}
