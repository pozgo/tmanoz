package handlers

import (
	"net/http"

	"github.com/a-h/templ"
	"github.com/justinas/nosurf"
	"github.com/pozgo/tmanoz/internal/models"
	"github.com/pozgo/tmanoz/web/templates/components"
	"github.com/pozgo/tmanoz/web/templates/pages"
	"github.com/pozgo/tmanoz/web/templates/shared"
)

// renderTempl renders a templ component to the response writer
func renderTempl(w http.ResponseWriter, r *http.Request, component templ.Component) error {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	return component.Render(r.Context(), w)
}

// renderDashboardTempl renders the dashboard page using Templ
func renderDashboardTempl(w http.ResponseWriter, r *http.Request, board *models.Board, theme string) {
	csrfToken := nosurf.Token(r)
	component := pages.Dashboard(board, theme, csrfToken)
	if err := renderTempl(w, r, component); err != nil {
		http.Error(w, "Failed to render page", http.StatusInternalServerError)
	}
}

// renderSettingsTempl renders the settings page using Templ
func renderSettingsTempl(w http.ResponseWriter, r *http.Request, theme string) {
	csrfToken := nosurf.Token(r)
	component := pages.Settings(theme, csrfToken)
	if err := renderTempl(w, r, component); err != nil {
		http.Error(w, "Failed to render page", http.StatusInternalServerError)
	}
}

// renderBoardPartialTempl renders just the board columns using Templ
func renderBoardPartialTempl(w http.ResponseWriter, r *http.Request, board *models.Board) {
	w.Header().Set("HX-Trigger", "taskChanged")
	component := pages.BoardPartial(board.Columns)
	if err := renderTempl(w, r, component); err != nil {
		http.Error(w, "Failed to render board", http.StatusInternalServerError)
	}
}

// renderColumnsPartialTempl renders just the columns using Templ
func renderColumnsPartialTempl(w http.ResponseWriter, r *http.Request, columns []models.Column) {
	component := components.Columns(columns)
	if err := renderTempl(w, r, component); err != nil {
		http.Error(w, "Failed to render columns", http.StatusInternalServerError)
	}
}

// renderThemeToggleTempl renders the theme toggle button using Templ
func renderThemeToggleTempl(w http.ResponseWriter, r *http.Request, theme string) {
	component := shared.ThemeToggle(theme)
	if err := renderTempl(w, r, component); err != nil {
		http.Error(w, "Failed to render theme toggle", http.StatusInternalServerError)
	}
}

// renderTaskModalTempl renders the task modal content using Templ
func renderTaskModalTempl(w http.ResponseWriter, r *http.Request, task *models.Task, timerRunning bool) {
	component := components.TaskModalContent(task, timerRunning)
	if err := renderTempl(w, r, component); err != nil {
		http.Error(w, "Failed to render task modal", http.StatusInternalServerError)
	}
}

// renderTaskEditFormTempl renders the task edit form using Templ
func renderTaskEditFormTempl(w http.ResponseWriter, r *http.Request, task *models.Task) {
	component := components.TaskEditForm(task)
	if err := renderTempl(w, r, component); err != nil {
		http.Error(w, "Failed to render task edit form", http.StatusInternalServerError)
	}
}

// renderLabelsManagerTempl renders the labels manager modal content using Templ
func renderLabelsManagerTempl(w http.ResponseWriter, r *http.Request, labels []models.Label) {
	component := components.LabelsManagerContent(labels)
	if err := renderTempl(w, r, component); err != nil {
		http.Error(w, "Failed to render labels manager", http.StatusInternalServerError)
	}
}

// renderLabelsListTempl renders just the labels list using Templ
func renderLabelsListTempl(w http.ResponseWriter, r *http.Request, labels []models.Label) {
	component := components.LabelsList(labels)
	if err := renderTempl(w, r, component); err != nil {
		http.Error(w, "Failed to render labels list", http.StatusInternalServerError)
	}
}

// renderSummaryContentTempl renders the summary sidebar content using Templ
func renderSummaryContentTempl(w http.ResponseWriter, r *http.Request, summary *models.TaskSummary) {
	component := components.SummaryContent(summary)
	if err := renderTempl(w, r, component); err != nil {
		http.Error(w, "Failed to render summary", http.StatusInternalServerError)
	}
}

// renderAutoCleanSettingsTempl renders the auto-clean settings partial using Templ
func renderAutoCleanSettingsTempl(w http.ResponseWriter, r *http.Request, hours int) {
	component := components.AutoCleanSettings(hours)
	if err := renderTempl(w, r, component); err != nil {
		http.Error(w, "Failed to render settings", http.StatusInternalServerError)
	}
}

// renderBoardHeaderTempl renders the board header partial using Templ
func renderBoardHeaderTempl(w http.ResponseWriter, r *http.Request, name, description string) {
	component := components.BoardHeader(name, description)
	if err := renderTempl(w, r, component); err != nil {
		http.Error(w, "Failed to render board header", http.StatusInternalServerError)
	}
}
