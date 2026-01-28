package models

import (
	"database/sql"
	"encoding/json"
	"time"
)

// Task represents a task/card on the Kanban board
type Task struct {
	ID             int64        `db:"id" json:"id"`
	Title          string       `db:"title" json:"title"`
	Description    string       `db:"description" json:"description"` // Markdown content
	ColumnID       int64        `db:"column_id" json:"column_id"`
	Position       int          `db:"position" json:"position"` // Order in column
	Priority       string       `db:"priority" json:"priority"` // low, medium, high
	DueDate        sql.NullTime `db:"due_date" json:"due_date,omitempty"`
	TimeSpent      int64        `db:"time_spent" json:"time_spent"`       // Seconds
	TimeEstimate   int64        `db:"time_estimate" json:"time_estimate"` // Seconds
	Labels         string       `db:"labels" json:"labels"`               // JSON array of label IDs
	CreatedAt      time.Time    `db:"created_at" json:"created_at"`
	UpdatedAt      time.Time    `db:"updated_at" json:"updated_at"`
	DoneAt         sql.NullTime `db:"done_at" json:"done_at,omitempty"`   // When task was moved to Done column
	ResolvedLabels []Label      `db:"-" json:"resolved_labels,omitempty"` // Populated at runtime
	ColumnName     string       `db:"-" json:"column_name,omitempty"`     // Populated at runtime for summary view
}

// GetLabels returns the labels as a string slice
func (t *Task) GetLabels() []string {
	if t.Labels == "" {
		return []string{}
	}
	var labels []string
	if err := json.Unmarshal([]byte(t.Labels), &labels); err != nil {
		return []string{}
	}
	return labels
}

// SetLabels sets the labels from a string slice
func (t *Task) SetLabels(labels []string) {
	if len(labels) == 0 {
		t.Labels = "[]"
		return
	}
	data, err := json.Marshal(labels)
	if err != nil {
		t.Labels = "[]"
		return
	}
	t.Labels = string(data)
}

// IsOverdue checks if the task is past its due date (before today in local timezone)
func (t *Task) IsOverdue() bool {
	if !t.DueDate.Valid {
		return false
	}
	// Get today's date in local timezone (year, month, day only)
	now := time.Now()
	todayYear, todayMonth, todayDay := now.Year(), now.Month(), now.Day()

	// SQLite stores dates as "YYYY-MM-DD" which Go parses as UTC midnight
	// Extract just the date components from the due date
	dueDate := t.DueDate.Time.UTC()
	dueYear, dueMonth, dueDay := dueDate.Year(), dueDate.Month(), dueDate.Day()

	// Compare dates: overdue if due date is before today
	if dueYear < todayYear {
		return true
	}
	if dueYear > todayYear {
		return false
	}
	// Same year
	if dueMonth < todayMonth {
		return true
	}
	if dueMonth > todayMonth {
		return false
	}
	// Same year and month
	return dueDay < todayDay
}

// IsDueSoon checks if the task is due within the next 24 hours
func (t *Task) IsDueSoon() bool {
	if !t.DueDate.Valid {
		return false
	}
	return t.DueDate.Time.Before(time.Now().Add(24*time.Hour)) && !t.IsOverdue()
}

// FormattedTimeSpent returns a human-readable time spent string
func (t *Task) FormattedTimeSpent() string {
	return formatDuration(t.TimeSpent)
}

// FormattedTimeEstimate returns a human-readable time estimate string
func (t *Task) FormattedTimeEstimate() string {
	return formatDuration(t.TimeEstimate)
}

// Column represents a column on the Kanban board
type Column struct {
	ID       int64  `db:"id" json:"id"`
	BoardID  int64  `db:"board_id" json:"board_id"`
	Name     string `db:"name" json:"name"`
	Position int    `db:"position" json:"position"`
	Color    string `db:"color" json:"color"`         // CSS color class
	WipLimit int    `db:"wip_limit" json:"wip_limit"` // Work-in-progress limit (0 = unlimited)
	Tasks    []Task `json:"tasks,omitempty"`          // Tasks in this column
}

// IsOverWipLimit checks if the column has too many tasks
func (c *Column) IsOverWipLimit() bool {
	if c.WipLimit == 0 {
		return false
	}
	return len(c.Tasks) > c.WipLimit
}

// Board represents a Kanban board
type Board struct {
	ID          int64     `db:"id" json:"id"`
	Name        string    `db:"name" json:"name"`
	Description string    `db:"description" json:"description"`
	CreatedAt   time.Time `db:"created_at" json:"created_at"`
	UpdatedAt   time.Time `db:"updated_at" json:"updated_at"`
	Columns     []Column  `json:"columns,omitempty"` // Columns in this board
}

