package config

import (
	"crypto/rand"
	"encoding/base64"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// Config holds the application configuration
type Config struct {
	Port           int    // Server port
	DataDir        string // Directory for data storage (SQLite DB)
	Theme          string // Default theme: light, dark, system
	CSRFKey        []byte // CSRF protection key (32 bytes)
	AuthUsername   string // Basic auth username (empty = disabled)
	AuthPassword   string // Basic auth password (empty = disabled)
	AutoCleanHours int    // Hours to keep tasks in Done column (0 = disabled)
}

// Default configuration values
const (
	DefaultPort           = 8080
	DefaultDataDir        = "./data"
	DefaultTheme          = "system"
	DefaultAutoCleanHours = 0 // Disabled by default
)

// Load reads configuration from environment variables and optional config file
func Load(configPath string) (*Config, error) {
	cfg := &Config{
		Port:    DefaultPort,
		DataDir: DefaultDataDir,
		Theme:   DefaultTheme,
	}

	// Load from environment variables
	if port := os.Getenv("TMANOZ_PORT"); port != "" {
		if p, err := strconv.Atoi(port); err == nil {
			cfg.Port = p
		}
	}

	if dataDir := os.Getenv("TMANOZ_DATA_DIR"); dataDir != "" {
		// Validate and clean the data directory path to prevent path traversal
		cleanPath := filepath.Clean(dataDir)
		// Reject absolute paths that try to traverse or paths containing ..
		if strings.Contains(cleanPath, "..") {
			return nil, os.ErrInvalid
		}
		cfg.DataDir = cleanPath
	}

	if theme := os.Getenv("TMANOZ_THEME"); theme != "" {
		cfg.Theme = theme
	}

	// Load authentication credentials (optional)
	cfg.AuthUsername = os.Getenv("TMANOZ_AUTH_USER")
	cfg.AuthPassword = os.Getenv("TMANOZ_AUTH_PASS")

	// Load auto-clean setting (optional, default 0 = disabled)
	if autoClean := os.Getenv("TMANOZ_AUTO_CLEAN_HOURS"); autoClean != "" {
		if h, err := strconv.Atoi(autoClean); err == nil && h >= 0 {
			cfg.AutoCleanHours = h
		}
	}

	// Generate or load CSRF key
	csrfKey, err := loadOrGenerateCSRFKey(cfg.DataDir)
	if err != nil {
		return nil, err
	}
	cfg.CSRFKey = csrfKey

	// Ensure data directory exists
	if err := os.MkdirAll(cfg.DataDir, 0755); err != nil {
		return nil, err
	}

	return cfg, nil
}

// loadOrGenerateCSRFKey loads CSRF key from file or generates a new one
func loadOrGenerateCSRFKey(dataDir string) ([]byte, error) {
	// Ensure data directory exists first
	if err := os.MkdirAll(dataDir, 0755); err != nil {
		return nil, err
	}

	keyFile := filepath.Join(dataDir, ".csrf_key")

	// Try to read existing key
	if data, err := os.ReadFile(keyFile); err == nil {
		key, err := base64.StdEncoding.DecodeString(string(data))
		if err == nil && len(key) == 32 {
			return key, nil
		}
	}

	// Generate new key
	key := make([]byte, 32)
	if _, err := rand.Read(key); err != nil {
		return nil, err
	}

	// Save the key
	encoded := base64.StdEncoding.EncodeToString(key)
	if err := os.WriteFile(keyFile, []byte(encoded), 0600); err != nil {
		return nil, err
	}

	return key, nil
}

// DBPath returns the full path to the SQLite database file
func (c *Config) DBPath() string {
	return filepath.Join(c.DataDir, "tmanoz.db")
}
