package handlers

import (
	"log/slog"
	"net/http"
	"strconv"
)

// GetAutoCleanSettings returns the current auto-clean settings
func (h *Handler) GetAutoCleanSettings(w http.ResponseWriter, r *http.Request) {
	hours, err := h.db.GetAutoCleanHours()
	if err != nil {
		slog.Error("failed to get auto-clean hours", "error", err)
		http.Error(w, "Failed to get settings", http.StatusInternalServerError)
		return
	}

	// Render the settings content using Templ
	renderAutoCleanSettingsTempl(w, r, hours)
}

// SetAutoCleanSettings updates the auto-clean settings
func (h *Handler) SetAutoCleanSettings(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		slog.Warn("failed to parse form", "error", err)
		http.Error(w, "Invalid form data", http.StatusBadRequest)
		return
	}

	hoursStr := r.FormValue("auto_clean_hours")
	hours, err := strconv.Atoi(hoursStr)
	if err != nil || hours < 0 {
		hours = 0 // Default to disabled
	}

	if err := h.db.SetAutoCleanHours(hours); err != nil {
		slog.Error("failed to set auto-clean hours", "error", err)
		http.Error(w, "Failed to save settings", http.StatusInternalServerError)
		return
	}

	slog.Info("auto-clean hours updated", "hours", hours)

	// Return updated settings partial
	renderAutoCleanSettingsTempl(w, r, hours)
}
