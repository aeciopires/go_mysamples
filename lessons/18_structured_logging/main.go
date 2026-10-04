// Command structured_logging shows log/slog: structured logs (key=value
// or JSON), levels, attributes shared by every line, groups and a level
// chosen by an environment variable - logs that Loki, CloudWatch Logs
// Insights, Elasticsearch or Datadog can parse and filter.
//
//	go run ./18_structured_logging
//	LOG_FORMAT=text LOG_LEVEL=debug go run ./18_structured_logging
//
// Official references:
//   - https://pkg.go.dev/log/slog
//   - https://go.dev/blog/slog
package main

import (
	"errors"
	"io"
	"log/slog"
	"os"
	"strings"
	"time"
)

// ParseLevel converts "debug", "info", "warn" or "error" (any case) to a
// slog.Level. slog.Level implements UnmarshalText, so we reuse it.
func ParseLevel(text string) (slog.Level, error) {
	var level slog.Level
	if text == "" {
		return slog.LevelInfo, nil
	}
	err := level.UnmarshalText([]byte(text))
	return level, err
}

// NewLogger builds a logger that writes JSON (default) or text to w,
// dropping messages below level. Every line carries service and version.
func NewLogger(w io.Writer, format string, level slog.Level, service, version string) *slog.Logger {
	opts := &slog.HandlerOptions{Level: level}
	var handler slog.Handler
	if strings.EqualFold(format, "text") {
		handler = slog.NewTextHandler(w, opts)
	} else {
		handler = slog.NewJSONHandler(w, opts)
	}
	return slog.New(handler).With("service", service, "version", version)
}

// Deploy logs the steps of a fake deployment at different levels.
func Deploy(logger *slog.Logger, app string, replicas int) error {
	// A child logger: every line below also has app=<app>.
	log := logger.With("app", app)
	start := time.Now()

	log.Debug("rendering manifests", "replicas", replicas)
	log.Info("deployment started",
		slog.Int("replicas", replicas),
		slog.Group("image", slog.String("repository", "nginx"), slog.String("tag", "1.29")),
	)
	if replicas > 5 {
		err := errors.New("quota exceeded")
		log.Error("deployment failed", "err", err, "max_replicas", 5)
		return err
	}
	if replicas == 1 {
		log.Warn("single replica has no high availability")
	}
	log.Info("deployment finished", "duration", time.Since(start).Round(time.Millisecond))
	return nil
}

// run reads LOG_LEVEL and LOG_FORMAT through getenv and logs to stdout.
func run(getenv func(string) string, stdout, stderr io.Writer) int {
	level, err := ParseLevel(getenv("LOG_LEVEL"))
	if err != nil {
		slog.New(slog.NewTextHandler(stderr, nil)).Error("invalid LOG_LEVEL", "err", err)
		return 2
	}
	logger := NewLogger(stdout, getenv("LOG_FORMAT"), level, "deployer", "1.0.0")
	slog.SetDefault(logger) // slog.Info(...) anywhere now uses it

	_ = Deploy(logger, "web", 1)
	_ = Deploy(logger, "batch", 8)
	return 0
}

func main() {
	os.Exit(run(os.Getenv, os.Stdout, os.Stderr))
}
