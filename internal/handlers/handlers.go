package handlers

import (
	"log/slog"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/justinas/nosurf"
	"github.com/pozgo/tmanoz/internal/config"
	"github.com/pozgo/tmanoz/internal/database"
)

// Handler holds all HTTP handlers and their dependencies
type Handler struct {
	db          *database.DB
	config      *config.Config
	csrfHandler *nosurf.CSRFHandler
}

// New creates a new Handler instance
func New(db *database.DB, cfg *config.Config) *Handler {
	return &Handler{
		db:     db,
		config: cfg,
	}
}

// Router creates and configures the HTTP router
func (h *Handler) Router() http.Handler {
	r := chi.NewRouter()

	// Middleware
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	// Basic authentication (if configured)
	r.Use(BasicAuth(h.config.AuthUsername, h.config.AuthPassword))

	// CSRF protection using nosurf - double-submit cookie pattern
	csrfHandler := nosurf.New(r)
	csrfHandler.SetBaseCookie(http.Cookie{
		Path:     "/",
		HttpOnly: true,
		Secure:   false, // Set to true in production with HTTPS
		SameSite: http.SameSiteLaxMode,
	})
	// For development over HTTP, tell nosurf that requests are NOT over TLS
	// This prevents strict Referer/Origin checking that fails in localhost
	csrfHandler.SetIsTLSFunc(func(r *http.Request) bool {
		return r.TLS != nil // Only true if actually using TLS
	})
	csrfHandler.SetFailureHandler(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		slog.Error("CSRF validation failed",
			"method", r.Method,
			"path", r.URL.Path,
			"reason", nosurf.Reason(r),
		)
		http.Error(w, "CSRF token invalid", http.StatusForbidden)
	}))

	// Store csrfHandler for use in returning the wrapped router
	h.csrfHandler = csrfHandler

	// Health check (simple, no auth required - useful for monitoring)
	r.Get("/health", func(w http.ResponseWriter, _ *http.Request) {
		//nolint:errcheck // health check response - best effort
		w.Write([]byte("OK"))
	})

	// Pages
	r.Get("/", h.Dashboard)
	r.Get("/settings", h.Settings)

	// API routes (HTMX partials)
	r.Route("/api", func(r chi.Router) {
		// Board
		r.Get("/board", h.GetBoard)
		r.Get("/board/columns", h.GetColumns)
		r.Post("/board/update", h.UpdateBoard)

		// Columns
		r.Post("/columns", h.CreateColumn)
		r.Put("/columns/{id}", h.UpdateColumn)
		r.Delete("/columns/{id}", h.DeleteColumn)
		r.Post("/columns/reorder", h.ReorderColumns)

		// Tasks
		r.Get("/tasks/{id}", h.GetTask)
		r.Post("/tasks", h.CreateTask)
		r.Put("/tasks/{id}", h.UpdateTask)
		r.Delete("/tasks/{id}", h.DeleteTask)
		r.Post("/tasks/move", h.MoveTask)

		// Time tracking
		r.Post("/tasks/{id}/timer/start", h.StartTimer)
		r.Post("/tasks/{id}/timer/stop", h.StopTimer)

		// Labels
		r.Get("/labels", h.GetLabels)
		r.Get("/labels/modal", h.GetLabelsModal)
		r.Post("/labels", h.CreateLabel)
		r.Put("/labels/{id}", h.UpdateLabel)
		r.Delete("/labels/{id}", h.DeleteLabel)

		// Theme
		r.Post("/theme", h.ToggleTheme)

		// Summary sidebar
		r.Get("/summary", h.GetSummary)

		// Settings
		r.Get("/settings/auto-clean", h.GetAutoCleanSettings)
		r.Post("/settings/auto-clean", h.SetAutoCleanSettings)
	})

	return h.csrfHandler
}
