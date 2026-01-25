package validation

import (
	"strings"
	"testing"
)

func TestValidateTitle(t *testing.T) {
	tests := []struct {
		name    string
		title   string
		wantErr error
	}{
		{
			name:    "valid title",
			title:   "My Task",
			wantErr: nil,
		},
		{
			name:    "empty title",
			title:   "",
			wantErr: ErrTitleEmpty,
		},
		{
			name:    "whitespace only title",
			title:   "   ",
			wantErr: ErrTitleEmpty,
		},
		{
			name:    "title at max length",
			title:   strings.Repeat("a", MaxTitleLength),
			wantErr: nil,
		},
		{
			name:    "title exceeds max length",
			title:   strings.Repeat("a", MaxTitleLength+1),
			wantErr: ErrTitleTooLong,
		},
		{
			name:    "unicode title at max length",
			title:   strings.Repeat("日", MaxTitleLength), // Multi-byte unicode
			wantErr: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateTitle(tt.title)
			if err != tt.wantErr {
				t.Errorf("ValidateTitle() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestValidateDescription(t *testing.T) {
	tests := []struct {
		name    string
		desc    string
		wantErr error
	}{
		{
			name:    "empty description",
			desc:    "",
			wantErr: nil,
		},
		{
			name:    "valid description",
			desc:    "This is a task description",
			wantErr: nil,
		},
		{
			name:    "description at max length",
			desc:    strings.Repeat("a", MaxDescriptionLength),
			wantErr: nil,
		},
		{
			name:    "description exceeds max length",
			desc:    strings.Repeat("a", MaxDescriptionLength+1),
			wantErr: ErrDescriptionTooLong,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateDescription(tt.desc)
			if err != tt.wantErr {
				t.Errorf("ValidateDescription() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestValidatePriority(t *testing.T) {
	tests := []struct {
		name     string
		priority string
		want     string
		wantErr  error
	}{
		{
			name:     "valid low",
			priority: "low",
			want:     "low",
			wantErr:  nil,
		},
		{
			name:     "valid medium",
			priority: "medium",
			want:     "medium",
			wantErr:  nil,
		},
		{
			name:     "valid high",
			priority: "high",
			want:     "high",
			wantErr:  nil,
		},
		{
			name:     "empty defaults to medium",
			priority: "",
			want:     "medium",
			wantErr:  nil,
		},
		{
			name:     "uppercase normalized",
			priority: "HIGH",
			want:     "high",
			wantErr:  nil,
		},
		{
			name:     "invalid priority",
			priority: "critical",
			want:     "",
			wantErr:  ErrInvalidPriority,
		},
		{
			name:     "whitespace trimmed",
			priority: "  low  ",
			want:     "low",
			wantErr:  nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ValidatePriority(tt.priority)
			if err != tt.wantErr {
				t.Errorf("ValidatePriority() error = %v, wantErr %v", err, tt.wantErr)
			}
			if got != tt.want {
				t.Errorf("ValidatePriority() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestValidateLabelColor(t *testing.T) {
	tests := []struct {
		name    string
		color   string
		want    string
		wantErr error
	}{
		{
			name:    "valid primary",
			color:   "primary",
			want:    "primary",
			wantErr: nil,
		},
		{
			name:    "valid secondary",
			color:   "secondary",
			want:    "secondary",
			wantErr: nil,
		},
		{
			name:    "valid success",
			color:   "success",
			want:    "success",
			wantErr: nil,
		},
		{
			name:    "valid warning",
			color:   "warning",
			want:    "warning",
			wantErr: nil,
		},
		{
			name:    "valid error",
			color:   "error",
			want:    "error",
			wantErr: nil,
		},
		{
			name:    "valid info",
			color:   "info",
			want:    "info",
			wantErr: nil,
		},
		{
			name:    "valid accent",
			color:   "accent",
			want:    "accent",
			wantErr: nil,
		},
		{
			name:    "empty defaults to primary",
			color:   "",
			want:    "primary",
			wantErr: nil,
		},
		{
			name:    "uppercase normalized",
			color:   "WARNING",
			want:    "warning",
			wantErr: nil,
		},
		{
			name:    "invalid color",
			color:   "red",
			want:    "",
			wantErr: ErrInvalidLabelColor,
		},
		{
			name:    "XSS attempt blocked",
			color:   "<script>alert(1)</script>",
			want:    "",
			wantErr: ErrInvalidLabelColor,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ValidateLabelColor(tt.color)
			if err != tt.wantErr {
				t.Errorf("ValidateLabelColor() error = %v, wantErr %v", err, tt.wantErr)
			}
			if got != tt.want {
				t.Errorf("ValidateLabelColor() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestValidateLabelName(t *testing.T) {
	tests := []struct {
		name      string
		labelName string
		wantErr   error
	}{
		{
			name:      "valid label name",
			labelName: "bug",
			wantErr:   nil,
		},
		{
			name:      "empty label name",
			labelName: "",
			wantErr:   ErrLabelNameEmpty,
		},
		{
			name:      "whitespace only",
			labelName: "   ",
			wantErr:   ErrLabelNameEmpty,
		},
		{
			name:      "label at max length",
			labelName: strings.Repeat("a", MaxLabelNameLength),
			wantErr:   nil,
		},
		{
			name:      "label exceeds max length",
			labelName: strings.Repeat("a", MaxLabelNameLength+1),
			wantErr:   ErrLabelNameTooLong,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateLabelName(tt.labelName)
			if err != tt.wantErr {
				t.Errorf("ValidateLabelName() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestValidateLabels(t *testing.T) {
	tests := []struct {
		name    string
		labels  []string
		wantErr error
	}{
		{
			name:    "empty labels",
			labels:  []string{},
			wantErr: nil,
		},
		{
			name:    "valid labels",
			labels:  []string{"bug", "frontend", "urgent"},
			wantErr: nil,
		},
		{
			name:    "too many labels",
			labels:  make([]string, MaxLabelsPerTask+1),
			wantErr: ErrTooManyLabels,
		},
		{
			name:    "contains empty label",
			labels:  []string{"bug", "", "urgent"},
			wantErr: ErrLabelNameEmpty,
		},
	}

	for _, tt := range tests {
		// Fill the "too many labels" test case with valid names
		if tt.name == "too many labels" {
			for i := range tt.labels {
				tt.labels[i] = "label"
			}
		}

		t.Run(tt.name, func(t *testing.T) {
			err := ValidateLabels(tt.labels)
			if err != tt.wantErr {
				t.Errorf("ValidateLabels() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestSanitizeLabelColor(t *testing.T) {
	tests := []struct {
		name  string
		color string
		want  string
	}{
		{"valid color", "success", "success"},
		{"invalid color returns default", "red", "primary"},
		{"empty returns default", "", "primary"},
		{"XSS returns default", "<script>", "primary"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := SanitizeLabelColor(tt.color); got != tt.want {
				t.Errorf("SanitizeLabelColor() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestSanitizePriority(t *testing.T) {
	tests := []struct {
		name     string
		priority string
		want     string
	}{
		{"valid priority", "high", "high"},
		{"invalid priority returns default", "critical", "medium"},
		{"empty returns default", "", "medium"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := SanitizePriority(tt.priority); got != tt.want {
				t.Errorf("SanitizePriority() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestIsValidColor(t *testing.T) {
	if !IsValidColor("primary") {
		t.Error("IsValidColor(primary) should be true")
	}
	if IsValidColor("red") {
		t.Error("IsValidColor(red) should be false")
	}
}

func TestIsValidPriority(t *testing.T) {
	if !IsValidPriority("high") {
		t.Error("IsValidPriority(high) should be true")
	}
	if IsValidPriority("critical") {
		t.Error("IsValidPriority(critical) should be false")
	}
}
