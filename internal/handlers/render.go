package handlers

import (
	"bytes"
	"fmt"
	"html/template"
	"net/http"
	"strings"

	"github.com/justinas/nosurf"
	"github.com/microcosm-cc/bluemonday"
	"github.com/pozgo/tmanoz/internal/models"
	"github.com/yuin/goldmark"
)

// getCSRFToken extracts the CSRF token from request context
func getCSRFToken(r *http.Request) string {
	return nosurf.Token(r)
}

// Markdown processor
var md = goldmark.New()

// HTML sanitizer - allows safe subset of HTML tags for user-generated content
var htmlSanitizer = bluemonday.UGCPolicy()

// renderMarkdown converts markdown to HTML and sanitizes it to prevent XSS
func renderMarkdown(content string) template.HTML {
	var buf bytes.Buffer
	if err := md.Convert([]byte(content), &buf); err != nil {
		return template.HTML(template.HTMLEscapeString(content)) //nolint:gosec // escaped content is safe
	}
	// Sanitize HTML to prevent XSS attacks
	sanitized := htmlSanitizer.SanitizeBytes(buf.Bytes())
	return template.HTML(sanitized) //nolint:gosec // sanitized by bluemonday
}

// formatPriority returns CSS classes for priority badge
func formatPriority(priority string) string {
	switch priority {
	case "high":
		return "badge badge-error"
	case "medium":
		return "badge badge-warning"
	case "low":
		return "badge badge-success"
	default:
		return "badge badge-ghost"
	}
}

