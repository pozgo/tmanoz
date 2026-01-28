package database

import (
	"database/sql"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/pozgo/tmanoz/internal/models"
)

// setupTestDB creates a temporary database for testing
func setupTestDB(t *testing.T) *DB {
	t.Helper()

	// Create temp directory for test database
	dir, err := os.MkdirTemp("", "tmanoz-db-test-*")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	t.Cleanup(func() {
		os.RemoveAll(dir)
	})

	db, err := New(dir)
	if err != nil {
		t.Fatalf("Failed to create database: %v", err)
	}
	t.Cleanup(func() {
		db.Close()
	})

	if err := db.Migrate(); err != nil {
		t.Fatalf("Failed to migrate database: %v", err)
	}

	return db
}

func TestNew(t *testing.T) {
	dir, err := os.MkdirTemp("", "tmanoz-db-test-*")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(dir)

	db, err := New(dir)
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}
	defer db.Close()

	// Verify DB file was created
	dbPath := filepath.Join(dir, "tmanoz.db")
	if _, err := os.Stat(dbPath); os.IsNotExist(err) {
		t.Errorf("Database file was not created at %s", dbPath)
	}

	// Verify connection works
	if err := db.Ping(); err != nil {
		t.Errorf("Ping() error = %v", err)
	}
}

func TestMigrate(t *testing.T) {
	db := setupTestDB(t)

	// Verify tables exist by querying them
	tables := []string{"boards", "columns", "tasks", "time_entries", "labels"}
	for _, table := range tables {
		var count int
		err := db.QueryRow("SELECT COUNT(*) FROM " + table).Scan(&count)
		if err != nil {
			t.Errorf("Table %s does not exist: %v", table, err)
		}
	}

	// Verify default board was created
	var boardCount int
	err := db.QueryRow("SELECT COUNT(*) FROM boards").Scan(&boardCount)
	if err != nil {
		t.Fatalf("Failed to count boards: %v", err)
	}
	if boardCount != 1 {
		t.Errorf("Expected 1 default board, got %d", boardCount)
	}

	// Verify default columns were created
	var colCount int
	err = db.QueryRow("SELECT COUNT(*) FROM columns WHERE board_id = 1").Scan(&colCount)
	if err != nil {
		t.Fatalf("Failed to count columns: %v", err)
	}
	if colCount != 3 {
		t.Errorf("Expected 3 default columns, got %d", colCount)
	}
}

func TestGetBoard(t *testing.T) {
	db := setupTestDB(t)

	board, err := db.GetBoard(1)
	if err != nil {
		t.Fatalf("GetBoard() error = %v", err)
	}

	if board.ID != 1 {
		t.Errorf("Board ID = %d, want 1", board.ID)
	}
	if board.Name != "My Board" {
		t.Errorf("Board Name = %s, want 'My Board'", board.Name)
	}
	if len(board.Columns) != 3 {
		t.Errorf("Board Columns count = %d, want 3", len(board.Columns))
	}
}

func TestCreateTask(t *testing.T) {
	db := setupTestDB(t)

	tests := []struct {
		name    string
		input   *models.TaskCreate
		wantErr bool
	}{
		{
			name: "basic task",
			input: &models.TaskCreate{
				Title:       "Test Task",
				Description: "Test Description",
				ColumnID:    1,
				Priority:    "medium",
			},
			wantErr: false,
		},
		{
			name: "task with all fields",
			input: &models.TaskCreate{
				Title:        "Full Task",
				Description:  "Full Description",
				ColumnID:     1,
				Priority:     "high",
				DueDate:      "2025-12-31",
				TimeEstimate: 3600,
				Labels:       []string{"bug", "urgent"},
			},
			wantErr: false,
		},
		{
			name: "task with empty title",
			input: &models.TaskCreate{
				Title:    "",
				ColumnID: 1,
			},
			wantErr: false, // SQLite allows empty strings
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			task, err := db.CreateTask(tt.input)
			if (err != nil) != tt.wantErr {
				t.Errorf("CreateTask() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr {
				if task.ID == 0 {
					t.Error("CreateTask() returned task with ID 0")
				}
				if task.Title != tt.input.Title {
					t.Errorf("Task Title = %s, want %s", task.Title, tt.input.Title)
				}
				if task.ColumnID != tt.input.ColumnID {
					t.Errorf("Task ColumnID = %d, want %d", task.ColumnID, tt.input.ColumnID)
				}
			}
		})
	}
}

