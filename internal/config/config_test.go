package config

import (
	"encoding/base64"
	"os"
	"path/filepath"
	"testing"
)

// Helper to create a temp directory for tests
func setupTestDir(t *testing.T) string {
	t.Helper()
	dir, err := os.MkdirTemp("", "tmanoz-config-test-*")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	t.Cleanup(func() {
		os.RemoveAll(dir)
	})
	return dir
}

// Helper to clear all TMANOZ env vars
func clearEnvVars(t *testing.T) {
	t.Helper()
	os.Unsetenv("TMANOZ_PORT")
	os.Unsetenv("TMANOZ_DATA_DIR")
	os.Unsetenv("TMANOZ_THEME")
	os.Unsetenv("TMANOZ_AUTH_USER")
	os.Unsetenv("TMANOZ_AUTH_PASS")
}

func TestLoad_DefaultValues(t *testing.T) {
	clearEnvVars(t)
	testDir := setupTestDir(t)
	os.Setenv("TMANOZ_DATA_DIR", testDir)
	defer clearEnvVars(t)

	cfg, err := Load("")
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	if cfg.Port != DefaultPort {
		t.Errorf("Port = %d, want %d", cfg.Port, DefaultPort)
	}
	if cfg.DataDir != testDir {
		t.Errorf("DataDir = %s, want %s", cfg.DataDir, testDir)
	}
	if cfg.Theme != DefaultTheme {
		t.Errorf("Theme = %s, want %s", cfg.Theme, DefaultTheme)
	}
	if len(cfg.CSRFKey) != 32 {
		t.Errorf("CSRFKey length = %d, want 32", len(cfg.CSRFKey))
	}
	if cfg.AuthUsername != "" {
		t.Errorf("AuthUsername = %s, want empty", cfg.AuthUsername)
	}
	if cfg.AuthPassword != "" {
		t.Errorf("AuthPassword = %s, want empty", cfg.AuthPassword)
	}
}

func TestLoad_EnvironmentVariables(t *testing.T) {
	tests := []struct {
		name         string
		envVars      map[string]string
		wantPort     int
		wantTheme    string
		wantAuthUser string
		wantAuthPass string
	}{
		{
			name:      "custom port",
			envVars:   map[string]string{"TMANOZ_PORT": "9000"},
			wantPort:  9000,
			wantTheme: DefaultTheme,
		},
		{
			name:      "invalid port falls back to default",
			envVars:   map[string]string{"TMANOZ_PORT": "invalid"},
			wantPort:  DefaultPort,
			wantTheme: DefaultTheme,
		},
		{
			name:      "custom theme light",
			envVars:   map[string]string{"TMANOZ_THEME": "light"},
			wantPort:  DefaultPort,
			wantTheme: "light",
		},
		{
			name:      "custom theme dark",
			envVars:   map[string]string{"TMANOZ_THEME": "dark"},
			wantPort:  DefaultPort,
			wantTheme: "dark",
		},
		{
			name: "auth credentials",
			envVars: map[string]string{
				"TMANOZ_AUTH_USER": "admin",
				"TMANOZ_AUTH_PASS": "secret123",
			},
			wantPort:     DefaultPort,
			wantTheme:    DefaultTheme,
			wantAuthUser: "admin",
			wantAuthPass: "secret123",
		},
		{
			name: "all custom values",
			envVars: map[string]string{
				"TMANOZ_PORT":      "3000",
				"TMANOZ_THEME":     "dark",
				"TMANOZ_AUTH_USER": "user1",
				"TMANOZ_AUTH_PASS": "pass1",
			},
			wantPort:     3000,
			wantTheme:    "dark",
			wantAuthUser: "user1",
			wantAuthPass: "pass1",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			clearEnvVars(t)
			testDir := setupTestDir(t)

			// Set env vars
			os.Setenv("TMANOZ_DATA_DIR", testDir)
			for k, v := range tt.envVars {
				os.Setenv(k, v)
			}
			defer clearEnvVars(t)

			cfg, err := Load("")
			if err != nil {
				t.Fatalf("Load() error = %v", err)
			}

			if cfg.Port != tt.wantPort {
				t.Errorf("Port = %d, want %d", cfg.Port, tt.wantPort)
			}
			if cfg.Theme != tt.wantTheme {
				t.Errorf("Theme = %s, want %s", cfg.Theme, tt.wantTheme)
			}
			if cfg.AuthUsername != tt.wantAuthUser {
				t.Errorf("AuthUsername = %s, want %s", cfg.AuthUsername, tt.wantAuthUser)
			}
			if cfg.AuthPassword != tt.wantAuthPass {
				t.Errorf("AuthPassword = %s, want %s", cfg.AuthPassword, tt.wantAuthPass)
			}
		})
	}
}

