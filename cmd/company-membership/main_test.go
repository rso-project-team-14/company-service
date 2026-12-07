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