// renderDashboard renders the main dashboard page
func renderDashboard(w http.ResponseWriter, r *http.Request, board *models.Board, theme string) {
	csrfToken := getCSRFToken(r)
	w.Header().Set("Content-Type", "text/html; charset=utf-8")

	html := fmt.Sprintf(`<!DOCTYPE html>
<html lang="en" data-theme="%s">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>TManOZ - Task Manager</title>
    <link href="https://cdn.jsdelivr.net/npm/daisyui@4.12.14/dist/full.min.css" rel="stylesheet" type="text/css" />
    <script src="https://cdn.tailwindcss.com"></script>
    <script src="https://unpkg.com/htmx.org@1.9.12"></script>
    <script src="https://cdn.jsdelivr.net/npm/sortablejs@1.15.2/Sortable.min.js"></script>
    <meta name="csrf-token" content="%s">
    <script>
        // Configure HTMX to send CSRF token with every request
        document.addEventListener('DOMContentLoaded', function() {
            document.body.addEventListener('htmx:configRequest', function(event) {
                event.detail.headers['X-CSRF-Token'] = document.querySelector('meta[name="csrf-token"]').getAttribute('content');
            });
        });
        // Helper function for fetch with CSRF
        function fetchWithCSRF(url, options = {}) {
            const token = document.querySelector('meta[name="csrf-token"]').getAttribute('content');
            options.headers = options.headers || {};
            options.headers['X-CSRF-Token'] = token;
            return fetch(url, options);
        }
    </script>
    <style>
        .sortable-ghost { opacity: 0.4; }
        .sortable-chosen { box-shadow: 0 0 0 2px hsl(var(--p)); }
        .task-card { transition: all 0.2s ease; }
        .task-card:hover { transform: translateY(-2px); }
        .column-container { min-height: calc(100vh - 200px); }
        .prose { max-width: none; }
    </style>
</head>
<body class="min-h-screen bg-base-200">
    <!-- Navbar -->
    <div class="navbar bg-base-100 shadow-lg">
        <div class="flex-1">
            <a class="btn btn-ghost text-xl font-bold">
                <svg xmlns="http://www.w3.org/2000/svg" class="h-6 w-6" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                    <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9 5H7a2 2 0 00-2 2v12a2 2 0 002 2h10a2 2 0 002-2V7a2 2 0 00-2-2h-2M9 5a2 2 0 002 2h2a2 2 0 002-2M9 5a2 2 0 012-2h2a2 2 0 012 2m-6 9l2 2 4-4" />
                </svg>
                TManOZ
            </a>
        </div>
        <div class="flex-none gap-2">
            <button class="btn btn-ghost btn-circle" onclick="addTaskModal.showModal()" title="Add Task">
                <svg xmlns="http://www.w3.org/2000/svg" class="h-6 w-6" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                    <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 4v16m8-8H4" />
                </svg>
            </button>
            <button class="btn btn-ghost btn-circle" onclick="openLabelsModal()" title="Manage Labels">
                <svg xmlns="http://www.w3.org/2000/svg" class="h-6 w-6" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                    <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M7 7h.01M7 3h5c.512 0 1.024.195 1.414.586l7 7a2 2 0 010 2.828l-7 7a2 2 0 01-2.828 0l-7-7A1.994 1.994 0 013 12V7a4 4 0 014-4z" />
                </svg>
            </button>
            <div id="theme-toggle" hx-swap-oob="true">
                %s
            </div>
        </div>
    </div>

    <!-- Main Content Area -->
    <div class="flex h-[calc(100vh-64px)]">
        <!-- Board Section -->
        <div class="flex-1 overflow-hidden">
            <div class="h-full px-4 py-6 overflow-y-auto">
                <div class="mb-6">
                    <h1 class="text-3xl font-bold">%s</h1>
                    <p class="text-base-content/60">%s</p>
                </div>

                <div id="board" class="flex gap-4 overflow-x-auto pb-4">
                    %s
                </div>
            </div>
        </div>

        <!-- Summary Sidebar (hidden on mobile) -->
        <div class="hidden lg:block w-80 bg-base-100 border-l border-base-300 overflow-y-auto">
            <div class="p-4">
                <h2 class="text-lg font-bold mb-4 flex items-center gap-2">
                    <svg xmlns="http://www.w3.org/2000/svg" class="h-5 w-5" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                        <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9 5H7a2 2 0 00-2 2v12a2 2 0 002 2h10a2 2 0 002-2V7a2 2 0 00-2-2h-2M9 5a2 2 0 002 2h2a2 2 0 002-2M9 5a2 2 0 012-2h2a2 2 0 012 2" />
                    </svg>
                    Upcoming Tasks
                </h2>
                <div id="summary-panel" hx-get="/api/summary" hx-trigger="load, taskChanged from:body" hx-swap="innerHTML">
                    <!-- Summary content loaded via HTMX -->
                    <div class="flex justify-center py-4">
                        <span class="loading loading-spinner loading-md"></span>
                    </div>
                </div>
            </div>
        </div>
    </div>

    <!-- Add Task Modal -->
    <dialog id="addTaskModal" class="modal">
        <div class="modal-box">
            <h3 class="font-bold text-lg mb-4">Add New Task</h3>
            <form hx-post="/api/tasks" hx-target="#board" hx-swap="innerHTML" class="space-y-4">
                <div class="form-control">
                    <label class="label"><span class="label-text">Title</span></label>
                    <input type="text" name="title" placeholder="Task title" class="input input-bordered" required />
                </div>
                <div class="form-control">
                    <label class="label"><span class="label-text">Description</span></label>
                    <textarea name="description" placeholder="Task description (supports Markdown)" class="textarea textarea-bordered h-24"></textarea>
                </div>
                <div class="grid grid-cols-2 gap-4">
                    <div class="form-control">
                        <label class="label"><span class="label-text">Column</span></label>
                        <select name="column_id" class="select select-bordered">
                            %s
                        </select>
                    </div>
                    <div class="form-control">
                        <label class="label"><span class="label-text">Priority</span></label>
                        <select name="priority" class="select select-bordered">
                            <option value="low">Low</option>
                            <option value="medium" selected>Medium</option>
                            <option value="high">High</option>
                        </select>
                    </div>
                </div>
                <div class="form-control">
                    <label class="label"><span class="label-text">Due Date</span></label>
                    <input type="date" name="due_date" class="input input-bordered" />
                </div>
                <div class="form-control">
                    <label class="label"><span class="label-text">Labels</span></label>
                    <input type="text" name="labels" placeholder="bug, frontend, urgent (comma-separated)" class="input input-bordered" />
                </div>
                <div class="modal-action">
                    <button type="button" class="btn" onclick="addTaskModal.close()">Cancel</button>
                    <button type="submit" class="btn btn-primary">Create Task</button>
                </div>
            </form>
        </div>
        <form method="dialog" class="modal-backdrop">
            <button>close</button>
        </form>
    </dialog>
    
    <script>
        // Close modal after successful task creation
        document.body.addEventListener('htmx:afterRequest', function(evt) {
            if (evt.detail.pathInfo.requestPath === '/api/tasks' && evt.detail.successful) {
                addTaskModal.close();
                // Reset the form
                evt.detail.elt.reset();
            }
        });
    </script>

    <!-- Task Detail Modal -->
    <dialog id="taskModal" class="modal">
        <div class="modal-box max-w-2xl" id="taskModalContent">
            <!-- Content loaded via HTMX -->
        </div>
        <form method="dialog" class="modal-backdrop">
            <button>close</button>
        </form>
    </dialog>

    <!-- Labels Management Modal -->
    <dialog id="labelsModal" class="modal">
        <div class="modal-box" id="labelsModalContent">
            <!-- Content loaded via HTMX -->
        </div>
        <form method="dialog" class="modal-backdrop">
            <button>close</button>
        </form>
    </dialog>

    <script>
        // Initialize Sortable for each column
        document.querySelectorAll('.task-list').forEach(el => {
            new Sortable(el, {
                group: 'tasks',
                animation: 150,
                ghostClass: 'sortable-ghost',
                chosenClass: 'sortable-chosen',
                onEnd: function(evt) {
                    const taskId = evt.item.dataset.taskId;
                    const newColumnId = evt.to.dataset.columnId;
                    const newPosition = evt.newIndex;
                    
                    fetchWithCSRF('/api/tasks/move', {
                        method: 'POST',
                        headers: { 'Content-Type': 'application/json' },
                        body: JSON.stringify({
                            task_id: parseInt(taskId),
                            column_id: parseInt(newColumnId),
                            position: newPosition
                        })
                    });
                }
            });
        });

        // Open task detail modal
        function openTaskModal(taskId) {
            htmx.ajax('GET', '/api/tasks/' + taskId, {
                target: '#taskModalContent',
                swap: 'innerHTML'
            }).then(() => {
                document.getElementById('taskModal').showModal();
            });
        }

        // Open labels management modal
        function openLabelsModal() {
            htmx.ajax('GET', '/api/labels/modal', {
                target: '#labelsModalContent',
                swap: 'innerHTML'
            }).then(() => {
                document.getElementById('labelsModal').showModal();
            });
        }

        // Open add task modal with column pre-selected
        function openAddTaskModal(columnId) {
            // Reset the form first
            document.querySelector('#addTaskModal form').reset();
            // Pre-select the column
            if (columnId) {
                document.querySelector('#addTaskModal select[name="column_id"]').value = columnId;
            }
            addTaskModal.showModal();
        }

        // Re-initialize sortable after HTMX swap
        document.body.addEventListener('htmx:afterSwap', function(evt) {
            if (evt.detail.target.id === 'board') {
                document.querySelectorAll('.task-list').forEach(el => {
                    new Sortable(el, {
                        group: 'tasks',
                        animation: 150,
                        ghostClass: 'sortable-ghost',
                        chosenClass: 'sortable-chosen',
                        onEnd: function(evt) {
                            const taskId = evt.item.dataset.taskId;
                            const newColumnId = evt.to.dataset.columnId;
                            const newPosition = evt.newIndex;
                            
                            fetch('/api/tasks/move', {
                                method: 'POST',
                                headers: { 'Content-Type': 'application/json' },
                                body: JSON.stringify({
                                    task_id: parseInt(taskId),
                                    column_id: parseInt(newColumnId),
                                    position: newPosition
                                })
                            });
                        }
                    });
                });
            }
        });
    </script>
</body>
</html>`,
		theme,
		csrfToken,
		renderThemeToggleHTML(theme),
		template.HTMLEscapeString(board.Name),
		template.HTMLEscapeString(board.Description),
		renderColumnsHTML(board.Columns),
		renderColumnOptions(board.Columns),
	)

	//nolint:errcheck // best effort write
	w.Write([]byte(html))
}

