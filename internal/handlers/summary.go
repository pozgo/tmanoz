package handlers

import (
	"net/http"
)

// GetSummary returns the task summary sidebar content (HTMX partial)
func (h *Handler) GetSummary(w http.ResponseWriter, r *http.Request) {
	summary, err := h.db.GetTaskSummary(1) // Board ID 1 for now
	if err != nil {
		http.Error(w, "Failed to fetch summary", http.StatusInternalServerError)
		return
	}

	// Use Templ-based rendering
	renderSummaryContentTempl(w, r, summary)
}