func TestLoad_DataDirPathTraversal(t *testing.T) {
	// Test cases where path traversal should be rejected (contains .. after cleaning)
	tests := []struct {
		name      string
		dataDir   string
		wantError bool
	}{
		{
			name:      "path traversal with ..",
			dataDir:   "../../../etc/passwd",
			wantError: true,
		},
		{
			name:      "double dot only",
			dataDir:   "..",
			wantError: true,
		},
		{
			name:      "relative path traversal",
			dataDir:   "data/../../../tmp",
			wantError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			clearEnvVars(t)
			os.Setenv("TMANOZ_DATA_DIR", tt.dataDir)
			defer clearEnvVars(t)

			cfg, err := Load("")
			if tt.wantError {
				if err == nil {
					t.Errorf("Load() expected error for path traversal, got nil")
				}
				if cfg != nil {
					t.Errorf("Load() expected nil config on error")
				}
			}
		})
	}
}

func TestLoad_CSRFKeyPersistence(t *testing.T) {
	clearEnvVars(t)
	testDir := setupTestDir(t)
	os.Setenv("TMANOZ_DATA_DIR", testDir)
	defer clearEnvVars(t)

	// First load - generates new key
	cfg1, err := Load("")
	if err != nil {
		t.Fatalf("First Load() error = %v", err)
	}
	if len(cfg1.CSRFKey) != 32 {
		t.Fatalf("First CSRFKey length = %d, want 32", len(cfg1.CSRFKey))
	}

	// Second load - should load existing key
	cfg2, err := Load("")
	if err != nil {
		t.Fatalf("Second Load() error = %v", err)
	}

	// Keys should be identical
	if string(cfg1.CSRFKey) != string(cfg2.CSRFKey) {
		t.Errorf("CSRF keys should be identical on subsequent loads")
	}

	// Verify key file exists
	keyFile := filepath.Join(testDir, ".csrf_key")
	if _, err := os.Stat(keyFile); os.IsNotExist(err) {
		t.Errorf("CSRF key file should exist at %s", keyFile)
	}
}

func TestLoad_CSRFKeyInvalidFile(t *testing.T) {
	clearEnvVars(t)
	testDir := setupTestDir(t)
	os.Setenv("TMANOZ_DATA_DIR", testDir)
	defer clearEnvVars(t)

	// Write invalid key to file
	keyFile := filepath.Join(testDir, ".csrf_key")
	err := os.WriteFile(keyFile, []byte("invalid-base64"), 0600)
	if err != nil {
		t.Fatalf("Failed to write invalid key file: %v", err)
	}

	// Load should generate a new valid key
	cfg, err := Load("")
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if len(cfg.CSRFKey) != 32 {
		t.Errorf("CSRFKey length = %d, want 32", len(cfg.CSRFKey))
	}
}

func TestLoad_CSRFKeyWrongLength(t *testing.T) {
	clearEnvVars(t)
	testDir := setupTestDir(t)
	os.Setenv("TMANOZ_DATA_DIR", testDir)
	defer clearEnvVars(t)

	// Write valid base64 but wrong length key
	shortKey := make([]byte, 16) // Only 16 bytes instead of 32
	encoded := base64.StdEncoding.EncodeToString(shortKey)
	keyFile := filepath.Join(testDir, ".csrf_key")
	err := os.WriteFile(keyFile, []byte(encoded), 0600)
	if err != nil {
		t.Fatalf("Failed to write short key file: %v", err)
	}

	// Load should generate a new valid key
	cfg, err := Load("")
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if len(cfg.CSRFKey) != 32 {
		t.Errorf("CSRFKey length = %d, want 32", len(cfg.CSRFKey))
	}
}

func TestConfig_DBPath(t *testing.T) {
	tests := []struct {
		name     string
		dataDir  string
		wantPath string
	}{
		{
			name:     "default data dir",
			dataDir:  "./data",
			wantPath: "data/tmanoz.db",
		},
		{
			name:     "custom data dir",
			dataDir:  "/var/lib/tmanoz",
			wantPath: "/var/lib/tmanoz/tmanoz.db",
		},
		{
			name:     "relative path",
			dataDir:  "mydata",
			wantPath: "mydata/tmanoz.db",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := &Config{DataDir: tt.dataDir}
			got := cfg.DBPath()
			if got != tt.wantPath {
				t.Errorf("DBPath() = %s, want %s", got, tt.wantPath)
			}
		})
	}
}

func TestLoad_DataDirCreation(t *testing.T) {
	clearEnvVars(t)
	testDir := setupTestDir(t)
	newDir := filepath.Join(testDir, "newdir", "subdir")
	os.Setenv("TMANOZ_DATA_DIR", newDir)
	defer clearEnvVars(t)

	cfg, err := Load("")
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	// Verify directory was created
	if _, err := os.Stat(newDir); os.IsNotExist(err) {
		t.Errorf("Data directory should have been created at %s", newDir)
	}

	if cfg.DataDir != newDir {
		t.Errorf("DataDir = %s, want %s", cfg.DataDir, newDir)
	}
}

func TestDefaultConstants(t *testing.T) {
	if DefaultPort != 8080 {
		t.Errorf("DefaultPort = %d, want 8080", DefaultPort)
	}
	if DefaultDataDir != "./data" {
		t.Errorf("DefaultDataDir = %s, want ./data", DefaultDataDir)
	}
	if DefaultTheme != "system" {
		t.Errorf("DefaultTheme = %s, want system", DefaultTheme)
	}
}