// renderThemeToggleHTML returns the theme toggle button HTML
func renderThemeToggleHTML(theme string) string {
	icon := `<svg xmlns="http://www.w3.org/2000/svg" class="h-6 w-6" fill="none" viewBox="0 0 24 24" stroke="currentColor"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 3v1m0 16v1m9-9h-1M4 12H3m15.364 6.364l-.707-.707M6.343 6.343l-.707-.707m12.728 0l-.707.707M6.343 17.657l-.707.707M16 12a4 4 0 11-8 0 4 4 0 018 0z" /></svg>`
	if theme == "dark" {
		icon = `<svg xmlns="http://www.w3.org/2000/svg" class="h-6 w-6" fill="none" viewBox="0 0 24 24" stroke="currentColor"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M20.354 15.354A9 9 0 018.646 3.646 9.003 9.003 0 0012 21a9.003 9.003 0 008.354-5.646z" /></svg>`
	}

	return fmt.Sprintf(`<button class="btn btn-ghost btn-circle" hx-post="/api/theme" hx-target="#theme-toggle" hx-swap="outerHTML">%s</button>`, icon)
}

// renderColumnsHTML returns the HTML for all columns
func renderColumnsHTML(columns []models.Column) string {
	var sb strings.Builder

	for _, col := range columns {
		colorClass := "border-info"
		switch col.Color {
		case "warning":
			colorClass = "border-warning"
		case "success":
			colorClass = "border-success"
		case "error":
			colorClass = "border-error"
		}

		fmt.Fprintf(&sb, `
            <div class="bg-base-100 rounded-lg shadow-md min-w-80 max-w-80 flex flex-col">
                <div class="p-4 border-b-4 %s">
                    <div class="flex items-center justify-between">
                        <h2 class="text-lg font-semibold">%s</h2>
                        <div class="flex items-center gap-2">
                            <span class="badge badge-ghost">%d</span>
                            <button class="btn btn-ghost btn-xs btn-circle" onclick="openAddTaskModal(%d)">
                                <svg xmlns="http://www.w3.org/2000/svg" class="h-4 w-4" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                                    <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 4v16m8-8H4" />
                                </svg>
                            </button>
                        </div>
                    </div>
                </div>
                <div class="p-2 flex-1 column-container task-list" data-column-id="%d">
                    %s
                </div>
            </div>
        `, colorClass, template.HTMLEscapeString(col.Name), len(col.Tasks), col.ID, col.ID, renderTasksHTML(col.Tasks))
	}

	return sb.String()
}