func TestGetTask(t *testing.T) {
	db := setupTestDB(t)

	// Create a task first
	created, err := db.CreateTask(&models.TaskCreate{
		Title:       "Get Test Task",
		Description: "Description",
		ColumnID:    1,
		Priority:    "low",
	})
	if err != nil {
		t.Fatalf("Failed to create task: %v", err)
	}

	// Get the task
	task, err := db.GetTask(created.ID)
	if err != nil {
		t.Fatalf("GetTask() error = %v", err)
	}

	if task.ID != created.ID {
		t.Errorf("Task ID = %d, want %d", task.ID, created.ID)
	}
	if task.Title != "Get Test Task" {
		t.Errorf("Task Title = %s, want 'Get Test Task'", task.Title)
	}

	// Test non-existent task
	_, err = db.GetTask(99999)
	if err != sql.ErrNoRows {
		t.Errorf("GetTask(99999) error = %v, want sql.ErrNoRows", err)
	}
}

func TestUpdateTask(t *testing.T) {
	db := setupTestDB(t)

	// Create a task first
	created, err := db.CreateTask(&models.TaskCreate{
		Title:       "Original Title",
		Description: "Original Description",
		ColumnID:    1,
		Priority:    "medium",
	})
	if err != nil {
		t.Fatalf("Failed to create task: %v", err)
	}

	// Helper to create string pointers
	strPtr := func(s string) *string { return &s }
	int64Ptr := func(i int64) *int64 { return &i }

	tests := []struct {
		name   string
		update *models.TaskUpdate
		check  func(*testing.T, *models.Task)
	}{
		{
			name:   "update title",
			update: &models.TaskUpdate{Title: strPtr("New Title")},
			check: func(t *testing.T, task *models.Task) {
				if task.Title != "New Title" {
					t.Errorf("Title = %s, want 'New Title'", task.Title)
				}
			},
		},
		{
			name:   "update priority",
			update: &models.TaskUpdate{Priority: strPtr("high")},
			check: func(t *testing.T, task *models.Task) {
				if task.Priority != "high" {
					t.Errorf("Priority = %s, want 'high'", task.Priority)
				}
			},
		},
		{
			name:   "update time estimate",
			update: &models.TaskUpdate{TimeEstimate: int64Ptr(7200)},
			check: func(t *testing.T, task *models.Task) {
				if task.TimeEstimate != 7200 {
					t.Errorf("TimeEstimate = %d, want 7200", task.TimeEstimate)
				}
			},
		},
		{
			name:   "update labels",
			update: &models.TaskUpdate{Labels: []string{"feature", "v2"}},
			check: func(t *testing.T, task *models.Task) {
				labels := task.GetLabels()
				if len(labels) != 2 {
					t.Errorf("Labels count = %d, want 2", len(labels))
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			task, err := db.UpdateTask(created.ID, tt.update)
			if err != nil {
				t.Fatalf("UpdateTask() error = %v", err)
			}
			tt.check(t, task)
		})
	}
}

func TestDeleteTask(t *testing.T) {
	db := setupTestDB(t)

	// Create a task
	created, err := db.CreateTask(&models.TaskCreate{
		Title:    "Delete Me",
		ColumnID: 1,
	})
	if err != nil {
		t.Fatalf("Failed to create task: %v", err)
	}

	// Delete the task
	err = db.DeleteTask(created.ID)
	if err != nil {
		t.Fatalf("DeleteTask() error = %v", err)
	}

	// Verify it's gone
	_, err = db.GetTask(created.ID)
	if err != sql.ErrNoRows {
		t.Errorf("Task should be deleted, got error = %v", err)
	}
}

func TestMoveTask(t *testing.T) {
	db := setupTestDB(t)

	// Create tasks in column 1
	task1, err := db.CreateTask(&models.TaskCreate{Title: "Task 1", ColumnID: 1})
	if err != nil {
		t.Fatalf("CreateTask(Task 1) error = %v", err)
	}
	task2, err := db.CreateTask(&models.TaskCreate{Title: "Task 2", ColumnID: 1})
	if err != nil {
		t.Fatalf("CreateTask(Task 2) error = %v", err)
	}
	_, err = db.CreateTask(&models.TaskCreate{Title: "Task 3", ColumnID: 1})
	if err != nil {
		t.Fatalf("CreateTask(Task 3) error = %v", err)
	}

	// Move task1 to column 2
	err = db.MoveTask(&models.TaskMove{
		TaskID:   task1.ID,
		ColumnID: 2,
		Position: 0,
	})
	if err != nil {
		t.Fatalf("MoveTask() error = %v", err)
	}

	// Verify task1 is now in column 2
	moved, err := db.GetTask(task1.ID)
	if err != nil {
		t.Fatalf("GetTask() error = %v", err)
	}
	if moved.ColumnID != 2 {
		t.Errorf("Task ColumnID = %d, want 2", moved.ColumnID)
	}
	if moved.Position != 0 {
		t.Errorf("Task Position = %d, want 0", moved.Position)
	}

	// Move task2 within same column to position 0
	err = db.MoveTask(&models.TaskMove{
		TaskID:   task2.ID,
		ColumnID: 1,
		Position: 0,
	})
	if err != nil {
		t.Fatalf("MoveTask() within column error = %v", err)
	}
}

func TestTimerOperations(t *testing.T) {
	db := setupTestDB(t)

	// Create a task
	task, err := db.CreateTask(&models.TaskCreate{
		Title:    "Timer Task",
		ColumnID: 1,
	})
	if err != nil {
		t.Fatalf("Failed to create task: %v", err)
	}

	// Start timer
	entry, err := db.StartTimer(task.ID)
	if err != nil {
		t.Fatalf("StartTimer() error = %v", err)
	}
	if entry.TaskID != task.ID {
		t.Errorf("TimeEntry TaskID = %d, want %d", entry.TaskID, task.ID)
	}
	if entry.IsRunning() != true {
		t.Error("Timer should be running")
	}

	// Try to start another timer - should fail
	_, err = db.StartTimer(task.ID)
	if err == nil {
		t.Error("StartTimer() should fail when timer already running")
	}

	// Get running timer
	running, err := db.GetRunningTimer(task.ID)
	if err != nil {
		t.Fatalf("GetRunningTimer() error = %v", err)
	}
	if running == nil {
		t.Error("GetRunningTimer() returned nil")
	}

	// Stop timer
	stopped, err := db.StopTimer(task.ID)
	if err != nil {
		t.Fatalf("StopTimer() error = %v", err)
	}
	if stopped.IsRunning() {
		t.Error("Timer should not be running after stop")
	}

	// Verify no running timer
	running, err = db.GetRunningTimer(task.ID)
	if err != nil {
		t.Fatalf("GetRunningTimer() error = %v", err)
	}
	if running != nil {
		t.Error("GetRunningTimer() should return nil after stop")
	}
}

func TestLabelCRUD(t *testing.T) {
	db := setupTestDB(t)

	// Create label
	label, err := db.CreateLabel(1, "bug", "error")
	if err != nil {
		t.Fatalf("CreateLabel() error = %v", err)
	}
	if label.Name != "bug" {
		t.Errorf("Label Name = %s, want 'bug'", label.Name)
	}
	if label.Color != "error" {
		t.Errorf("Label Color = %s, want 'error'", label.Color)
	}

	// Get label
	got, err := db.GetLabel(label.ID)
	if err != nil {
		t.Fatalf("GetLabel() error = %v", err)
	}
	if got.Name != "bug" {
		t.Errorf("GetLabel() Name = %s, want 'bug'", got.Name)
	}

	// Get label by name
	byName, err := db.GetLabelByName(1, "bug")
	if err != nil {
		t.Fatalf("GetLabelByName() error = %v", err)
	}
	if byName.ID != label.ID {
		t.Errorf("GetLabelByName() ID = %d, want %d", byName.ID, label.ID)
	}

	// Update label
	updated, err := db.UpdateLabel(label.ID, "bugfix", "success")
	if err != nil {
		t.Fatalf("UpdateLabel() error = %v", err)
	}
	if updated.Name != "bugfix" {
		t.Errorf("Updated Name = %s, want 'bugfix'", updated.Name)
	}
	if updated.Color != "success" {
		t.Errorf("Updated Color = %s, want 'success'", updated.Color)
	}

	// Get all labels
	labels, err := db.GetLabels(1)
	if err != nil {
		t.Fatalf("GetLabels() error = %v", err)
	}
	if len(labels) < 1 {
		t.Error("GetLabels() should return at least 1 label")
	}

	// Delete label
	err = db.DeleteLabel(label.ID)
	if err != nil {
		t.Fatalf("DeleteLabel() error = %v", err)
	}

	// Verify deleted
	_, err = db.GetLabel(label.ID)
	if err != sql.ErrNoRows {
		t.Errorf("Label should be deleted, got error = %v", err)
	}
}

func TestGetOrCreateLabel(t *testing.T) {
	db := setupTestDB(t)

	// First call should create
	label1, err := db.GetOrCreateLabel(1, "newlabel")
	if err != nil {
		t.Fatalf("GetOrCreateLabel() error = %v", err)
	}
	if label1.Name != "newlabel" {
		t.Errorf("Label Name = %s, want 'newlabel'", label1.Name)
	}
	if label1.Color != "primary" {
		t.Errorf("Label Color = %s, want 'primary'", label1.Color)
	}

	// Second call should get existing
	label2, err := db.GetOrCreateLabel(1, "newlabel")
	if err != nil {
		t.Fatalf("GetOrCreateLabel() second call error = %v", err)
	}
	if label1.ID != label2.ID {
		t.Errorf("GetOrCreateLabel() should return same label, got IDs %d and %d", label1.ID, label2.ID)
	}
}

func TestResolveLabelColors(t *testing.T) {
	db := setupTestDB(t)

	// Create some labels first
	_, err := db.CreateLabel(1, "bug", "error")
	if err != nil {
		t.Fatalf("CreateLabel(bug) error = %v", err)
	}
	_, err = db.CreateLabel(1, "feature", "info")
	if err != nil {
		t.Fatalf("CreateLabel(feature) error = %v", err)
	}

	tests := []struct {
		name       string
		labelNames []string
		wantCount  int
	}{
		{
			name:       "empty list",
			labelNames: []string{},
			wantCount:  0,
		},
		{
			name:       "existing labels",
			labelNames: []string{"bug", "feature"},
			wantCount:  2,
		},
		{
			name:       "mix of existing and new",
			labelNames: []string{"bug", "newone"},
			wantCount:  2,
		},
		{
			name:       "with empty string",
			labelNames: []string{"bug", "", "feature"},
			wantCount:  2,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			labels := db.ResolveLabelColors(1, tt.labelNames)
			if len(labels) != tt.wantCount {
				t.Errorf("ResolveLabelColors() count = %d, want %d", len(labels), tt.wantCount)
			}
		})
	}
}

