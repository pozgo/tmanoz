package handlers

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/pozgo/tmanoz/internal/models"
	"github.com/pozgo/tmanoz/internal/validation"
)

// GetTask returns a task detail modal partial
func (h *Handler) GetTask(w http.ResponseWriter, r *http.Request) {
	taskID, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		slog.Warn("invalid task ID", "error", err, "id", chi.URLParam(r, "id"))
		http.Error(w, "Invalid task ID", http.StatusBadRequest)
		return
	}

	task, err := h.db.GetTask(taskID)
	if err != nil {
		slog.Error("failed to get task", "error", err, "taskID", taskID)
		http.Error(w, "Task not found", http.StatusNotFound)
		return
	}

	// Check if timer is running
	runningTimer, err := h.db.GetRunningTimer(taskID)
	if err != nil {
		slog.Error("failed to get running timer", "error", err, "taskID", taskID)
	}
	timerRunning := runningTimer != nil

	// Check if we need the edit form or view
	if r.URL.Query().Get("edit") == "true" {
		renderTaskEditFormTempl(w, r, task)
	} else {
		renderTaskModalTempl(w, r, task, timerRunning)
	}
}

// CreateTask creates a new task
func (h *Handler) CreateTask(w http.ResponseWriter, r *http.Request) {
	// Parse form data
	if err := r.ParseForm(); err != nil {
		slog.Warn("failed to parse form", "error", err)
		http.Error(w, "Invalid form data", http.StatusBadRequest)
		return
	}

	columnID, err := strconv.ParseInt(r.FormValue("column_id"), 10, 64)
	if err != nil || columnID == 0 {
		// Default to first column
		columnID = 1
	}

	timeEstimate, _ := strconv.ParseInt(r.FormValue("time_estimate"), 10, 64) //nolint:errcheck // 0 is valid default

	// Parse labels from comma-separated string
	var labelList []string
	if labels := r.FormValue("labels"); labels != "" {
		for _, l := range strings.Split(labels, ",") {
			l = strings.TrimSpace(l)
			if l != "" {
				labelList = append(labelList, l)
			}
		}
	}

	// Validate labels
	if validateErr := validation.ValidateLabels(labelList); validateErr != nil {
		http.Error(w, validateErr.Error(), http.StatusBadRequest)
		return
	}

	title := strings.TrimSpace(r.FormValue("title"))
	description := r.FormValue("description")

	// Validate title
	if validateErr := validation.ValidateTitle(title); validateErr != nil {
		http.Error(w, validateErr.Error(), http.StatusBadRequest)
		return
	}

	// Validate description
	if validateErr := validation.ValidateDescription(description); validateErr != nil {
		http.Error(w, validateErr.Error(), http.StatusBadRequest)
		return
	}

	// Validate and sanitize priority
	priority := validation.SanitizePriority(r.FormValue("priority"))

	create := &models.TaskCreate{
		Title:        title,
		Description:  description,
		ColumnID:     columnID,
		Priority:     priority,
		DueDate:      r.FormValue("due_date"),
		TimeEstimate: timeEstimate,
		Labels:       labelList,
	}

	task, err := h.db.CreateTask(create)
	if err != nil {
		slog.Error("failed to create task", "error", err, "title", create.Title)
		http.Error(w, "Failed to create task", http.StatusInternalServerError)
		return
	}

	slog.Info("task created", "taskID", task.ID, "title", task.Title)

	// Return the full board (HTMX will swap the board container)
	board, err := h.db.GetBoard(1)
	if err != nil {
		slog.Error("failed to load board", "error", err)
		http.Error(w, "Failed to load board", http.StatusInternalServerError)
		return
	}
	renderBoardPartialTempl(w, r, board)
}

