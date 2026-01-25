package handlers

import (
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

	// Render dashboard template
	renderDashboard(w, r, board, theme)
}

// Settings renders the settings page
func (h *Handler) Settings(w http.ResponseWriter, r *http.Request) {
	// Get theme from cookie
	theme := "light"
	if cookie, err := r.Cookie("theme"); err == nil {
		theme = cookie.Value
	}

	renderSettings(w, theme)
}

// GetBoard returns the board partial (for HTMX refresh)
func (h *Handler) GetBoard(w http.ResponseWriter, r *http.Request) {
	board, err := h.db.GetBoard(1)
	if err != nil {
		http.Error(w, "Failed to load board", http.StatusInternalServerError)
		return
	}

	renderBoardPartial(w, board)
}

// GetColumns returns just the columns (for HTMX refresh)
func (h *Handler) GetColumns(w http.ResponseWriter, r *http.Request) {
	columns, err := h.db.GetColumns(1)
	if err != nil {
		http.Error(w, "Failed to load columns", http.StatusInternalServerError)
		return
	}

	renderColumnsPartial(w, columns)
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

	// Return theme toggle button partial with updated state
	renderThemeToggle(w, newTheme)
}