func TestGetColumns(t *testing.T) {
	db := setupTestDB(t)

	columns, err := db.GetColumns(1)
	if err != nil {
		t.Fatalf("GetColumns() error = %v", err)
	}

	if len(columns) != 3 {
		t.Errorf("Columns count = %d, want 3", len(columns))
	}

	// Verify column names and order
	expectedNames := []string{"To Do", "In Progress", "Done"}
	for i, col := range columns {
		if col.Name != expectedNames[i] {
			t.Errorf("Column[%d].Name = %s, want %s", i, col.Name, expectedNames[i])
		}
		if col.Position != i {
			t.Errorf("Column[%d].Position = %d, want %d", i, col.Position, i)
		}
	}
}

func TestGetColumn(t *testing.T) {
	db := setupTestDB(t)

	// Get first column
	col, err := db.GetColumn(1)
	if err != nil {
		t.Fatalf("GetColumn() error = %v", err)
	}

	if col.Name != "To Do" {
		t.Errorf("Column Name = %s, want 'To Do'", col.Name)
	}

	// Test non-existent column
	_, err = db.GetColumn(99999)
	if err != sql.ErrNoRows {
		t.Errorf("GetColumn(99999) error = %v, want sql.ErrNoRows", err)
	}
}

func TestGetLabelsByIDs(t *testing.T) {
	db := setupTestDB(t)

	// Create some labels
	l1, err := db.CreateLabel(1, "label1", "primary")
	if err != nil {
		t.Fatalf("CreateLabel(label1) error = %v", err)
	}
	l2, err := db.CreateLabel(1, "label2", "secondary")
	if err != nil {
		t.Fatalf("CreateLabel(label2) error = %v", err)
	}
	_, err = db.CreateLabel(1, "label3", "accent")
	if err != nil {
		t.Fatalf("CreateLabel(label3) error = %v", err)
	}

	tests := []struct {
		name      string
		ids       []int64
		wantCount int
	}{
		{
			name:      "empty ids",
			ids:       []int64{},
			wantCount: 0,
		},
		{
			name:      "single id",
			ids:       []int64{l1.ID},
			wantCount: 1,
		},
		{
			name:      "multiple ids",
			ids:       []int64{l1.ID, l2.ID},
			wantCount: 2,
		},
		{
			name:      "with non-existent id",
			ids:       []int64{l1.ID, 99999},
			wantCount: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			labels, err := db.GetLabelsByIDs(tt.ids)
			if err != nil {
				t.Fatalf("GetLabelsByIDs() error = %v", err)
			}
			if len(labels) != tt.wantCount {
				t.Errorf("GetLabelsByIDs() count = %d, want %d", len(labels), tt.wantCount)
			}
		})
	}
}

