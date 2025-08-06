package integration

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"testing"
	"time"

	"example.com/config-sidecar/cmd"
	"example.com/config-sidecar/internal/log"
	"github.com/spf13/cobra"
)

// TestSuite provides shared setup and utilities for integration tests
type TestSuite struct {
	t          *testing.T
	server     *http.Server
	serverAddr string
	tempDir    string
	cleanup    []func()
}

// NewTestSuite creates a new test suite with mock server and temporary directory
func NewTestSuite(t *testing.T) *TestSuite {
	t.Helper()

	// Suppress logger output for tests
	log.SuppressOutputForTests = true

	// Create temporary directory for test files
	tempDir, err := os.MkdirTemp("", "config-sidecar-test-*")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}

	// Find available port
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("Failed to find available port: %v", err)
	}
	port := listener.Addr().(*net.TCPAddr).Port
	listener.Close()

	suite := &TestSuite{
		t:          t,
		serverAddr: fmt.Sprintf("127.0.0.1:%d", port),
		tempDir:    tempDir,
		cleanup:    make([]func(), 0),
	}

	// Start mock server
	suite.startMockServer()

	// Setup cleanup
	t.Cleanup(func() {
		suite.Cleanup()
	})

	return suite
}

// startMockServer starts the mock API server
func (ts *TestSuite) startMockServer() {
	ts.t.Helper()

	mux := http.NewServeMux()

	// Handle /api endpoint (legacy)
	mux.HandleFunc("/api", func(w http.ResponseWriter, r *http.Request) {
		resp := map[string]interface{}{
			"config-name": "test",
			"version":     "latest",
			"schema-id":   "test",
			"data": map[string]interface{}{
				"key": "value",
			},
		}
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(resp); err != nil {
			ts.t.Logf("Failed to encode response: %v", err)
		}
	})

	// Handle /api/config/ endpoint
	mux.HandleFunc("/api/config/", func(w http.ResponseWriter, r *http.Request) {
		resp := map[string]interface{}{
			"configName": "test",
			"schemaId":   "test",
			"version":    1,
			"config": map[string]interface{}{
				"key": "value",
			},
		}
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(resp); err != nil {
			ts.t.Logf("Failed to encode response: %v", err)
		}
	})

	ts.server = &http.Server{
		Addr:    ts.serverAddr,
		Handler: mux,
	}

	// Start server in goroutine
	go func() {
		if err := ts.server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			ts.t.Logf("Server error: %v", err)
		}
	}()

	// Wait for server to be ready
	ts.waitForServer()
}

// waitForServer waits for the mock server to be ready
func (ts *TestSuite) waitForServer() {
	ts.t.Helper()

	timeout := time.After(5 * time.Second)
	ticker := time.NewTicker(10 * time.Millisecond)
	defer ticker.Stop()

	for {
		select {
		case <-timeout:
			ts.t.Fatal("Timeout waiting for server to start")
		case <-ticker.C:
			conn, err := net.Dial("tcp", ts.serverAddr)
			if err == nil {
				conn.Close()
				return
			}
		}
	}
}

// APIUrl returns the mock server API URL
func (ts *TestSuite) APIUrl() string {
	return fmt.Sprintf("http://%s/api", ts.serverAddr)
}

// TempDir returns the temporary directory for test files
func (ts *TestSuite) TempDir() string {
	return ts.tempDir
}

// WriteFile writes content to a file in the temp directory
func (ts *TestSuite) WriteFile(filename string, content []byte) string {
	ts.t.Helper()

	fullPath := filepath.Join(ts.tempDir, filename)
	dir := filepath.Dir(fullPath)

	if err := os.MkdirAll(dir, 0755); err != nil {
		ts.t.Fatalf("Failed to create directory %s: %v", dir, err)
	}

	if err := os.WriteFile(fullPath, content, 0644); err != nil {
		ts.t.Fatalf("Failed to write file %s: %v", fullPath, err)
	}

	return fullPath
}

