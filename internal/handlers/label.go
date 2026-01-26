package handlers

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/pozgo/tmanoz/internal/validation"
)

// GetLabels returns all labels for the board
func (h *Handler) GetLabels(w http.ResponseWriter, r *http.Request) {
	labels, err := h.db.GetLabels(1) // Default board ID
	if err != nil {
		slog.Error("failed to get labels", "error", err)
		http.Error(w, "Failed to get labels", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(labels); err != nil {
		slog.Error("failed to encode labels", "error", err)
	}
}

// CreateLabel creates a new label
func (h *Handler) CreateLabel(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseMultipartForm(10 << 20); err != nil {
		if err := r.ParseForm(); err != nil {
			slog.Warn("failed to parse form", "error", err)
			http.Error(w, "Invalid form data", http.StatusBadRequest)
			return
		}
	}

	name := r.FormValue("name")
	color := r.FormValue("color")

	// Validate label name
	if err := validation.ValidateLabelName(name); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	// Validate and sanitize color
	color = validation.SanitizeLabelColor(color)

	_, err := h.db.CreateLabel(1, name, color) // Default board ID
	if err != nil {
		slog.Error("failed to create label", "error", err, "name", name, "color", color)
		http.Error(w, "Failed to create label", http.StatusInternalServerError)
		return
	}

	slog.Info("label created", "name", name, "color", color)
	// Return updated labels list as HTML using Templ
	labels, err := h.db.GetLabels(1)
	if err != nil {
		slog.Error("failed to get labels", "error", err)
		http.Error(w, "Failed to get labels", http.StatusInternalServerError)
		return
	}
	renderLabelsListTempl(w, r, labels)
}

// UpdateLabel updates a label's name and color
func (h *Handler) UpdateLabel(w http.ResponseWriter, r *http.Request) {
	labelID, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		slog.Warn("invalid label ID", "error", err, "id", chi.URLParam(r, "id"))
		http.Error(w, "Invalid label ID", http.StatusBadRequest)
		return
	}

	if parseErr := r.ParseMultipartForm(10 << 20); parseErr != nil {
		if formErr := r.ParseForm(); formErr != nil {
			slog.Warn("failed to parse form", "error", formErr)
			http.Error(w, "Invalid form data", http.StatusBadRequest)
			return
		}
	}

	name := r.FormValue("name")
	color := r.FormValue("color")

	// Validate label name
	if validateErr := validation.ValidateLabelName(name); validateErr != nil {
		http.Error(w, validateErr.Error(), http.StatusBadRequest)
		return
	}

	// Validate and sanitize color
	color = validation.SanitizeLabelColor(color)

	_, err = h.db.UpdateLabel(labelID, name, color)
	if err != nil {
		slog.Error("failed to update label", "error", err, "labelID", labelID)
		http.Error(w, "Failed to update label", http.StatusInternalServerError)
		return
	}

	slog.Info("label updated", "labelID", labelID, "name", name, "color", color)
	// Return updated labels list as HTML using Templ
	labels, err := h.db.GetLabels(1)
	if err != nil {
		slog.Error("failed to get labels", "error", err)
		http.Error(w, "Failed to get labels", http.StatusInternalServerError)
		return
	}
	renderLabelsListTempl(w, r, labels)
}

// DeleteLabel deletes a label
func (h *Handler) DeleteLabel(w http.ResponseWriter, r *http.Request) {
	labelID, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		slog.Warn("invalid label ID", "error", err, "id", chi.URLParam(r, "id"))
		http.Error(w, "Invalid label ID", http.StatusBadRequest)
		return
	}

	if deleteErr := h.db.DeleteLabel(labelID); deleteErr != nil {
		slog.Error("failed to delete label", "error", deleteErr, "labelID", labelID)
		http.Error(w, "Failed to delete label", http.StatusInternalServerError)
		return
	}

	slog.Info("label deleted", "labelID", labelID)
	// Return updated labels list as HTML using Templ
	labels, err := h.db.GetLabels(1)
	if err != nil {
		slog.Error("failed to get labels", "error", err)
		http.Error(w, "Failed to get labels", http.StatusInternalServerError)
		return
	}
	renderLabelsListTempl(w, r, labels)
}

// GetLabelsModal returns the label management modal content
func (h *Handler) GetLabelsModal(w http.ResponseWriter, r *http.Request) {
	labels, err := h.db.GetLabels(1)
	if err != nil {
		slog.Error("failed to get labels", "error", err)
		http.Error(w, "Failed to get labels", http.StatusInternalServerError)
		return
	}
	renderLabelsManagerTempl(w, r, labels)
}
