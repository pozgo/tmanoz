package handlers

import (
	"net/http"
)

// CreateColumn creates a new column
func (h *Handler) CreateColumn(w http.ResponseWriter, r *http.Request) {
	// TODO: Implement column creation
	http.Error(w, "Not implemented", http.StatusNotImplemented)
}

// UpdateColumn updates a column
func (h *Handler) UpdateColumn(w http.ResponseWriter, r *http.Request) {
	// TODO: Implement column update
	http.Error(w, "Not implemented", http.StatusNotImplemented)
}

// DeleteColumn deletes a column
func (h *Handler) DeleteColumn(w http.ResponseWriter, r *http.Request) {
	// TODO: Implement column deletion
	http.Error(w, "Not implemented", http.StatusNotImplemented)
}

// ReorderColumns reorders columns
func (h *Handler) ReorderColumns(w http.ResponseWriter, r *http.Request) {
	// TODO: Implement column reordering
	http.Error(w, "Not implemented", http.StatusNotImplemented)
}
