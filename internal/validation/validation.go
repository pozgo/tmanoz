package validation

import (
	"errors"
	"strings"
	"unicode/utf8"
)

// Input length limits
const (
	MaxTitleLength       = 200
	MaxDescriptionLength = 10000
	MaxLabelNameLength   = 50
	MaxLabelsPerTask     = 20
)

// Valid values
var (
	ValidPriorities = map[string]bool{
		"low":    true,
		"medium": true,
		"high":   true,
	}

	ValidLabelColors = map[string]bool{
		"primary":   true,
		"secondary": true,
		"accent":    true,
		"info":      true,
		"success":   true,
		"warning":   true,
		"error":     true,
	}
)

// Validation errors
var (
	ErrTitleTooLong       = errors.New("title exceeds maximum length")
	ErrTitleEmpty         = errors.New("title is required")
	ErrDescriptionTooLong = errors.New("description exceeds maximum length")
	ErrInvalidPriority    = errors.New("invalid priority value")
	ErrInvalidLabelColor  = errors.New("invalid label color")
	ErrLabelNameTooLong   = errors.New("label name exceeds maximum length")
	ErrLabelNameEmpty     = errors.New("label name is required")
	ErrTooManyLabels      = errors.New("too many labels")
)

// ValidateTitle validates a task title
func ValidateTitle(title string) error {
	title = strings.TrimSpace(title)
	if title == "" {
		return ErrTitleEmpty
	}
	if utf8.RuneCountInString(title) > MaxTitleLength {
		return ErrTitleTooLong
	}
	return nil
}

// ValidateDescription validates a task description
func ValidateDescription(desc string) error {
	if utf8.RuneCountInString(desc) > MaxDescriptionLength {
		return ErrDescriptionTooLong
	}
	return nil
}

// ValidatePriority validates and normalizes priority
// Returns the validated priority or "medium" as default
func ValidatePriority(priority string) (string, error) {
	priority = strings.ToLower(strings.TrimSpace(priority))
	if priority == "" {
		return "medium", nil
	}
	if !ValidPriorities[priority] {
		return "", ErrInvalidPriority
	}
	return priority, nil
}

// ValidateLabelColor validates and normalizes label color
// Returns the validated color or "primary" as default
func ValidateLabelColor(color string) (string, error) {
	color = strings.ToLower(strings.TrimSpace(color))
	if color == "" {
		return "primary", nil
	}
	if !ValidLabelColors[color] {
		return "", ErrInvalidLabelColor
	}
	return color, nil
}

// ValidateLabelName validates a label name
func ValidateLabelName(name string) error {
	name = strings.TrimSpace(name)
	if name == "" {
		return ErrLabelNameEmpty
	}
	if utf8.RuneCountInString(name) > MaxLabelNameLength {
		return ErrLabelNameTooLong
	}
	return nil
}

// ValidateLabels validates a list of label names
func ValidateLabels(labels []string) error {
	if len(labels) > MaxLabelsPerTask {
		return ErrTooManyLabels
	}
	for _, label := range labels {
		if err := ValidateLabelName(label); err != nil {
			return err
		}
	}
	return nil
}

// SanitizeLabelColor returns a valid color or the default
func SanitizeLabelColor(color string) string {
	validated, err := ValidateLabelColor(color)
	if err != nil {
		return "primary"
	}
	return validated
}

// SanitizePriority returns a valid priority or the default
func SanitizePriority(priority string) string {
	validated, err := ValidatePriority(priority)
	if err != nil {
		return "medium"
	}
	return validated
}

// IsValidColor checks if a color is in the allowed list
func IsValidColor(color string) bool {
	return ValidLabelColors[strings.ToLower(strings.TrimSpace(color))]
}

// IsValidPriority checks if a priority is in the allowed list
func IsValidPriority(priority string) bool {
	return ValidPriorities[strings.ToLower(strings.TrimSpace(priority))]
}