func TestGetTaskSummary(t *testing.T) {
	db := setupTestDB(t)

	// Get today and tomorrow dates as strings for due_date (use local timezone)
	now := time.Now()
	today := now.Format("2006-01-02")
	tomorrow := now.Add(24 * time.Hour).Format("2006-01-02")
	yesterday := now.Add(-24 * time.Hour).Format("2006-01-02")

	// Create tasks with different due dates
	// Task due today
	taskToday, err := db.CreateTask(&models.TaskCreate{
		Title:    "Task Due Today",
		ColumnID: 1, // To Do
		Priority: "high",
		DueDate:  today,
	})
	if err != nil {
		t.Fatalf("Failed to create task due today: %v", err)
	}

	// Task due tomorrow
	taskTomorrow, err := db.CreateTask(&models.TaskCreate{
		Title:    "Task Due Tomorrow",
		ColumnID: 1, // To Do
		Priority: "medium",
		DueDate:  tomorrow,
	})
	if err != nil {
		t.Fatalf("Failed to create task due tomorrow: %v", err)
	}

	// Overdue task
	taskOverdue, err := db.CreateTask(&models.TaskCreate{
		Title:    "Overdue Task",
		ColumnID: 2, // In Progress
		Priority: "high",
		DueDate:  yesterday,
	})
	if err != nil {
		t.Fatalf("Failed to create overdue task: %v", err)
	}

	// Task without due date
	taskNoDate, err := db.CreateTask(&models.TaskCreate{
		Title:    "No Due Date Task",
		ColumnID: 1,
		Priority: "low",
	})
	if err != nil {
		t.Fatalf("Failed to create task without due date: %v", err)
	}

	// Task in Done column (should be excluded)
	_, err = db.CreateTask(&models.TaskCreate{
		Title:    "Done Task",
		ColumnID: 3, // Done
		Priority: "medium",
		DueDate:  today,
	})
	if err != nil {
		t.Fatalf("Failed to create done task: %v", err)
	}

	// Get summary
	summary, err := db.GetTaskSummary(1)
	if err != nil {
		t.Fatalf("GetTaskSummary() error = %v", err)
	}

	// Verify summary contents
	if len(summary.Overdue) != 1 {
		t.Errorf("Summary.Overdue count = %d, want 1", len(summary.Overdue))
	} else if summary.Overdue[0].ID != taskOverdue.ID {
		t.Errorf("Summary.Overdue[0].ID = %d, want %d", summary.Overdue[0].ID, taskOverdue.ID)
	}

	if len(summary.Today) != 1 {
		t.Errorf("Summary.Today count = %d, want 1", len(summary.Today))
	} else if summary.Today[0].ID != taskToday.ID {
		t.Errorf("Summary.Today[0].ID = %d, want %d", summary.Today[0].ID, taskToday.ID)
	}

	if len(summary.Tomorrow) != 1 {
		t.Errorf("Summary.Tomorrow count = %d, want 1", len(summary.Tomorrow))
	} else if summary.Tomorrow[0].ID != taskTomorrow.ID {
		t.Errorf("Summary.Tomorrow[0].ID = %d, want %d", summary.Tomorrow[0].ID, taskTomorrow.ID)
	}

	if len(summary.NoDate) != 1 {
		t.Errorf("Summary.NoDate count = %d, want 1", len(summary.NoDate))
	} else if summary.NoDate[0].ID != taskNoDate.ID {
		t.Errorf("Summary.NoDate[0].ID = %d, want %d", summary.NoDate[0].ID, taskNoDate.ID)
	}

	// Verify column names are populated
	if summary.Today[0].ColumnName == "" {
		t.Error("Summary.Today[0].ColumnName should not be empty")
	}
}