// UpdateTask updates a task
func (h *Handler) UpdateTask(w http.ResponseWriter, r *http.Request) {
	taskID, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		slog.Warn("invalid task ID", "error", err, "id", chi.URLParam(r, "id"))
		http.Error(w, "Invalid task ID", http.StatusBadRequest)
		return
	}

	// Parse form data - try multipart first, then fall back to regular form
	if parseErr := r.ParseMultipartForm(10 << 20); parseErr != nil {
		// Fall back to regular form parsing for urlencoded data
		if formErr := r.ParseForm(); formErr != nil {
			slog.Warn("failed to parse form", "error", formErr)
			http.Error(w, "Invalid form data", http.StatusBadRequest)
			return
		}
	}

	update := &models.TaskUpdate{}

	if title := r.FormValue("title"); title != "" {
		title = strings.TrimSpace(title)
		if validateErr := validation.ValidateTitle(title); validateErr != nil {
			http.Error(w, validateErr.Error(), http.StatusBadRequest)
			return
		}
		update.Title = &title
	}

	if desc := r.FormValue("description"); desc != "" || r.Form.Has("description") {
		if validateErr := validation.ValidateDescription(desc); validateErr != nil {
			http.Error(w, validateErr.Error(), http.StatusBadRequest)
			return
		}
		update.Description = &desc
	}

	if priority := r.FormValue("priority"); priority != "" {
		priority = validation.SanitizePriority(priority)
		update.Priority = &priority
	}

	if dueDate := r.FormValue("due_date"); dueDate != "" || r.Form.Has("due_date") {
		update.DueDate = &dueDate
	}

	if timeEstStr := r.FormValue("time_estimate"); timeEstStr != "" {
		if timeEst, parseErr := strconv.ParseInt(timeEstStr, 10, 64); parseErr == nil {
			update.TimeEstimate = &timeEst
		}
	}

	// Handle labels - comma-separated string
	if labels := r.FormValue("labels"); labels != "" || r.Form.Has("labels") {
		labelList := []string{} // Initialize as empty slice, not nil
		if labels != "" {
			for _, l := range strings.Split(labels, ",") {
				l = strings.TrimSpace(l)
				if l != "" {
					labelList = append(labelList, l)
				}
			}
		}
		if validateErr := validation.ValidateLabels(labelList); validateErr != nil {
			http.Error(w, validateErr.Error(), http.StatusBadRequest)
			return
		}
		update.Labels = labelList
	}

	_, err = h.db.UpdateTask(taskID, update)
	if err != nil {
		slog.Error("failed to update task", "error", err, "taskID", taskID)
		http.Error(w, "Failed to update task", http.StatusInternalServerError)
		return
	}

	slog.Info("task updated", "taskID", taskID)

	// Return the full board
	board, err := h.db.GetBoard(1)
	if err != nil {
		slog.Error("failed to load board", "error", err)
		http.Error(w, "Failed to load board", http.StatusInternalServerError)
		return
	}
	renderBoardPartialTempl(w, r, board)
}

// DeleteTask deletes a task
func (h *Handler) DeleteTask(w http.ResponseWriter, r *http.Request) {
	taskID, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		slog.Warn("invalid task ID", "error", err, "id", chi.URLParam(r, "id"))
		http.Error(w, "Invalid task ID", http.StatusBadRequest)
		return
	}

	if deleteErr := h.db.DeleteTask(taskID); deleteErr != nil {
		slog.Error("failed to delete task", "error", deleteErr, "taskID", taskID)
		http.Error(w, "Failed to delete task", http.StatusInternalServerError)
		return
	}

	slog.Info("task deleted", "taskID", taskID)

	// Return the full board
	board, err := h.db.GetBoard(1)
	if err != nil {
		slog.Error("failed to load board", "error", err)
		http.Error(w, "Failed to load board", http.StatusInternalServerError)
		return
	}
	renderBoardPartialTempl(w, r, board)
}

// MoveTask moves a task to a different column/position
func (h *Handler) MoveTask(w http.ResponseWriter, r *http.Request) {
	var move models.TaskMove
	if err := json.NewDecoder(r.Body).Decode(&move); err != nil {
		slog.Warn("invalid move request body", "error", err)
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if err := h.db.MoveTask(&move); err != nil {
		slog.Error("failed to move task", "error", err, "taskID", move.TaskID, "columnID", move.ColumnID)
		http.Error(w, "Failed to move task", http.StatusInternalServerError)
		return
	}

	slog.Info("task moved", "taskID", move.TaskID, "columnID", move.ColumnID, "position", move.Position)
	// Return success and trigger summary refresh
	w.Header().Set("HX-Trigger", "taskChanged")
	w.WriteHeader(http.StatusOK)
}

// StartTimer starts a timer for a task
func (h *Handler) StartTimer(w http.ResponseWriter, r *http.Request) {
	taskID, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		slog.Warn("invalid task ID", "error", err, "id", chi.URLParam(r, "id"))
		http.Error(w, "Invalid task ID", http.StatusBadRequest)
		return
	}

	_, err = h.db.StartTimer(taskID)
	if err != nil {
		slog.Warn("failed to start timer", "error", err, "taskID", taskID)
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	slog.Info("timer started", "taskID", taskID)

	// Return the task modal with timer running
	task, err := h.db.GetTask(taskID)
	if err != nil {
		slog.Error("failed to get task after starting timer", "error", err, "taskID", taskID)
		http.Error(w, "Task not found", http.StatusNotFound)
		return
	}
	renderTaskModalTempl(w, r, task, true)
}

// StopTimer stops a timer for a task
func (h *Handler) StopTimer(w http.ResponseWriter, r *http.Request) {
	taskID, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		slog.Warn("invalid task ID", "error", err, "id", chi.URLParam(r, "id"))
		http.Error(w, "Invalid task ID", http.StatusBadRequest)
		return
	}

	_, err = h.db.StopTimer(taskID)
	if err != nil {
		slog.Warn("failed to stop timer", "error", err, "taskID", taskID)
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	slog.Info("timer stopped", "taskID", taskID)

	// Return the task modal with timer stopped
	task, err := h.db.GetTask(taskID)
	if err != nil {
		slog.Error("failed to get task after stopping timer", "error", err, "taskID", taskID)
		http.Error(w, "Task not found", http.StatusNotFound)
		return
	}
	renderTaskModalTempl(w, r, task, false)
}