// renderTasksHTML returns the HTML for tasks in a column
func renderTasksHTML(tasks []models.Task) string {
	var sb strings.Builder

	for _, task := range tasks {
		sb.WriteString(renderSingleTaskHTML(&task))
	}

	return sb.String()
}

// renderSingleTaskHTML returns HTML for a single task card
func renderSingleTaskHTML(task *models.Task) string {
	priorityClass := formatPriority(task.Priority)

	dueDateHTML := ""
	if task.DueDate.Valid {
		dateStr := task.DueDate.Time.Format("Jan 2")
		dueDateClass := "badge badge-outline badge-sm"
		if task.IsOverdue() {
			dueDateClass = "badge badge-error badge-sm"
		} else if task.IsDueSoon() {
			dueDateClass = "badge badge-warning badge-sm"
		}
		dueDateHTML = fmt.Sprintf(`<span class="%s">%s</span>`, dueDateClass, dateStr)
	}

	timeHTML := ""
	if task.TimeSpent > 0 {
		timeHTML = fmt.Sprintf(`<span class="badge badge-ghost badge-sm">%s</span>`, task.FormattedTimeSpent())
	}

	// Build labels HTML (limit to 3 labels on card for space)
	labelsHTML := ""
	// Use ResolvedLabels if available, otherwise fall back to string labels
	if len(task.ResolvedLabels) > 0 {
		maxLabels := min(3, len(task.ResolvedLabels))
		var labelParts []string
		for i := range maxLabels {
			label := task.ResolvedLabels[i]
			labelParts = append(labelParts, fmt.Sprintf(`<span class="badge badge-%s badge-sm">%s</span>`, label.Color, template.HTMLEscapeString(label.Name)))
		}
		if len(task.ResolvedLabels) > 3 {
			labelParts = append(labelParts, fmt.Sprintf(`<span class="badge badge-ghost badge-sm">+%d</span>`, len(task.ResolvedLabels)-3))
		}
		labelsHTML = strings.Join(labelParts, "")
	} else {
		labels := task.GetLabels()
		if len(labels) > 0 {
			maxLabels := min(3, len(labels))
			var labelParts []string
			for i := range maxLabels {
				labelParts = append(labelParts, fmt.Sprintf(`<span class="badge badge-primary badge-outline badge-sm">%s</span>`, template.HTMLEscapeString(labels[i])))
			}
			if len(labels) > 3 {
				labelParts = append(labelParts, fmt.Sprintf(`<span class="badge badge-ghost badge-sm">+%d</span>`, len(labels)-3))
			}
			labelsHTML = strings.Join(labelParts, "")
		}
	}

	return fmt.Sprintf(`
        <div class="task-card card bg-base-200 shadow-sm mb-2 cursor-pointer hover:shadow-md" 
             data-task-id="%d" 
             onclick="openTaskModal(%d)">
            <div class="card-body p-3">
                <h3 class="card-title text-sm">%s</h3>
                <div class="flex flex-wrap gap-1 mt-2">
                    <span class="%s">%s</span>
                    %s
                    %s
                    %s
                </div>
            </div>
        </div>
    `, task.ID, task.ID, template.HTMLEscapeString(task.Title), priorityClass, task.Priority, dueDateHTML, timeHTML, labelsHTML)
}

// renderColumnOptions returns option elements for column select
func renderColumnOptions(columns []models.Column) string {
	var sb strings.Builder
	for _, col := range columns {
		fmt.Fprintf(&sb, `<option value="%d">%s</option>`, col.ID, template.HTMLEscapeString(col.Name))
	}
	return sb.String()
}

