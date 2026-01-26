package models

import (
	"database/sql"
	"testing"
	"time"
)

func TestTask_GetLabels(t *testing.T) {
	tests := []struct {
		name     string
		labels   string
		expected []string
	}{
		{
			name:     "empty labels",
			labels:   "",
			expected: []string{},
		},
		{
			name:     "single label",
			labels:   `["urgent"]`,
			expected: []string{"urgent"},
		},
		{
			name:     "multiple labels",
			labels:   `["urgent","bug","frontend"]`,
			expected: []string{"urgent", "bug", "frontend"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			task := &Task{Labels: tt.labels}
			got := task.GetLabels()

			if len(got) != len(tt.expected) {
				t.Errorf("GetLabels() returned %d items, expected %d", len(got), len(tt.expected))
				return
			}

			for i, v := range got {
				if v != tt.expected[i] {
					t.Errorf("GetLabels()[%d] = %s, expected %s", i, v, tt.expected[i])
				}
			}
		})
	}
}

func TestTask_SetLabels(t *testing.T) {
	task := &Task{}

	// Test empty labels
	task.SetLabels([]string{})
	if task.Labels != "[]" {
		t.Errorf("SetLabels([]) = %s, expected []", task.Labels)
	}

	// Test with labels
	task.SetLabels([]string{"urgent", "bug"})
	if task.Labels != `["urgent","bug"]` {
		t.Errorf("SetLabels() = %s, expected [\"urgent\",\"bug\"]", task.Labels)
	}
}

func TestTask_IsOverdue(t *testing.T) {
	tests := []struct {
		name     string
		dueDate  sql.NullTime
		expected bool
	}{
		{
			name:     "no due date",
			dueDate:  sql.NullTime{Valid: false},
			expected: false,
		},
		{
			name: "future due date",
			dueDate: sql.NullTime{
				Time:  time.Now().Add(24 * time.Hour),
				Valid: true,
			},
			expected: false,
		},
		{
			name: "past due date",
			dueDate: sql.NullTime{
				Time:  time.Now().Add(-24 * time.Hour),
				Valid: true,
			},
			expected: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			task := &Task{DueDate: tt.dueDate}
			if got := task.IsOverdue(); got != tt.expected {
				t.Errorf("IsOverdue() = %v, expected %v", got, tt.expected)
			}
		})
	}
}

func TestTask_IsDueSoon(t *testing.T) {
	tests := []struct {
		name     string
		dueDate  sql.NullTime
		expected bool
	}{
		{
			name:     "no due date",
			dueDate:  sql.NullTime{Valid: false},
			expected: false,
		},
		{
			name: "due in 12 hours",
			dueDate: sql.NullTime{
				Time:  time.Now().Add(12 * time.Hour),
				Valid: true,
			},
			expected: true,
		},
		{
			name: "due in 48 hours",
			dueDate: sql.NullTime{
				Time:  time.Now().Add(48 * time.Hour),
				Valid: true,
			},
			expected: false,
		},
		{
			name: "overdue",
			dueDate: sql.NullTime{
				Time:  time.Now().Add(-24 * time.Hour),
				Valid: true,
			},
			expected: false, // Overdue tasks are not "due soon"
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			task := &Task{DueDate: tt.dueDate}
			if got := task.IsDueSoon(); got != tt.expected {
				t.Errorf("IsDueSoon() = %v, expected %v", got, tt.expected)
			}
		})
	}
}

func TestTask_FormattedTimeSpent(t *testing.T) {
	tests := []struct {
		name      string
		timeSpent int64
	}{
		{name: "zero", timeSpent: 0},
		{name: "seconds", timeSpent: 45},
		{name: "minutes", timeSpent: 300},
		{name: "hours", timeSpent: 7200},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			task := &Task{TimeSpent: tt.timeSpent}
			got := task.FormattedTimeSpent()

			// Just verify it returns something (not empty except for zero)
			if tt.timeSpent == 0 && got != "-" {
				t.Errorf("FormattedTimeSpent() = %s, expected '-' for zero", got)
			}
			if tt.timeSpent > 0 && got == "" {
				t.Errorf("FormattedTimeSpent() returned empty string for non-zero value")
			}
		})
	}
}