// TimeEntry represents a time tracking entry
type TimeEntry struct {
	ID        int64        `db:"id" json:"id"`
	TaskID    int64        `db:"task_id" json:"task_id"`
	StartTime time.Time    `db:"start_time" json:"start_time"`
	EndTime   sql.NullTime `db:"end_time" json:"end_time,omitempty"`
	Duration  int64        `db:"duration" json:"duration"` // Seconds
	Note      string       `db:"note" json:"note"`
}

// Label represents a reusable label with a color
type Label struct {
	ID      int64  `db:"id" json:"id"`
	BoardID int64  `db:"board_id" json:"board_id"`
	Name    string `db:"name" json:"name"`
	Color   string `db:"color" json:"color"` // DaisyUI color: primary, secondary, accent, info, success, warning, error
}

// LabelColors returns the available DaisyUI color options for labels
var LabelColors = []string{
	"primary",
	"secondary",
	"accent",
	"info",
	"success",
	"warning",
	"error",
}

// IsRunning checks if the timer is still running
func (te *TimeEntry) IsRunning() bool {
	return !te.EndTime.Valid
}

// FormattedDuration returns a human-readable duration string
func (te *TimeEntry) FormattedDuration() string {
	if te.IsRunning() {
		return formatDuration(int64(time.Since(te.StartTime).Seconds()))
	}
	return formatDuration(te.Duration)
}

// Settings represents user settings
type Settings struct {
	Theme string `json:"theme"` // light, dark, system
}

// Helper function to format duration
func formatDuration(seconds int64) string {
	if seconds == 0 {
		return "-"
	}
	h := seconds / 3600
	m := (seconds % 3600) / 60
	s := seconds % 60

	if h > 0 {
		return time.Duration(seconds * int64(time.Second)).String()
	}
	if m > 0 {
		return time.Duration(seconds * int64(time.Second)).String()
	}
	return time.Duration(s * int64(time.Second)).String()
}

// TaskCreate represents the data needed to create a task
type TaskCreate struct {
	Title        string   `json:"title"`
	Description  string   `json:"description"`
	ColumnID     int64    `json:"column_id"`
	Priority     string   `json:"priority"`
	DueDate      string   `json:"due_date"`
	TimeEstimate int64    `json:"time_estimate"`
	Labels       []string `json:"labels"`
}

// TaskUpdate represents the data needed to update a task
type TaskUpdate struct {
	Title        *string  `json:"title,omitempty"`
	Description  *string  `json:"description,omitempty"`
	Priority     *string  `json:"priority,omitempty"`
	DueDate      *string  `json:"due_date,omitempty"`
	TimeEstimate *int64   `json:"time_estimate,omitempty"`
	Labels       []string `json:"labels,omitempty"`
}

// TaskMove represents a task move operation
type TaskMove struct {
	TaskID   int64 `json:"task_id"`
	ColumnID int64 `json:"column_id"`
	Position int   `json:"position"`
}

// TaskSummary holds tasks grouped by due date category for the sidebar
type TaskSummary struct {
	Overdue  []Task `json:"overdue"`
	Today    []Task `json:"today"`
	Tomorrow []Task `json:"tomorrow"`
	NoDate   []Task `json:"no_date"`
}

// IsDueToday checks if the task is due today (in local timezone)
func (t *Task) IsDueToday() bool {
	if !t.DueDate.Valid {
		return false
	}
	// Get today's date in local timezone (year, month, day only)
	now := time.Now()
	todayYear, todayMonth, todayDay := now.Year(), now.Month(), now.Day()

	// SQLite stores dates as "YYYY-MM-DD" which Go parses as UTC midnight
	// Extract just the date components from the due date
	dueDate := t.DueDate.Time.UTC()
	dueYear, dueMonth, dueDay := dueDate.Year(), dueDate.Month(), dueDate.Day()

	// Compare dates: due today if same date
	return dueYear == todayYear && dueMonth == todayMonth && dueDay == todayDay
}

// IsDueTomorrow checks if the task is due tomorrow (in local timezone)
func (t *Task) IsDueTomorrow() bool {
	if !t.DueDate.Valid {
		return false
	}
	// Get tomorrow's date in local timezone
	tomorrow := time.Now().AddDate(0, 0, 1)
	tomorrowYear, tomorrowMonth, tomorrowDay := tomorrow.Year(), tomorrow.Month(), tomorrow.Day()

	// SQLite stores dates as "YYYY-MM-DD" which Go parses as UTC midnight
	// Extract just the date components from the due date
	dueDate := t.DueDate.Time.UTC()
	dueYear, dueMonth, dueDay := dueDate.Year(), dueDate.Month(), dueDate.Day()

	// Compare dates: due tomorrow if same date
	return dueYear == tomorrowYear && dueMonth == tomorrowMonth && dueDay == tomorrowDay
}
