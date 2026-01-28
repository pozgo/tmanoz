package handlers

import (
	"fmt"
	"log/slog"
	"net/http"
)

// Dashboard renders the main dashboard page
func (h *Handler) Dashboard(w http.ResponseWriter, r *http.Request) {
	board, err := h.db.GetBoard(1) // Default board
	if err != nil {
		http.Error(w, "Failed to load board", http.StatusInternalServerError)
		return
	}

	// Get theme from cookie
	theme := "light"
	if cookie, err := r.Cookie("theme"); err == nil {
		theme = cookie.Value
	}

	// Render dashboard using Templ
	renderDashboardTempl(w, r, board, theme)
}

// Settings renders the settings page
func (h *Handler) Settings(w http.ResponseWriter, r *http.Request) {
	// Get theme from cookie
	theme := "light"
	if cookie, err := r.Cookie("theme"); err == nil {
		theme = cookie.Value
	}

	// Render settings using Templ
	renderSettingsTempl(w, r, theme)
}

// GetBoard returns the board partial (for HTMX refresh)
func (h *Handler) GetBoard(w http.ResponseWriter, r *http.Request) {
	board, err := h.db.GetBoard(1)
	if err != nil {
		http.Error(w, "Failed to load board", http.StatusInternalServerError)
		return
	}

	// Render board using Templ
	renderBoardPartialTempl(w, r, board)
}

// GetColumns returns just the columns (for HTMX refresh)
func (h *Handler) GetColumns(w http.ResponseWriter, r *http.Request) {
	columns, err := h.db.GetColumns(1)
	if err != nil {
		http.Error(w, "Failed to load columns", http.StatusInternalServerError)
		return
	}

	// Render columns using Templ
	renderColumnsPartialTempl(w, r, columns)
}

// ToggleTheme toggles between light and dark theme
func (h *Handler) ToggleTheme(w http.ResponseWriter, r *http.Request) {
	// Get current theme
	currentTheme := "light"
	if cookie, err := r.Cookie("theme"); err == nil {
		currentTheme = cookie.Value
	}

	// Toggle theme
	newTheme := "dark"
	if currentTheme == "dark" {
		newTheme = "light"
	}

	// Set cookie
	http.SetCookie(w, &http.Cookie{
		Name:     "theme",
		Value:    newTheme,
		Path:     "/",
		MaxAge:   365 * 24 * 60 * 60, // 1 year
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	})

	// Send HX-Trigger header to update theme on client
	w.Header().Set("HX-Trigger", fmt.Sprintf(`{"themeChanged": "%s"}`, newTheme))

	// Return theme toggle button partial using Templ
	renderThemeToggleTempl(w, r, newTheme)
}

// UpdateBoard updates the board name and/or description
func (h *Handler) UpdateBoard(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		slog.Warn("invalid form data", "error", err)
		http.Error(w, "Invalid form data", http.StatusBadRequest)
		return
	}

	name := r.FormValue("name")
	description := r.FormValue("description")

	if name == "" {
		http.Error(w, "Board name is required", http.StatusBadRequest)
		return
	}

	if err := h.db.UpdateBoard(1, name, description); err != nil {
		slog.Error("failed to update board", "error", err)
		http.Error(w, "Failed to update board", http.StatusInternalServerError)
		return
	}

	slog.Info("board updated", "name", name, "description", description)

	// Return the updated board header partial
	renderBoardHeaderTempl(w, r, name, description)
}