// CreateCommand creates a fresh Cobra command for testing
func (ts *TestSuite) CreateCommand() *cobra.Command {
	ts.t.Helper()

	// Use the factory function to create a fresh command instance
	// This eliminates global state issues between tests
	return cmd.NewRootCommand()
}

// ExecuteCommand executes a command with the given arguments
func (ts *TestSuite) ExecuteCommand(args ...string) error {
	ts.t.Helper()

	// Change to temp directory for command execution
	originalDir, err := os.Getwd()
	if err != nil {
		ts.t.Fatalf("Failed to get current directory: %v", err)
	}

	if err := os.Chdir(ts.tempDir); err != nil {
		ts.t.Fatalf("Failed to change to temp directory: %v", err)
	}

	// Restore directory after execution
	defer func() {
		if err := os.Chdir(originalDir); err != nil {
			ts.t.Logf("Failed to restore directory: %v", err)
		}
	}()

	cmd := ts.CreateCommand()
	cmd.SetArgs(args)

	return cmd.Execute()
}

// ReadFile reads content from a file in the temp directory
func (ts *TestSuite) ReadFile(filename string) ([]byte, error) {
	ts.t.Helper()

	fullPath := filepath.Join(ts.tempDir, filename)
	return os.ReadFile(fullPath)
}

// AssertFileExists checks if a file exists in the temp directory
func (ts *TestSuite) AssertFileExists(filename string) {
	ts.t.Helper()

	fullPath := filepath.Join(ts.tempDir, filename)
	if _, err := os.Stat(fullPath); os.IsNotExist(err) {
		ts.t.Fatalf("File %s does not exist", filename)
	}
}

// AssertFileContent checks if a file contains expected content
func (ts *TestSuite) AssertFileContent(filename string, expected string) {
	ts.t.Helper()

	content, err := ts.ReadFile(filename)
	if err != nil {
		ts.t.Fatalf("Failed to read file %s: %v", filename, err)
	}

	if string(content) != expected {
		ts.t.Errorf("File %s content mismatch.\nExpected: %q\nActual: %q", filename, expected, string(content))
	}
}

// SetEnv sets an environment variable for the test with proper cleanup
func (ts *TestSuite) SetEnv(key, value string) {
	ts.t.Helper()

	// Store original value if it exists
	originalValue, existed := os.LookupEnv(key)

	if err := os.Setenv(key, value); err != nil {
		ts.t.Fatalf("Failed to set environment variable %s: %v", key, err)
	}

	// Add cleanup to restore environment
	ts.cleanup = append(ts.cleanup, func() {
		if existed {
			os.Setenv(key, originalValue)
		} else {
			os.Unsetenv(key)
		}
	})
}

// Cleanup performs all cleanup operations
func (ts *TestSuite) Cleanup() {
	// Close server
	if ts.server != nil {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := ts.server.Shutdown(ctx); err != nil {
			ts.t.Logf("Failed to shutdown server: %v", err)
		}
	}

	// Run custom cleanup functions
	for _, cleanup := range ts.cleanup {
		cleanup()
	}

	// Remove temp directory
	if ts.tempDir != "" {
		if err := os.RemoveAll(ts.tempDir); err != nil {
			ts.t.Logf("Failed to remove temp directory: %v", err)
		}
	}
}

// Standard test templates and configs
var (
	DefaultTemplate    = []byte(`key: {{ .config.key }}`)
	DefaultEnvTemplate = []byte(`env: {{ .env.CS_KEY }}`)

	ValidConfigTemplate = `config-name: test
version: latest
schema-id: test
api-url: %s
log-format: json
log-level: debug
templates:
  - template: test.go.tpl
    output: test1.out
  - template: test.go.tpl
    output: test2.out
`

	InvalidConfigTemplate = `config-name: test
version: latest
schema-id: test
api-url: %s
log-format: json
log-level: debug
template: test.go.tpl
output: test1.out
`
)