func TestSettingsOperations(t *testing.T) {
	db := setupTestDB(t)

	// Test GetSetting for non-existent key
	_, err := db.GetSetting("non_existent")
	if err == nil {
		t.Error("GetSetting() should return error for non-existent key")
	}

	// Test SetSetting
	err = db.SetSetting("test_key", "test_value")
	if err != nil {
		t.Fatalf("SetSetting() error = %v", err)
	}

	// Test GetSetting for existing key
	value, err := db.GetSetting("test_key")
	if err != nil {
		t.Fatalf("GetSetting() error = %v", err)
	}
	if value != "test_value" {
		t.Errorf("GetSetting() = %v, want %v", value, "test_value")
	}

	// Test SetSetting update (upsert)
	err = db.SetSetting("test_key", "updated_value")
	if err != nil {
		t.Fatalf("SetSetting() update error = %v", err)
	}

	value, err = db.GetSetting("test_key")
	if err != nil {
		t.Fatalf("GetSetting() after update error = %v", err)
	}
	if value != "updated_value" {
		t.Errorf("GetSetting() = %v, want %v", value, "updated_value")
	}
}

func TestAutoCleanHoursSettings(t *testing.T) {
	db := setupTestDB(t)

	// Test default value (should be 0 from migration)
	hours, err := db.GetAutoCleanHours()
	if err != nil {
		t.Fatalf("GetAutoCleanHours() error = %v", err)
	}
	if hours != 0 {
		t.Errorf("GetAutoCleanHours() = %v, want 0 (default)", hours)
	}

	// Test setting auto-clean hours
	err = db.SetAutoCleanHours(24)
	if err != nil {
		t.Fatalf("SetAutoCleanHours() error = %v", err)
	}

	hours, err = db.GetAutoCleanHours()
	if err != nil {
		t.Fatalf("GetAutoCleanHours() error = %v", err)
	}
	if hours != 24 {
		t.Errorf("GetAutoCleanHours() = %v, want 24", hours)
	}

	// Test disabling auto-clean
	err = db.SetAutoCleanHours(0)
	if err != nil {
		t.Fatalf("SetAutoCleanHours(0) error = %v", err)
	}

	hours, err = db.GetAutoCleanHours()
	if err != nil {
		t.Fatalf("GetAutoCleanHours() error = %v", err)
	}
	if hours != 0 {
		t.Errorf("GetAutoCleanHours() = %v, want 0", hours)
	}
}

