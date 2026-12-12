package main

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"strings"
	"testing"
)

func TestLoggerTimestampIsUTC(t *testing.T) {
	var buf bytes.Buffer
	newLogger(&buf, slog.LevelInfo).Info("hello")

	var line map[string]any
	if err := json.Unmarshal(buf.Bytes(), &line); err != nil {
		t.Fatal(err)
	}
	ts, _ := line["time"].(string)
	if !strings.HasSuffix(ts, "Z") {
		t.Errorf("time %q is not UTC (expected Z suffix)", ts)
	}
}

func TestLoggerNonTimeAttrNamedTimeDoesNotPanic(t *testing.T) {
	var buf bytes.Buffer
	logger := newLogger(&buf, slog.LevelInfo)

	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("logging a non-time attribute named %q panicked: %v", slog.TimeKey, r)
		}
	}()
	logger.Info("hello", slog.String(slog.TimeKey, "not-a-time"))

	if !strings.Contains(buf.String(), "not-a-time") {
		t.Errorf("expected attribute value in output, got %s", buf.String())
	}
}