// renderSettings renders the settings page
func renderSettings(w http.ResponseWriter, theme string) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")

	html := fmt.Sprintf(`<!DOCTYPE html>
<html lang="en" data-theme="%s">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Settings - TManOZ</title>
    <link href="https://cdn.jsdelivr.net/npm/daisyui@4.12.14/dist/full.min.css" rel="stylesheet" type="text/css" />
    <script src="https://cdn.tailwindcss.com"></script>
    <script src="https://unpkg.com/htmx.org@1.9.12"></script>
</head>
<body class="min-h-screen bg-base-200">
    <div class="navbar bg-base-100 shadow-lg">
        <div class="flex-1">
            <a href="/" class="btn btn-ghost text-xl font-bold">
                <svg xmlns="http://www.w3.org/2000/svg" class="h-6 w-6" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                    <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9 5H7a2 2 0 00-2 2v12a2 2 0 002 2h10a2 2 0 002-2V7a2 2 0 00-2-2h-2M9 5a2 2 0 002 2h2a2 2 0 002-2M9 5a2 2 0 012-2h2a2 2 0 012 2m-6 9l2 2 4-4" />
                </svg>
                TManOZ
            </a>
        </div>
    </div>
    
    <div class="container mx-auto px-4 py-6">
        <h1 class="text-3xl font-bold mb-6">Settings</h1>
        
        <div class="card bg-base-100 shadow-xl">
            <div class="card-body">
                <h2 class="card-title">Appearance</h2>
                <div class="form-control">
                    <label class="label cursor-pointer">
                        <span class="label-text">Dark Mode</span>
                        <input type="checkbox" class="toggle toggle-primary" %s 
                               hx-post="/api/theme" hx-swap="none" 
                               onchange="location.reload()" />
                    </label>
                </div>
            </div>
        </div>
    </div>
</body>
</html>`, theme, func() string {
		if theme == "dark" {
			return "checked"
		}
		return ""
	}())

	//nolint:errcheck // best effort write
	w.Write([]byte(html))
}

// renderBoardPartial renders just the board columns
func renderBoardPartial(w http.ResponseWriter, board *models.Board) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	// Trigger summary panel refresh
	w.Header().Set("HX-Trigger", "taskChanged")
	//nolint:errcheck // best effort write
	w.Write([]byte(renderColumnsHTML(board.Columns)))
}

// renderColumnsPartial renders just the columns
func renderColumnsPartial(w http.ResponseWriter, columns []models.Column) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	//nolint:errcheck // best effort write
	w.Write([]byte(renderColumnsHTML(columns)))
}

// renderThemeToggle renders the theme toggle button and triggers theme change
func renderThemeToggle(w http.ResponseWriter, theme string) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")

	// Return the button with a script that updates the theme
	html := fmt.Sprintf(`<div id="theme-toggle">%s</div>
<script>document.documentElement.setAttribute('data-theme', '%s');</script>`,
		renderThemeToggleHTML(theme), theme)
	//nolint:errcheck // best effort write
	w.Write([]byte(html))
}