func TestMoveTaskSetsDoneAt(t *testing.T) {
	db := setupTestDB(t)

	// Create a task in To Do column (column ID 1)
	task, err := db.CreateTask(&models.TaskCreate{
		Title:    "Test Task",
		ColumnID: 1, // To Do
	})
	if err != nil {
		t.Fatalf("CreateTask() error = %v", err)
	}

	// Verify done_at is NULL initially
	retrievedTask, err := db.GetTask(task.ID)
	if err != nil {
		t.Fatalf("GetTask() error = %v", err)
	}
	if retrievedTask.DoneAt.Valid {
		t.Error("DoneAt should be NULL for new task")
	}

	// Move task to Done column (column ID 3)
	err = db.MoveTask(&models.TaskMove{
		TaskID:   task.ID,
		ColumnID: 3, // Done
		Position: 0,
	})
	if err != nil {
		t.Fatalf("MoveTask() to Done error = %v", err)
	}

	// Verify done_at is set
	retrievedTask, err = db.GetTask(task.ID)
	if err != nil {
		t.Fatalf("GetTask() after move to Done error = %v", err)
	}
	if !retrievedTask.DoneAt.Valid {
		t.Error("DoneAt should be set after moving to Done column")
	}

	// Move task back to In Progress (column ID 2)
	err = db.MoveTask(&models.TaskMove{
		TaskID:   task.ID,
		ColumnID: 2, // In Progress
		Position: 0,
	})
	if err != nil {
		t.Fatalf("MoveTask() to In Progress error = %v", err)
	}

	// Verify done_at is cleared
	retrievedTask, err = db.GetTask(task.ID)
	if err != nil {
		t.Fatalf("GetTask() after move to In Progress error = %v", err)
	}
	if retrievedTask.DoneAt.Valid {
		t.Error("DoneAt should be cleared after moving out of Done column")
	}
}

