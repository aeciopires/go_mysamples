package main

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"strings"
	"testing"
)

func TestParseLevel(t *testing.T) {
	tests := map[string]slog.Level{"": slog.LevelInfo, "debug": slog.LevelDebug, "WARN": slog.LevelWarn, "error": slog.LevelError}
	for text, want := range tests {
		if got, err := ParseLevel(text); err != nil || got != want {
			t.Errorf("ParseLevel(%q) = %v, %v; want %v", text, got, err, want)
		}
	}
	if _, err := ParseLevel("verbose"); err == nil {
		t.Error("expected an error for an unknown level")
	}
}

// decodeLines parses one JSON object per line - exactly what a log
// pipeline would do with this output.
func decodeLines(t *testing.T, out string) []map[string]any {
	t.Helper()
	var lines []map[string]any
	for _, line := range strings.Split(strings.TrimSpace(out), "\n") {
		var m map[string]any
		if err := json.Unmarshal([]byte(line), &m); err != nil {
			t.Fatalf("not JSON: %q: %v", line, err)
		}
		lines = append(lines, m)
	}
	return lines
}

func TestDeployJSONLogs(t *testing.T) {
	var buf bytes.Buffer
	logger := NewLogger(&buf, "json", slog.LevelInfo, "svc", "9.9.9")
	if err := Deploy(logger, "web", 2); err != nil {
		t.Fatal(err)
	}
	lines := decodeLines(t, buf.String())
	if len(lines) != 2 { // the Debug line is filtered out at Info level
		t.Fatalf("got %d lines:\n%s", len(lines), buf.String())
	}
	first := lines[0]
	if first["msg"] != "deployment started" || first["service"] != "svc" || first["app"] != "web" || first["replicas"] != float64(2) {
		t.Errorf("unexpected first line: %v", first)
	}
	if image, _ := first["image"].(map[string]any); image["tag"] != "1.29" {
		t.Errorf("group image not found: %v", first)
	}
}

func TestDeployLevels(t *testing.T) {
	var buf bytes.Buffer
	logger := NewLogger(&buf, "text", slog.LevelDebug, "svc", "1")
	_ = Deploy(logger, "web", 1)
	out := buf.String()
	for _, want := range []string{"level=DEBUG", "level=WARN", "msg=\"single replica", "app=web"} {
		if !strings.Contains(out, want) {
			t.Errorf("text output lacks %q:\n%s", want, out)
		}
	}

	buf.Reset()
	if err := Deploy(NewLogger(&buf, "json", slog.LevelError, "svc", "1"), "batch", 9); err == nil {
		t.Fatal("expected an error")
	}
	lines := decodeLines(t, buf.String())
	if len(lines) != 1 || lines[0]["level"] != "ERROR" || lines[0]["err"] != "quota exceeded" {
		t.Errorf("got %v", lines)
	}
}

func TestRun(t *testing.T) {
	env := map[string]string{"LOG_FORMAT": "text"}
	getenv := func(k string) string { return env[k] }
	var stdout, stderr bytes.Buffer
	if code := run(getenv, &stdout, &stderr); code != 0 || !strings.Contains(stdout.String(), "service=deployer") {
		t.Errorf("code %d, stdout %q", code, stdout.String())
	}
	env["LOG_LEVEL"] = "loud"
	if code := run(getenv, &stdout, &stderr); code != 2 || !strings.Contains(stderr.String(), "invalid LOG_LEVEL") {
		t.Errorf("code %d, stderr %q", code, stderr.String())
	}
}
