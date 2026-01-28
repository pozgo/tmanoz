package database

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	_ "github.com/mattn/go-sqlite3"
	"github.com/pozgo/tmanoz/internal/models"
)

// DB wraps the sql.DB with application-specific methods
type DB struct {
	*sql.DB
}

// New creates a new database connection
func New(dataDir string) (*DB, error) {
	dbPath := filepath.Join(dataDir, "tmanoz.db")

	// SQLite connection string with busy timeout and other settings
	connStr := fmt.Sprintf("%s?_journal_mode=WAL&_foreign_keys=on&_busy_timeout=5000&_synchronous=NORMAL", dbPath)
	db, err := sql.Open("sqlite3", connStr)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	// Test connection
	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	// Set connection pool settings - allow more connections for reads
	db.SetMaxOpenConns(10)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(time.Hour)

	return &DB{db}, nil
}

// Migrate runs database migrations
func (db *DB) Migrate() error {
	migrations := []string{
		// Boards table
		`CREATE TABLE IF NOT EXISTS boards (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			name TEXT NOT NULL,
			description TEXT DEFAULT '',
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
		)`,

		// Columns table
		`CREATE TABLE IF NOT EXISTS columns (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			board_id INTEGER NOT NULL,
			name TEXT NOT NULL,
			position INTEGER NOT NULL DEFAULT 0,
			color TEXT DEFAULT 'primary',
			wip_limit INTEGER DEFAULT 0,
			FOREIGN KEY (board_id) REFERENCES boards(id) ON DELETE CASCADE
		)`,

		// Tasks table
		`CREATE TABLE IF NOT EXISTS tasks (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			title TEXT NOT NULL,
			description TEXT DEFAULT '',
			column_id INTEGER NOT NULL,
			position INTEGER NOT NULL DEFAULT 0,
			priority TEXT DEFAULT 'medium',
			due_date DATETIME,
			time_spent INTEGER DEFAULT 0,
			time_estimate INTEGER DEFAULT 0,
			labels TEXT DEFAULT '[]',
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY (column_id) REFERENCES columns(id) ON DELETE CASCADE
		)`,

		// Time entries table
		`CREATE TABLE IF NOT EXISTS time_entries (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			task_id INTEGER NOT NULL,
			start_time DATETIME NOT NULL,
			end_time DATETIME,
			duration INTEGER DEFAULT 0,
			note TEXT DEFAULT '',
			FOREIGN KEY (task_id) REFERENCES tasks(id) ON DELETE CASCADE
		)`,

		// Labels table
		`CREATE TABLE IF NOT EXISTS labels (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			board_id INTEGER NOT NULL,
			name TEXT NOT NULL,
			color TEXT DEFAULT 'primary',
			FOREIGN KEY (board_id) REFERENCES boards(id) ON DELETE CASCADE,
			UNIQUE(board_id, name)
		)`,

		// Indexes
		`CREATE INDEX IF NOT EXISTS idx_columns_board ON columns(board_id)`,
		`CREATE INDEX IF NOT EXISTS idx_tasks_column ON tasks(column_id)`,
		`CREATE INDEX IF NOT EXISTS idx_time_entries_task ON time_entries(task_id)`,
		`CREATE INDEX IF NOT EXISTS idx_labels_board ON labels(board_id)`,

		// Create default board if none exists
		`INSERT INTO boards (id, name, description)
		 SELECT 1, 'My Board', 'Default board'
		 WHERE NOT EXISTS (SELECT 1 FROM boards)`,

		// Create default columns if none exist
		`INSERT INTO columns (board_id, name, position, color)
		 SELECT 1, 'To Do', 0, 'info'
		 WHERE NOT EXISTS (SELECT 1 FROM columns WHERE board_id = 1)`,

		`INSERT INTO columns (board_id, name, position, color)
		 SELECT 1, 'In Progress', 1, 'warning'
		 WHERE NOT EXISTS (SELECT 1 FROM columns WHERE board_id = 1 AND name = 'In Progress')`,

		`INSERT INTO columns (board_id, name, position, color)
		 SELECT 1, 'Done', 2, 'success'
		 WHERE NOT EXISTS (SELECT 1 FROM columns WHERE board_id = 1 AND name = 'Done')`,

		// Add done_at column to tasks table (for auto-clean feature)
		// SQLite doesn't support IF NOT EXISTS for ALTER TABLE, so we use a different approach
		// The column may already exist from previous runs

		// Settings table for app configuration
		`CREATE TABLE IF NOT EXISTS settings (
			key TEXT PRIMARY KEY,
			value TEXT NOT NULL
		)`,

		// Default auto-clean setting (0 = disabled)
		`INSERT OR IGNORE INTO settings (key, value) VALUES ('auto_clean_hours', '0')`,
	}

	for _, m := range migrations {
		if _, err := db.Exec(m); err != nil {
			return fmt.Errorf("migration failed: %w", err)
		}
	}

	// Add done_at column if it doesn't exist (SQLite doesn't support IF NOT EXISTS for ALTER TABLE)
	// Check if column exists first
	var count int
	err := db.QueryRow("SELECT COUNT(*) FROM pragma_table_info('tasks') WHERE name='done_at'").Scan(&count)
	if err != nil {
		return fmt.Errorf("failed to check for done_at column: %w", err)
	}
	if count == 0 {
		if _, err := db.Exec("ALTER TABLE tasks ADD COLUMN done_at DATETIME"); err != nil {
			return fmt.Errorf("failed to add done_at column: %w", err)
		}
	}

	return nil
}