func TestCleanupOldDoneTasks(t *testing.T) {
	db := setupTestDB(t)

	// Test cleanup with 0 hours (disabled)
	deleted, err := db.CleanupOldDoneTasks(0)
	if err != nil {
		t.Fatalf("CleanupOldDoneTasks(0) error = %v", err)
	}
	if deleted != 0 {
		t.Errorf("CleanupOldDoneTasks(0) deleted = %d, want 0", deleted)
	}

	// Create a task and move it to Done
	task, err := db.CreateTask(&models.TaskCreate{
		Title:    "Old Done Task",
		ColumnID: 1,
	})
	if err != nil {
		t.Fatalf("CreateTask() error = %v", err)
	}

	// Move to Done
	err = db.MoveTask(&models.TaskMove{
		TaskID:   task.ID,
		ColumnID: 3, // Done
		Position: 0,
	})
	if err != nil {
		t.Fatalf("MoveTask() error = %v", err)
	}

	// Manually set done_at to 2 hours ago for testing
	twoHoursAgo := time.Now().Add(-2 * time.Hour)
	_, err = db.Exec("UPDATE tasks SET done_at = ? WHERE id = ?", twoHoursAgo, task.ID)
	if err != nil {
		t.Fatalf("Failed to set done_at: %v", err)
	}

	// Cleanup with 1 hour threshold should delete the task
	deleted, err = db.CleanupOldDoneTasks(1)
	if err != nil {
		t.Fatalf("CleanupOldDoneTasks(1) error = %v", err)
	}
	if deleted != 1 {
		t.Errorf("CleanupOldDoneTasks(1) deleted = %d, want 1", deleted)
	}

	// Verify task is deleted
	_, err = db.GetTask(task.ID)
	if err == nil {
		t.Error("Task should be deleted after cleanup")
	}

	// Create another task and move to Done
	task2, err := db.CreateTask(&models.TaskCreate{
		Title:    "Recent Done Task",
		ColumnID: 1,
	})
	if err != nil {
		t.Fatalf("CreateTask() error = %v", err)
	}

	err = db.MoveTask(&models.TaskMove{
		TaskID:   task2.ID,
		ColumnID: 3,
		Position: 0,
	})
	if err != nil {
		t.Fatalf("MoveTask() error = %v", err)
	}

	// Cleanup with 24 hour threshold should NOT delete the task (just moved)
	deleted, err = db.CleanupOldDoneTasks(24)
	if err != nil {
		t.Fatalf("CleanupOldDoneTasks(24) error = %v", err)
	}
	if deleted != 0 {
		t.Errorf("CleanupOldDoneTasks(24) deleted = %d, want 0", deleted)
	}

	// Verify task still exists
	_, err = db.GetTask(task2.ID)
	if err != nil {
		t.Error("Task should NOT be deleted (still within threshold)")
	}
}