func TestColumn_IsOverWipLimit(t *testing.T) {
	tests := []struct {
		name      string
		wipLimit  int
		taskCount int
		expected  bool
	}{
		{
			name:      "no limit",
			wipLimit:  0,
			taskCount: 10,
			expected:  false,
		},
		{
			name:      "under limit",
			wipLimit:  5,
			taskCount: 3,
			expected:  false,
		},
		{
			name:      "at limit",
			wipLimit:  5,
			taskCount: 5,
			expected:  false,
		},
		{
			name:      "over limit",
			wipLimit:  5,
			taskCount: 6,
			expected:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			col := &Column{
				WipLimit: tt.wipLimit,
				Tasks:    make([]Task, tt.taskCount),
			}
			if got := col.IsOverWipLimit(); got != tt.expected {
				t.Errorf("IsOverWipLimit() = %v, expected %v", got, tt.expected)
			}
		})
	}
}

func TestTimeEntry_IsRunning(t *testing.T) {
	tests := []struct {
		name     string
		endTime  sql.NullTime
		expected bool
	}{
		{
			name:     "running",
			endTime:  sql.NullTime{Valid: false},
			expected: true,
		},
		{
			name: "stopped",
			endTime: sql.NullTime{
				Time:  time.Now(),
				Valid: true,
			},
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			entry := &TimeEntry{EndTime: tt.endTime}
			if got := entry.IsRunning(); got != tt.expected {
				t.Errorf("IsRunning() = %v, expected %v", got, tt.expected)
			}
		})
	}
}

func TestTask_IsDueToday(t *testing.T) {
	// Create dates in UTC (simulating how SQLite stores date-only values)
	now := time.Now()
	todayUTC := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
	tomorrowUTC := todayUTC.AddDate(0, 0, 1)
	yesterdayUTC := todayUTC.AddDate(0, 0, -1)

	tests := []struct {
		name     string
		dueDate  sql.NullTime
		expected bool
	}{
		{
			name:     "no due date",
			dueDate:  sql.NullTime{Valid: false},
			expected: false,
		},
		{
			name:     "due today (midnight UTC)",
			dueDate:  sql.NullTime{Time: todayUTC, Valid: true},
			expected: true,
		},
		{
			name:     "due tomorrow",
			dueDate:  sql.NullTime{Time: tomorrowUTC, Valid: true},
			expected: false,
		},
		{
			name:     "due yesterday",
			dueDate:  sql.NullTime{Time: yesterdayUTC, Valid: true},
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			task := &Task{DueDate: tt.dueDate}
			if got := task.IsDueToday(); got != tt.expected {
				t.Errorf("IsDueToday() = %v, expected %v", got, tt.expected)
			}
		})
	}
}

func TestTask_IsDueTomorrow(t *testing.T) {
	// Create dates in UTC (simulating how SQLite stores date-only values)
	now := time.Now()
	todayUTC := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
	tomorrowUTC := todayUTC.AddDate(0, 0, 1)
	dayAfterUTC := todayUTC.AddDate(0, 0, 2)
	yesterdayUTC := todayUTC.AddDate(0, 0, -1)

	tests := []struct {
		name     string
		dueDate  sql.NullTime
		expected bool
	}{
		{
			name:     "no due date",
			dueDate:  sql.NullTime{Valid: false},
			expected: false,
		},
		{
			name:     "due today",
			dueDate:  sql.NullTime{Time: todayUTC, Valid: true},
			expected: false,
		},
		{
			name:     "due tomorrow (midnight UTC)",
			dueDate:  sql.NullTime{Time: tomorrowUTC, Valid: true},
			expected: true,
		},
		{
			name:     "due day after tomorrow",
			dueDate:  sql.NullTime{Time: dayAfterUTC, Valid: true},
			expected: false,
		},
		{
			name:     "due yesterday",
			dueDate:  sql.NullTime{Time: yesterdayUTC, Valid: true},
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			task := &Task{DueDate: tt.dueDate}
			if got := task.IsDueTomorrow(); got != tt.expected {
				t.Errorf("IsDueTomorrow() = %v, expected %v", got, tt.expected)
			}
		})
	}
}

func TestTaskSummary(t *testing.T) {
	// Test that TaskSummary struct is properly initialized
	summary := &TaskSummary{
		Overdue:  []Task{},
		Today:    []Task{},
		Tomorrow: []Task{},
		NoDate:   []Task{},
	}

	if summary.Overdue == nil {
		t.Error("TaskSummary.Overdue should not be nil")
	}
	if summary.Today == nil {
		t.Error("TaskSummary.Today should not be nil")
	}
	if summary.Tomorrow == nil {
		t.Error("TaskSummary.Tomorrow should not be nil")
	}
	if summary.NoDate == nil {
		t.Error("TaskSummary.NoDate should not be nil")
	}
}