// GetBoard retrieves a board with all its columns and tasks
func (db *DB) GetBoard(boardID int64) (*models.Board, error) {
	board := &models.Board{}
	err := db.QueryRow(`
		SELECT id, name, description, created_at, updated_at
		FROM boards WHERE id = ?
	`, boardID).Scan(&board.ID, &board.Name, &board.Description, &board.CreatedAt, &board.UpdatedAt)
	if err != nil {
		return nil, err
	}

	// Get columns
	columns, err := db.GetColumns(boardID)
	if err != nil {
		return nil, err
	}
	board.Columns = columns

	return board, nil
}

// UpdateBoard updates a board's name and/or description
func (db *DB) UpdateBoard(boardID int64, name, description string) error {
	_, err := db.Exec(`
		UPDATE boards SET name = ?, description = ?, updated_at = CURRENT_TIMESTAMP
		WHERE id = ?
	`, name, description, boardID)
	return err
}

// GetColumns retrieves all columns for a board with their tasks
func (db *DB) GetColumns(boardID int64) ([]models.Column, error) {
	rows, err := db.Query(`
		SELECT id, board_id, name, position, color, wip_limit
		FROM columns WHERE board_id = ?
		ORDER BY position
	`, boardID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var columns []models.Column
	for rows.Next() {
		var col models.Column
		if err := rows.Scan(&col.ID, &col.BoardID, &col.Name, &col.Position, &col.Color, &col.WipLimit); err != nil {
			return nil, err
		}

		// Get tasks for this column
		tasks, err := db.GetTasksByColumn(col.ID)
		if err != nil {
			return nil, err
		}
		col.Tasks = tasks

		columns = append(columns, col)
	}

	return columns, rows.Err()
}

// GetTasksByColumn retrieves all tasks for a column
func (db *DB) GetTasksByColumn(columnID int64) ([]models.Task, error) {
	rows, err := db.Query(`
		SELECT id, title, description, column_id, position, priority,
			   due_date, time_spent, time_estimate, labels, created_at, updated_at
		FROM tasks WHERE column_id = ?
		ORDER BY position
	`, columnID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tasks []models.Task
	for rows.Next() {
		var task models.Task
		if err := rows.Scan(
			&task.ID, &task.Title, &task.Description, &task.ColumnID,
			&task.Position, &task.Priority, &task.DueDate, &task.TimeSpent,
			&task.TimeEstimate, &task.Labels, &task.CreatedAt, &task.UpdatedAt,
		); err != nil {
			return nil, err
		}
		// Resolve label colors
		task.ResolvedLabels = db.ResolveLabelColors(1, task.GetLabels())
		tasks = append(tasks, task)
	}

	return tasks, rows.Err()
}

// GetTask retrieves a single task by ID
func (db *DB) GetTask(taskID int64) (*models.Task, error) {
	task := &models.Task{}
	err := db.QueryRow(`
		SELECT id, title, description, column_id, position, priority,
			   due_date, time_spent, time_estimate, labels, created_at, updated_at, done_at
		FROM tasks WHERE id = ?
	`, taskID).Scan(
		&task.ID, &task.Title, &task.Description, &task.ColumnID,
		&task.Position, &task.Priority, &task.DueDate, &task.TimeSpent,
		&task.TimeEstimate, &task.Labels, &task.CreatedAt, &task.UpdatedAt, &task.DoneAt,
	)
	if err != nil {
		return nil, err
	}
	// Resolve label colors
	task.ResolvedLabels = db.ResolveLabelColors(1, task.GetLabels())
	return task, nil
}

// CreateTask creates a new task
func (db *DB) CreateTask(task *models.TaskCreate) (*models.Task, error) {
	// Get the max position for this column
	var maxPos int
	if err := db.QueryRow(`SELECT COALESCE(MAX(position), -1) FROM tasks WHERE column_id = ?`, task.ColumnID).Scan(&maxPos); err != nil {
		maxPos = -1
	}

	// Serialize labels to JSON
	labelsJSON := "[]"
	if len(task.Labels) > 0 {
		if data, err := json.Marshal(task.Labels); err == nil {
			labelsJSON = string(data)
		}
	}

	result, err := db.Exec(`
		INSERT INTO tasks (title, description, column_id, position, priority, due_date, time_estimate, labels)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)
	`, task.Title, task.Description, task.ColumnID, maxPos+1, task.Priority,
		sql.NullString{String: task.DueDate, Valid: task.DueDate != ""},
		task.TimeEstimate, labelsJSON)
	if err != nil {
		return nil, err
	}

	id, err := result.LastInsertId()
	if err != nil {
		return nil, err
	}

	return db.GetTask(id)
}

// UpdateTask updates a task
func (db *DB) UpdateTask(taskID int64, update *models.TaskUpdate) (*models.Task, error) {
	// Build update query dynamically
	query := "UPDATE tasks SET updated_at = CURRENT_TIMESTAMP"
	var args []interface{}

	if update.Title != nil {
		query += ", title = ?"
		args = append(args, *update.Title)
	}
	if update.Description != nil {
		query += ", description = ?"
		args = append(args, *update.Description)
	}
	if update.Priority != nil {
		query += ", priority = ?"
		args = append(args, *update.Priority)
	}
	if update.DueDate != nil {
		query += ", due_date = ?"
		if *update.DueDate == "" {
			args = append(args, nil)
		} else {
			args = append(args, *update.DueDate)
		}
	}
	if update.TimeEstimate != nil {
		query += ", time_estimate = ?"
		args = append(args, *update.TimeEstimate)
	}
	if len(update.Labels) > 0 || update.Labels != nil {
		query += ", labels = ?"
		labelsJSON, err := json.Marshal(update.Labels)
		if err != nil {
			labelsJSON = []byte("[]")
		}
		args = append(args, string(labelsJSON))
	}

	query += " WHERE id = ?"
	args = append(args, taskID)

	_, err := db.Exec(query, args...)
	if err != nil {
		return nil, err
	}

	return db.GetTask(taskID)
}

// DeleteTask deletes a task
func (db *DB) DeleteTask(taskID int64) error {
	_, err := db.Exec("DELETE FROM tasks WHERE id = ?", taskID)
	return err
}

// MoveTask moves a task to a different column and/or position
func (db *DB) MoveTask(move *models.TaskMove) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer func() {
		// Ignore rollback error - commit will have succeeded or the tx is already closed
		_ = tx.Rollback() //nolint:errcheck
	}()

	// Get current task position
	var oldColumnID int64
	var oldPosition int
	err = tx.QueryRow("SELECT column_id, position FROM tasks WHERE id = ?", move.TaskID).
		Scan(&oldColumnID, &oldPosition)
	if err != nil {
		return err
	}

	// Update positions in old column (shift down tasks above old position)
	if oldColumnID != move.ColumnID || oldPosition != move.Position {
		_, err = tx.Exec(`
			UPDATE tasks SET position = position - 1
			WHERE column_id = ? AND position > ?
		`, oldColumnID, oldPosition)
		if err != nil {
			return err
		}
	}

	// Update positions in new column (shift up tasks at and above new position)
	_, err = tx.Exec(`
		UPDATE tasks SET position = position + 1
		WHERE column_id = ? AND position >= ?
	`, move.ColumnID, move.Position)
	if err != nil {
		return err
	}

	// Check if the target column is "Done" to set done_at timestamp
	var targetColumnName string
	err = tx.QueryRow("SELECT name FROM columns WHERE id = ?", move.ColumnID).Scan(&targetColumnName)
	if err != nil {
		return err
	}

	// Move the task and set done_at if moving to Done column
	if targetColumnName == "Done" {
		_, err = tx.Exec(`
			UPDATE tasks SET column_id = ?, position = ?, updated_at = CURRENT_TIMESTAMP, done_at = CURRENT_TIMESTAMP
			WHERE id = ?
		`, move.ColumnID, move.Position, move.TaskID)
	} else {
		// Clear done_at if moving out of Done column
		_, err = tx.Exec(`
			UPDATE tasks SET column_id = ?, position = ?, updated_at = CURRENT_TIMESTAMP, done_at = NULL
			WHERE id = ?
		`, move.ColumnID, move.Position, move.TaskID)
	}
	if err != nil {
		return err
	}

	return tx.Commit()
}

// GetColumn retrieves a single column by ID
func (db *DB) GetColumn(columnID int64) (*models.Column, error) {
	col := &models.Column{}
	err := db.QueryRow(`
		SELECT id, board_id, name, position, color, wip_limit
		FROM columns WHERE id = ?
	`, columnID).Scan(&col.ID, &col.BoardID, &col.Name, &col.Position, &col.Color, &col.WipLimit)
	if err != nil {
		return nil, err
	}

	tasks, err := db.GetTasksByColumn(col.ID)
	if err != nil {
		return nil, err
	}
	col.Tasks = tasks

	return col, nil
}

// StartTimer starts a new time entry for a task
func (db *DB) StartTimer(taskID int64) (*models.TimeEntry, error) {
	// Check if there's already a running timer
	var count int
	err := db.QueryRow("SELECT COUNT(*) FROM time_entries WHERE task_id = ? AND end_time IS NULL", taskID).Scan(&count)
	if err != nil {
		return nil, err
	}
	if count > 0 {
		return nil, fmt.Errorf("timer already running for this task")
	}

	result, err := db.Exec(`
		INSERT INTO time_entries (task_id, start_time)
		VALUES (?, CURRENT_TIMESTAMP)
	`, taskID)
	if err != nil {
		return nil, err
	}

	id, err := result.LastInsertId()
	if err != nil {
		return nil, err
	}

	entry := &models.TimeEntry{}
	err = db.QueryRow(`
		SELECT id, task_id, start_time, end_time, duration, note
		FROM time_entries WHERE id = ?
	`, id).Scan(&entry.ID, &entry.TaskID, &entry.StartTime, &entry.EndTime, &entry.Duration, &entry.Note)

	return entry, err
}

// StopTimer stops a running timer for a task
func (db *DB) StopTimer(taskID int64) (*models.TimeEntry, error) {
	// Find running timer
	var entryID int64
	var startTime time.Time
	err := db.QueryRow(`
		SELECT id, start_time FROM time_entries
		WHERE task_id = ? AND end_time IS NULL
	`, taskID).Scan(&entryID, &startTime)
	if err != nil {
		return nil, err
	}

	// Calculate duration
	duration := int64(time.Since(startTime).Seconds())

	// Update entry
	_, err = db.Exec(`
		UPDATE time_entries
		SET end_time = CURRENT_TIMESTAMP, duration = ?
		WHERE id = ?
	`, duration, entryID)
	if err != nil {
		return nil, err
	}

	// Update task total time
	_, err = db.Exec(`
		UPDATE tasks
		SET time_spent = time_spent + ?, updated_at = CURRENT_TIMESTAMP
		WHERE id = ?
	`, duration, taskID)
	if err != nil {
		return nil, err
	}

	entry := &models.TimeEntry{}
	err = db.QueryRow(`
		SELECT id, task_id, start_time, end_time, duration, note
		FROM time_entries WHERE id = ?
	`, entryID).Scan(&entry.ID, &entry.TaskID, &entry.StartTime, &entry.EndTime, &entry.Duration, &entry.Note)

	return entry, err
}

// GetRunningTimer returns the running timer for a task, if any
func (db *DB) GetRunningTimer(taskID int64) (*models.TimeEntry, error) {
	entry := &models.TimeEntry{}
	err := db.QueryRow(`
		SELECT id, task_id, start_time, end_time, duration, note
		FROM time_entries
		WHERE task_id = ? AND end_time IS NULL
	`, taskID).Scan(&entry.ID, &entry.TaskID, &entry.StartTime, &entry.EndTime, &entry.Duration, &entry.Note)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return entry, nil
}

// ============ Label Operations ============

// GetLabels returns all labels for a board
func (db *DB) GetLabels(boardID int64) ([]models.Label, error) {
	rows, err := db.Query(`
		SELECT id, board_id, name, color
		FROM labels
		WHERE board_id = ?
		ORDER BY name
	`, boardID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var labels []models.Label
	for rows.Next() {
		var label models.Label
		if err := rows.Scan(&label.ID, &label.BoardID, &label.Name, &label.Color); err != nil {
			return nil, err
		}
		labels = append(labels, label)
	}
	return labels, rows.Err()
}

// GetLabel returns a single label by ID
func (db *DB) GetLabel(labelID int64) (*models.Label, error) {
	label := &models.Label{}
	err := db.QueryRow(`
		SELECT id, board_id, name, color
		FROM labels
		WHERE id = ?
	`, labelID).Scan(&label.ID, &label.BoardID, &label.Name, &label.Color)
	if err != nil {
		return nil, err
	}
	return label, nil
}

// GetLabelByName returns a label by name for a board
func (db *DB) GetLabelByName(boardID int64, name string) (*models.Label, error) {
	label := &models.Label{}
	err := db.QueryRow(`
		SELECT id, board_id, name, color
		FROM labels
		WHERE board_id = ? AND name = ?
	`, boardID, name).Scan(&label.ID, &label.BoardID, &label.Name, &label.Color)
	if err != nil {
		return nil, err
	}
	return label, nil
}

// CreateLabel creates a new label
func (db *DB) CreateLabel(boardID int64, name, color string) (*models.Label, error) {
	result, err := db.Exec(`
		INSERT INTO labels (board_id, name, color)
		VALUES (?, ?, ?)
	`, boardID, name, color)
	if err != nil {
		return nil, err
	}

	id, err := result.LastInsertId()
	if err != nil {
		return nil, err
	}

	return &models.Label{
		ID:      id,
		BoardID: boardID,
		Name:    name,
		Color:   color,
	}, nil
}

// UpdateLabel updates a label's name and/or color
func (db *DB) UpdateLabel(labelID int64, name, color string) (*models.Label, error) {
	_, err := db.Exec(`
		UPDATE labels
		SET name = ?, color = ?
		WHERE id = ?
	`, name, color, labelID)
	if err != nil {
		return nil, err
	}

	return db.GetLabel(labelID)
}

// DeleteLabel deletes a label
func (db *DB) DeleteLabel(labelID int64) error {
	_, err := db.Exec(`DELETE FROM labels WHERE id = ?`, labelID)
	return err
}

// GetOrCreateLabel gets an existing label or creates a new one with default color
func (db *DB) GetOrCreateLabel(boardID int64, name string) (*models.Label, error) {
	label, err := db.GetLabelByName(boardID, name)
	if err == nil {
		return label, nil
	}
	if err != sql.ErrNoRows {
		return nil, err
	}
	// Create with default color
	return db.CreateLabel(boardID, name, "primary")
}

// GetLabelsByIDs returns labels by their IDs
func (db *DB) GetLabelsByIDs(ids []int64) ([]models.Label, error) {
	if len(ids) == 0 {
		return []models.Label{}, nil
	}

	// Build placeholder string
	placeholders := make([]string, len(ids))
	args := make([]interface{}, len(ids))
	for i, id := range ids {
		placeholders[i] = "?"
		args[i] = id
	}

	query := fmt.Sprintf(`
		SELECT id, board_id, name, color
		FROM labels
		WHERE id IN (%s)
		ORDER BY name
	`, strings.Join(placeholders, ","))

	rows, err := db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var labels []models.Label
	for rows.Next() {
		var label models.Label
		if err := rows.Scan(&label.ID, &label.BoardID, &label.Name, &label.Color); err != nil {
			return nil, err
		}
		labels = append(labels, label)
	}
	return labels, rows.Err()
}

// ResolveLabelColors takes a list of label names and returns Label objects with colors
// If a label doesn't exist in the database, it creates one with default color
func (db *DB) ResolveLabelColors(boardID int64, labelNames []string) []models.Label {
	if len(labelNames) == 0 {
		return []models.Label{}
	}

	result := make([]models.Label, 0, len(labelNames))
	for _, name := range labelNames {
		if name == "" {
			continue
		}
		label, err := db.GetLabelByName(boardID, name)
		if err != nil {
			// Label doesn't exist, create with default color
			label, err = db.CreateLabel(boardID, name, "primary")
			if err != nil {
				// If creation fails (e.g., race condition), try to get again
				label, _ = db.GetLabelByName(boardID, name) //nolint:errcheck // intentionally ignore error on retry
			}
		}
		if label != nil {
			result = append(result, *label)
		}
	}
	return result
}

// GetTaskSummary returns tasks grouped by due date category (overdue, today, tomorrow, no date)
// Only returns tasks that are not in the "Done" column
func (db *DB) GetTaskSummary(boardID int64) (*models.TaskSummary, error) {
	// Get the "Done" column ID to exclude completed tasks
	var doneColumnID int64
	err := db.QueryRow(`
		SELECT id FROM columns 
		WHERE board_id = ? AND LOWER(name) = 'done'
		LIMIT 1
	`, boardID).Scan(&doneColumnID)
	if err != nil {
		// If no "Done" column exists, use -1 to exclude nothing
		doneColumnID = -1
	}

	// Query all tasks with due dates or no due dates, excluding done tasks
	rows, err := db.Query(`
		SELECT t.id, t.title, t.description, t.column_id, t.position, t.priority,
			   t.due_date, t.time_spent, t.time_estimate, t.labels, t.created_at, t.updated_at,
			   c.name as column_name
		FROM tasks t
		JOIN columns c ON t.column_id = c.id
		WHERE c.board_id = ? AND t.column_id != ?
		ORDER BY t.due_date ASC, t.priority DESC, t.position ASC
	`, boardID, doneColumnID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	summary := &models.TaskSummary{
		Overdue:  []models.Task{},
		Today:    []models.Task{},
		Tomorrow: []models.Task{},
		NoDate:   []models.Task{},
	}

	for rows.Next() {
		var task models.Task
		var columnName string
		if err := rows.Scan(
			&task.ID, &task.Title, &task.Description, &task.ColumnID,
			&task.Position, &task.Priority, &task.DueDate, &task.TimeSpent,
			&task.TimeEstimate, &task.Labels, &task.CreatedAt, &task.UpdatedAt,
			&columnName,
		); err != nil {
			return nil, err
		}

		// Resolve label colors
		task.ResolvedLabels = db.ResolveLabelColors(boardID, task.GetLabels())
		// Store column name in a way we can access it (we'll add this field)
		task.ColumnName = columnName

		// Categorize task
		if !task.DueDate.Valid {
			summary.NoDate = append(summary.NoDate, task)
		} else if task.IsOverdue() {
			summary.Overdue = append(summary.Overdue, task)
		} else if task.IsDueToday() {
			summary.Today = append(summary.Today, task)
		} else if task.IsDueTomorrow() {
			summary.Tomorrow = append(summary.Tomorrow, task)
		}
		// Tasks due later than tomorrow are not included in the summary
	}

	return summary, rows.Err()
}

// GetSetting retrieves a setting value by key
func (db *DB) GetSetting(key string) (string, error) {
	var value string
	err := db.QueryRow("SELECT value FROM settings WHERE key = ?", key).Scan(&value)
	if err != nil {
		return "", err
	}
	return value, nil
}

// SetSetting sets a setting value by key
func (db *DB) SetSetting(key, value string) error {
	_, err := db.Exec(`
		INSERT INTO settings (key, value) VALUES (?, ?)
		ON CONFLICT(key) DO UPDATE SET value = excluded.value
	`, key, value)
	return err
}

// GetAutoCleanHours returns the auto-clean hours setting (0 = disabled)
func (db *DB) GetAutoCleanHours() (int, error) {
	value, err := db.GetSetting("auto_clean_hours")
	if err != nil {
		return 0, nil // Default to disabled if setting not found
	}
	hours, err := strconv.Atoi(value)
	if err != nil {
		return 0, nil
	}
	return hours, nil
}

// SetAutoCleanHours sets the auto-clean hours setting
func (db *DB) SetAutoCleanHours(hours int) error {
	return db.SetSetting("auto_clean_hours", strconv.Itoa(hours))
}

// CleanupOldDoneTasks deletes tasks that have been in Done column for longer than the specified hours
// Returns the number of deleted tasks
func (db *DB) CleanupOldDoneTasks(hours int) (int64, error) {
	if hours <= 0 {
		return 0, nil // Cleanup disabled
	}

	// Calculate the cutoff time
	cutoff := time.Now().Add(-time.Duration(hours) * time.Hour)

	result, err := db.Exec(`
		DELETE FROM tasks
		WHERE done_at IS NOT NULL AND done_at < ?
	`, cutoff)
	if err != nil {
		return 0, err
	}

	return result.RowsAffected()
}
