package handlers

import (
	"fmt"
	"html/template"
	"net/http"

	"github.com/pozgo/tmanoz/internal/models"
)

// GetSummary returns the task summary sidebar content (HTMX partial)
func (h *Handler) GetSummary(w http.ResponseWriter, r *http.Request) {
	summary, err := h.db.GetTaskSummary(1) // Board ID 1 for now
	if err != nil {
		http.Error(w, "Failed to fetch summary", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	html := renderSummaryHTML(summary)
	//nolint:errcheck // best effort write
	w.Write([]byte(html))
}

// renderSummaryHTML renders the summary sidebar content
func renderSummaryHTML(summary *models.TaskSummary) string {
	var html string

	// Overdue section (if any)
	if len(summary.Overdue) > 0 {
		html += `<div class="mb-4">
			<h3 class="font-semibold text-error flex items-center gap-2 mb-2">
				<svg xmlns="http://www.w3.org/2000/svg" class="h-4 w-4" fill="none" viewBox="0 0 24 24" stroke="currentColor">
					<path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 8v4m0 4h.01M21 12a9 9 0 11-18 0 9 9 0 0118 0z" />
				</svg>
				Overdue
				<span class="badge badge-error badge-sm">` + fmt.Sprintf("%d", len(summary.Overdue)) + `</span>
			</h3>
			<div class="space-y-2">`
		for _, task := range summary.Overdue {
			html += renderSummaryTaskCard(task, "error")
		}
		html += `</div></div>`
	}

	// Today section
	html += `<div class="mb-4">
		<h3 class="font-semibold text-warning flex items-center gap-2 mb-2">
			<svg xmlns="http://www.w3.org/2000/svg" class="h-4 w-4" fill="none" viewBox="0 0 24 24" stroke="currentColor">
				<path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 8v4l3 3m6-3a9 9 0 11-18 0 9 9 0 0118 0z" />
			</svg>
			Today
			<span class="badge badge-warning badge-sm">` + fmt.Sprintf("%d", len(summary.Today)) + `</span>
		</h3>`
	if len(summary.Today) > 0 {
		html += `<div class="space-y-2">`
		for _, task := range summary.Today {
			html += renderSummaryTaskCard(task, "warning")
		}
		html += `</div>`
	} else {
		html += `<p class="text-base-content/50 text-sm italic">No tasks due today</p>`
	}
	html += `</div>`

	// Tomorrow section
	html += `<div class="mb-4">
		<h3 class="font-semibold text-info flex items-center gap-2 mb-2">
			<svg xmlns="http://www.w3.org/2000/svg" class="h-4 w-4" fill="none" viewBox="0 0 24 24" stroke="currentColor">
				<path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M8 7V3m8 4V3m-9 8h10M5 21h14a2 2 0 002-2V7a2 2 0 00-2-2H5a2 2 0 00-2 2v12a2 2 0 002 2z" />
			</svg>
			Tomorrow
			<span class="badge badge-info badge-sm">` + fmt.Sprintf("%d", len(summary.Tomorrow)) + `</span>
		</h3>`
	if len(summary.Tomorrow) > 0 {
		html += `<div class="space-y-2">`
		for _, task := range summary.Tomorrow {
			html += renderSummaryTaskCard(task, "info")
		}
		html += `</div>`
	} else {
		html += `<p class="text-base-content/50 text-sm italic">No tasks due tomorrow</p>`
	}
	html += `</div>`

	// No date section (collapsible)
	if len(summary.NoDate) > 0 {
		html += `<div class="collapse collapse-arrow bg-base-200 rounded-lg">
			<input type="checkbox" />
			<div class="collapse-title font-semibold text-base-content/70 flex items-center gap-2 py-2 min-h-0">
				<svg xmlns="http://www.w3.org/2000/svg" class="h-4 w-4" fill="none" viewBox="0 0 24 24" stroke="currentColor">
					<path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M8.228 9c.549-1.165 2.03-2 3.772-2 2.21 0 4 1.343 4 3 0 1.4-1.278 2.575-3.006 2.907-.542.104-.994.54-.994 1.093m0 3h.01M21 12a9 9 0 11-18 0 9 9 0 0118 0z" />
				</svg>
				No Due Date
				<span class="badge badge-ghost badge-sm">` + fmt.Sprintf("%d", len(summary.NoDate)) + `</span>
			</div>
			<div class="collapse-content">
				<div class="space-y-2 pt-2">`
		for _, task := range summary.NoDate {
			html += renderSummaryTaskCard(task, "ghost")
		}
		html += `</div></div></div>`
	}

	return html
}

// renderSummaryTaskCard renders a compact task card for the summary sidebar
func renderSummaryTaskCard(task models.Task, accentColor string) string {
	priorityIcon := ""
	switch task.Priority {
	case "high":
		priorityIcon = `<span class="text-error" title="High Priority">●</span>`
	case "medium":
		priorityIcon = `<span class="text-warning" title="Medium Priority">●</span>`
	case "low":
		priorityIcon = `<span class="text-success" title="Low Priority">●</span>`
	}

	// Running timer indicator
	timerIcon := ""
	if task.TimeSpent > 0 {
		timerIcon = `<svg xmlns="http://www.w3.org/2000/svg" class="h-3 w-3 text-accent" fill="none" viewBox="0 0 24 24" stroke="currentColor">
			<path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 8v4l3 3m6-3a9 9 0 11-18 0 9 9 0 0118 0z" />
		</svg>`
	}

	return fmt.Sprintf(`
		<div class="card card-compact bg-base-100 shadow-sm cursor-pointer hover:shadow-md transition-shadow border-l-4 border-%s"
			 onclick="openTaskModal(%d)">
			<div class="card-body p-2">
				<div class="flex items-start gap-2">
					%s
					<div class="flex-1 min-w-0">
						<p class="font-medium text-sm truncate" title="%s">%s</p>
						<p class="text-xs text-base-content/60">%s</p>
					</div>
					%s
				</div>
			</div>
		</div>`,
		accentColor,
		task.ID,
		priorityIcon,
		template.HTMLEscapeString(task.Title),
		template.HTMLEscapeString(truncateString(task.Title, 30)),
		template.HTMLEscapeString(task.ColumnName),
		timerIcon,
	)
}

// truncateString truncates a string to maxLen characters
func truncateString(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen-3] + "..."
}