// renderTaskModal renders the task detail modal content with inline editing
func renderTaskModal(w http.ResponseWriter, task *models.Task, timerRunning bool) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")

	descHTML := renderMarkdown(task.Description)
	descRaw := template.HTMLEscapeString(task.Description)
	priorityClass := formatPriority(task.Priority)

	dueDateValue := ""
	dueDateDisplay := "Click to set"
	if task.DueDate.Valid {
		dueDateValue = task.DueDate.Time.Format("2006-01-02")
		dueDateDisplay = task.DueDate.Time.Format("January 2, 2006")
	}

	// Build labels HTML
	labels := task.GetLabels()
	labelsDisplay := ""
	if len(task.ResolvedLabels) > 0 {
		for _, label := range task.ResolvedLabels {
			labelsDisplay += fmt.Sprintf(`<span class="badge badge-%s badge-sm">%s</span>`, label.Color, template.HTMLEscapeString(label.Name))
		}
	} else if len(labels) == 0 {
		labelsDisplay = `<span class="text-base-content/40 italic">Click to add labels...</span>`
	} else {
		for _, label := range labels {
			labelsDisplay += fmt.Sprintf(`<span class="badge badge-outline badge-sm">%s</span>`, template.HTMLEscapeString(label))
		}
	}
	labelsValue := strings.Join(labels, ", ")

	html := fmt.Sprintf(`
        <form method="dialog">
            <button class="btn btn-sm btn-circle btn-ghost absolute right-2 top-2">X</button>
        </form>
        
        <!-- Editable Title -->
        <div class="mb-4">
            <div id="title-display" class="font-bold text-xl cursor-pointer hover:bg-base-200 p-1 rounded" onclick="toggleEdit('title')">
                %s
            </div>
            <div id="title-edit" class="hidden">
                <input type="text" id="title-input" value="%s" class="input input-bordered w-full text-xl font-bold" 
                       onblur="saveField(%d, 'title')" onkeydown="if(event.key==='Enter'){saveField(%d, 'title'); event.preventDefault();}" />
            </div>
        </div>

        <!-- Priority -->
        <div class="flex flex-wrap gap-2 mb-4 items-center">
            <span id="priority-display" class="%s cursor-pointer" onclick="toggleEdit('priority')">%s priority</span>
            <select id="priority-edit" class="select select-bordered select-sm hidden" onchange="saveField(%d, 'priority')" onblur="saveField(%d, 'priority')">
                <option value="low" %s>Low</option>
                <option value="medium" %s>Medium</option>
                <option value="high" %s>High</option>
            </select>
        </div>

        <!-- Labels -->
        <div class="mb-4">
            <label class="text-sm font-semibold text-base-content/60">Labels (click to edit)</label>
            <div id="labels-display" class="flex flex-wrap gap-1 mt-2 cursor-pointer hover:bg-base-200 p-2 rounded min-h-8" onclick="toggleEdit('labels')">
                %s
            </div>
            <div id="labels-edit" class="hidden mt-2">
                <input type="text" id="labels-input" value="%s" class="input input-bordered w-full" 
                       placeholder="Enter labels separated by commas (e.g., bug, frontend, urgent)" />
                <div class="flex gap-2 mt-2">
                    <button type="button" class="btn btn-sm btn-primary" onclick="saveField(%d, 'labels')">Save</button>
                    <button type="button" class="btn btn-sm" onclick="cancelEdit('labels')">Cancel</button>
                </div>
            </div>
        </div>

        <div class="divider"></div>

        <!-- Editable Description -->
        <div class="mb-4">
            <label class="text-sm font-semibold text-base-content/60">Description (click to edit)</label>
            <div id="desc-display" class="prose mt-2 cursor-pointer hover:bg-base-200 p-2 rounded min-h-16" onclick="toggleEdit('desc')">
                %s
            </div>
            <div id="desc-edit" class="hidden mt-2">
                <textarea id="desc-input" class="textarea textarea-bordered w-full h-32" 
                          placeholder="Enter description (Markdown supported)">%s</textarea>
                <div class="flex gap-2 mt-2">
                    <button type="button" class="btn btn-sm btn-primary" onclick="saveField(%d, 'desc')">Save</button>
                    <button type="button" class="btn btn-sm" onclick="cancelEdit('desc')">Cancel</button>
                </div>
            </div>
        </div>

        <div class="divider"></div>

        <!-- Due Date and Time -->
        <div class="grid grid-cols-2 gap-4 text-sm mb-4">
            <div>
                <span class="font-semibold">Due Date:</span>
                <span id="date-display" class="cursor-pointer hover:bg-base-200 px-1 rounded" onclick="toggleEdit('date')">%s</span>
                <input type="date" id="date-edit" value="%s" class="input input-bordered input-sm hidden" 
                       onchange="saveField(%d, 'date')" onblur="hideEdit('date')" />
            </div>
            <div>
                <span class="font-semibold">Time Spent:</span>
                <span id="time-spent">%s</span>
            </div>
        </div>

        <!-- Timer Controls -->
        <div class="flex items-center gap-2 mb-4">
            <span class="font-semibold text-sm">Timer:</span>
            <div id="timer-controls">
                %s
            </div>
        </div>

        <div class="modal-action">
            <button class="btn btn-error btn-outline" 
                    hx-delete="/api/tasks/%d" 
                    hx-target="#board" 
                    hx-swap="innerHTML"
                    hx-confirm="Are you sure you want to delete this task?"
                    onclick="taskModal.close()">Delete</button>
            <button class="btn" onclick="taskModal.close()">Close</button>
        </div>

        <script>
            (function() {
                const taskId = %d;
                
                // Make functions globally accessible for onclick handlers
                window.toggleEdit = function(field) {
                    document.getElementById(field + '-display').classList.add('hidden');
                    const editEl = document.getElementById(field + '-edit');
                    editEl.classList.remove('hidden');
                    const input = document.getElementById(field + '-input') || editEl;
                    if (input.focus) input.focus();
                    if (input.select) input.select();
                };
                
                window.hideEdit = function(field) {
                    document.getElementById(field + '-display').classList.remove('hidden');
                    document.getElementById(field + '-edit').classList.add('hidden');
                };
                
                window.cancelEdit = function(field) {
                    window.hideEdit(field);
                };
                
                window.saveField = function(id, field) {
                    let value;
                    let formData = new FormData();
                    
                    if (field === 'title') {
                        value = document.getElementById('title-input').value;
                        formData.append('title', value);
                    } else if (field === 'desc') {
                        value = document.getElementById('desc-input').value;
                        formData.append('description', value);
                    } else if (field === 'priority') {
                        value = document.getElementById('priority-edit').value;
                        formData.append('priority', value);
                    } else if (field === 'date') {
                        value = document.getElementById('date-edit').value;
                        formData.append('due_date', value);
                    } else if (field === 'labels') {
                        value = document.getElementById('labels-input').value;
                        formData.append('labels', value);
                    }
                    
                    // Use fetchWithCSRF defined in main page
                    const csrfToken = document.querySelector('meta[name="csrf-token"]')?.getAttribute('content');
                    const headers = csrfToken ? { 'X-CSRF-Token': csrfToken } : {};
                    fetch('/api/tasks/' + id, {
                        method: 'PUT',
                        headers: headers,
                        body: formData
                    }).then(response => {
                        if (response.ok) {
                            // Refresh the modal content
                            htmx.ajax('GET', '/api/tasks/' + id, {
                                target: '#taskModalContent',
                                swap: 'innerHTML'
                            });
                            // Also refresh the board
                            htmx.ajax('GET', '/api/board', {
                                target: '#board',
                                swap: 'innerHTML'
                            });
                        }
                    });
                };
            })();
        </script>
    `,
		template.HTMLEscapeString(task.Title),
		template.HTMLEscapeString(task.Title),
		task.ID, task.ID,
		priorityClass, task.Priority,
		task.ID, task.ID,
		selected(task.Priority == "low"),
		selected(task.Priority == "medium"),
		selected(task.Priority == "high"),
		labelsDisplay,
		template.HTMLEscapeString(labelsValue),
		task.ID,
		func() string {
			if task.Description == "" {
				return "<p class='text-base-content/40 italic'>Click to add description...</p>"
			}
			return string(descHTML)
		}(),
		descRaw,
		task.ID,
		dueDateDisplay,
		dueDateValue,
		task.ID,
		task.FormattedTimeSpent(),
		func() string {
			if timerRunning {
				return fmt.Sprintf(`
					<span class="badge badge-error animate-pulse mr-2">Recording</span>
					<button class="btn btn-sm btn-error" 
							hx-post="/api/tasks/%d/timer/stop"
							hx-target="#taskModalContent"
							hx-swap="innerHTML">
						<svg xmlns="http://www.w3.org/2000/svg" class="h-4 w-4" fill="currentColor" viewBox="0 0 24 24">
							<rect x="6" y="6" width="12" height="12" />
						</svg>
						Stop
					</button>`, task.ID)
			}
			return fmt.Sprintf(`
				<button class="btn btn-sm btn-success" 
						hx-post="/api/tasks/%d/timer/start"
						hx-target="#taskModalContent"
						hx-swap="innerHTML">
					<svg xmlns="http://www.w3.org/2000/svg" class="h-4 w-4" fill="currentColor" viewBox="0 0 24 24">
						<polygon points="5,3 19,12 5,21" />
					</svg>
					Start Timer
				</button>`, task.ID)
		}(),
		task.ID,
		task.ID,
	)

	//nolint:errcheck // best effort write
	w.Write([]byte(html))
}

