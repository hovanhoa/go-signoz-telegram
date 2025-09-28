package logger

import (
	"bytes"
	"io"
	"testing"

	"github.com/sirupsen/logrus"
)

func TestInitAndGetLogger(t *testing.T) {
	var buf bytes.Buffer
	Init(&buf, logrus.DebugLevel)
	l := GetLogger()
	if l == nil {
		t.Fatal("GetLogger returned nil")
	}
	if l.GetLevel() != logrus.DebugLevel {
		t.Errorf("Expected log level %v, got %v", logrus.DebugLevel, l.GetLevel())
	}
}

func TestLoggingFunctions(t *testing.T) {
	var buf bytes.Buffer
	Init(&buf, logrus.InfoLevel)

	Debug("debug message should not appear at InfoLevel")
	Info("info message")
	Warn("warn message")
	Error("error message")

	// Check that info, warn, error are present
	out := buf.String()
	if !contains(out, "info message") {
		t.Error("Info message not found in log output")
	}
	if !contains(out, "warn message") {
		t.Error("Warn message not found in log output")
	}
	if !contains(out, "error message") {
		t.Error("Error message not found in log output")
	}
	if contains(out, "debug message") {
		t.Error("Debug message should not be present at InfoLevel")
	}
}

func TestWithFieldAndWithFields(t *testing.T) {
	var buf bytes.Buffer
	Init(&buf, logrus.InfoLevel)
	WithField("key", "value").Info("with field")
	WithFields(Fields{"foo": "bar", "baz": 123}).Info("with fields")
	out := buf.String()
	if !contains(out, "with field") || !contains(out, "key") {
		t.Error("WithField did not log expected output")
	}
	if !contains(out, "with fields") || !contains(out, "foo") || !contains(out, "baz") {
		t.Error("WithFields did not log expected output")
	}
}

func TestWithError(t *testing.T) {
	var buf bytes.Buffer
	Init(&buf, logrus.InfoLevel)
	WithError(io.EOF).Info("with error")
	out := buf.String()
	if !contains(out, "with error") || !contains(out, "EOF") {
		t.Error("WithError did not log expected output")
	}
}

func contains(s, substr string) bool {
	return bytes.Contains([]byte(s), []byte(substr))
}
