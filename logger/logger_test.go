package logger_test

import (
	"bytes"
	"encoding/json"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/sgdevelopers29-afk/GoKit-Lite/logger"
)

// captureOutput intercepts the logger output for testing.
func captureOutput(f func()) string {
	var buf bytes.Buffer
	logger.SetOutput(&buf)
	defer logger.SetOutput(os.Stdout)

	f()

	return strings.TrimSpace(buf.String())
}

func TestInfo(t *testing.T) {
	msg := "test info message"
	output := captureOutput(func() {
		logger.Info(msg)
	})

	var entry logger.LogEntry
	err := json.Unmarshal([]byte(output), &entry)
	if err != nil {
		t.Fatalf("Failed to parse JSON output: %v\nOutput: %s", err, output)
	}

	if entry.Level != "INFO" {
		t.Errorf("Expected level INFO, got %s", entry.Level)
	}
	if entry.Message != msg {
		t.Errorf("Expected message %q, got %q", msg, entry.Message)
	}
	if _, err := time.Parse(time.RFC3339, entry.Timestamp); err != nil {
		t.Errorf("Expected valid RFC3339 timestamp, got %s", entry.Timestamp)
	}
}

func TestError(t *testing.T) {
	msg := "test error message"
	output := captureOutput(func() {
		logger.Error(msg)
	})

	var entry logger.LogEntry
	err := json.Unmarshal([]byte(output), &entry)
	if err != nil {
		t.Fatalf("Failed to parse JSON output: %v\nOutput: %s", err, output)
	}

	if entry.Level != "ERROR" {
		t.Errorf("Expected level ERROR, got %s", entry.Level)
	}
	if entry.Message != msg {
		t.Errorf("Expected message %q, got %q", msg, entry.Message)
	}
	if _, err := time.Parse(time.RFC3339, entry.Timestamp); err != nil {
		t.Errorf("Expected valid RFC3339 timestamp, got %s", entry.Timestamp)
	}
}

func TestWarn(t *testing.T) {
	msg := "test warn message"
	output := captureOutput(func() {
		logger.Warn(msg)
	})

	var entry logger.LogEntry
	if err := json.Unmarshal([]byte(output), &entry); err != nil {
		t.Fatalf("Failed to parse JSON output: %v", err)
	}
	if entry.Level != "WARN" || entry.Message != msg {
		t.Errorf("Unexpected entry: %+v", entry)
	}
}

func TestDebug(t *testing.T) {
	msg := "test debug message"
	output := captureOutput(func() {
		logger.Debug(msg)
	})

	var entry logger.LogEntry
	if err := json.Unmarshal([]byte(output), &entry); err != nil {
		t.Fatalf("Failed to parse JSON output: %v", err)
	}
	if entry.Level != "DEBUG" || entry.Message != msg {
		t.Errorf("Unexpected entry: %+v", entry)
	}
}

func TestFormattedLogging(t *testing.T) {
	tests := []struct {
		name     string
		logFunc  func(format string, args ...any)
		level    string
		format   string
		args     []any
		expected string
	}{
		{"Infof", logger.Infof, "INFO", "hello %s", []any{"world"}, "hello world"},
		{"Errorf", logger.Errorf, "ERROR", "error %d", []any{404}, "error 404"},
		{"Warnf", logger.Warnf, "WARN", "warn %s", []any{"slow"}, "warn slow"},
		{"Debugf", logger.Debugf, "DEBUG", "debug %v", []any{true}, "debug true"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			output := captureOutput(func() {
				tt.logFunc(tt.format, tt.args...)
			})

			var entry logger.LogEntry
			if err := json.Unmarshal([]byte(output), &entry); err != nil {
				t.Fatalf("Failed to parse JSON output: %v", err)
			}
			if entry.Level != tt.level || entry.Message != tt.expected {
				t.Errorf("Unexpected entry: %+v", entry)
			}
		})
	}
}

func TestSetOutput(t *testing.T) {
	var buf bytes.Buffer
	logger.SetOutput(&buf)
	
	logger.Info("custom output")
	
	output := strings.TrimSpace(buf.String())
	var entry logger.LogEntry
	if err := json.Unmarshal([]byte(output), &entry); err != nil {
		t.Fatalf("Failed to parse JSON output: %v", err)
	}
	if entry.Message != "custom output" {
		t.Errorf("Unexpected entry: %+v", entry)
	}
	
	// Restore default
	logger.SetOutput(os.Stdout)
}