// renderTaskEditForm renders the task edit form
func renderTaskEditForm(w http.ResponseWriter, task *models.Task) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")

	dueDateValue := ""
	if task.DueDate.Valid {
		dueDateValue = task.DueDate.Time.Format("2006-01-02")
	}

	html := fmt.Sprintf(`
        <form method="dialog">
            <button class="btn btn-sm btn-circle btn-ghost absolute right-2 top-2">X</button>
        </form>
        <h3 class="font-bold text-lg mb-4">Edit Task</h3>
        <form hx-put="/api/tasks/%d" hx-target="#board" hx-swap="innerHTML" class="space-y-4">
            <div class="form-control">
                <label class="label"><span class="label-text">Title</span></label>
                <input type="text" name="title" value="%s" class="input input-bordered" required />
            </div>
            <div class="form-control">
                <label class="label"><span class="label-text">Description (Markdown)</span></label>
                <textarea name="description" class="textarea textarea-bordered h-32">%s</textarea>
            </div>
            <div class="grid grid-cols-2 gap-4">
                <div class="form-control">
                    <label class="label"><span class="label-text">Priority</span></label>
                    <select name="priority" class="select select-bordered">
                        <option value="low" %s>Low</option>
                        <option value="medium" %s>Medium</option>
                        <option value="high" %s>High</option>
                    </select>
                </div>
                <div class="form-control">
                    <label class="label"><span class="label-text">Due Date</span></label>
                    <input type="date" name="due_date" value="%s" class="input input-bordered" />
                </div>
            </div>
            <div class="modal-action">
                <button type="button" class="btn" onclick="taskModal.close()">Cancel</button>
                <button type="submit" class="btn btn-primary" onclick="taskModal.close()">Save Changes</button>
            </div>
        </form>
    `,
		task.ID,
		template.HTMLEscapeString(task.Title),
		template.HTMLEscapeString(task.Description),
		selected(task.Priority == "low"),
		selected(task.Priority == "medium"),
		selected(task.Priority == "high"),
		dueDateValue,
	)

	//nolint:errcheck // best effort write
	w.Write([]byte(html))
}

func selected(b bool) string {
	if b {
		return "selected"
	}
	return ""
}

// renderLabelsManager renders the label management modal content
func renderLabelsManager(w http.ResponseWriter, db labelGetter) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")

	labels, _ := db.GetLabels(1) //nolint:errcheck // best effort - show empty list on error

	var labelsHTML strings.Builder
	for _, label := range labels {
		fmt.Fprintf(&labelsHTML, `
			<div class="flex items-center gap-2 p-2 bg-base-200 rounded-lg" id="label-%d">
				<span class="badge badge-%s">%s</span>
				<span class="flex-1 font-medium">%s</span>
				<select class="select select-bordered select-xs" 
						onchange="updateLabelColor(%d, this.value)"
						hx-put="/api/labels/%d"
						hx-vals='js:{"name": "%s", "color": this.value}'
						hx-target="#labels-list"
						hx-swap="innerHTML">
					%s
				</select>
				<button class="btn btn-ghost btn-xs btn-circle text-error"
						hx-delete="/api/labels/%d"
						hx-target="#labels-list"
						hx-swap="innerHTML"
						hx-confirm="Delete label '%s'?">
					<svg xmlns="http://www.w3.org/2000/svg" class="h-4 w-4" fill="none" viewBox="0 0 24 24" stroke="currentColor">
						<path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M6 18L18 6M6 6l12 12" />
					</svg>
				</button>
			</div>
		`, label.ID, label.Color, template.HTMLEscapeString(label.Name), template.HTMLEscapeString(label.Name),
			label.ID, label.ID, template.HTMLEscapeString(label.Name),
			renderColorOptions(label.Color),
			label.ID, template.HTMLEscapeString(label.Name))
	}

	if len(labels) == 0 {
		labelsHTML.WriteString(`<p class="text-base-content/50 text-center py-4">No labels yet. Create one below!</p>`)
	}

	html := fmt.Sprintf(`
		<h3 class="font-bold text-lg mb-4">Manage Labels</h3>
		
		<div id="labels-list" class="space-y-2 max-h-64 overflow-y-auto mb-4">
			%s
		</div>

		<div class="divider">Add New Label</div>

		<form hx-post="/api/labels" hx-target="#labels-list" hx-swap="innerHTML" class="flex gap-2 items-end">
			<div class="form-control flex-1">
				<label class="label"><span class="label-text">Name</span></label>
				<input type="text" name="name" placeholder="e.g., bug, feature, urgent" class="input input-bordered input-sm" required />
			</div>
			<div class="form-control">
				<label class="label"><span class="label-text">Color</span></label>
				<select name="color" class="select select-bordered select-sm">
					%s
				</select>
			</div>
			<button type="submit" class="btn btn-primary btn-sm">Add</button>
		</form>

		<div class="modal-action">
			<button class="btn" onclick="labelsModal.close()">Done</button>
		</div>
	`, labelsHTML.String(), renderColorOptions("primary"))

	//nolint:errcheck // best effort write
	w.Write([]byte(html))
}

// renderColorOptions returns option elements for color select
func renderColorOptions(selectedColor string) string {
	colors := []struct {
		value string
		label string
	}{
		{"primary", "Blue"},
		{"secondary", "Purple"},
		{"accent", "Cyan"},
		{"info", "Light Blue"},
		{"success", "Green"},
		{"warning", "Yellow"},
		{"error", "Red"},
	}

	var sb strings.Builder
	for _, c := range colors {
		sel := ""
		if c.value == selectedColor {
			sel = "selected"
		}
		fmt.Fprintf(&sb, `<option value="%s" %s>%s</option>`, c.value, sel, c.label)
	}
	return sb.String()
}

// labelGetter interface for database operations needed by render
type labelGetter interface {
	GetLabels(boardID int64) ([]models.Label, error)
}
