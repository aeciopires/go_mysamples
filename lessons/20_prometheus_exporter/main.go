// Command prometheus_exporter is a Prometheus exporter for a backup
// directory: on every scrape it reports how many files there are, their
// total size and the modification time of the newest one, so an alert can
// fire when backups stop arriving.
//
//	go run ./20_prometheus_exporter -dir /tmp -addr :9101
//	curl -s localhost:9101/metrics | grep '^backup_'
//
// Official references:
//   - https://prometheus.io/docs/instrumenting/writing_exporters/
//   - https://prometheus.io/docs/practices/naming/
//   - https://pkg.go.dev/github.com/prometheus/client_golang/prometheus
//   - https://pkg.go.dev/github.com/prometheus/client_golang/prometheus/promhttp
//   - https://pkg.go.dev/github.com/prometheus/client_golang/prometheus/testutil
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/collectors"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

// BackupCollector implements prometheus.Collector. Reading the directory
// inside Collect means the values are always fresh at scrape time - the
// pattern the "Writing exporters" guide recommends.
type BackupCollector struct {
	dir string

	up     *prometheus.Desc
	files  *prometheus.Desc
	size   *prometheus.Desc
	newest *prometheus.Desc
}

// NewBackupCollector describes the metrics. Names follow the Prometheus
// conventions: a namespace prefix, base units (bytes, seconds).
func NewBackupCollector(dir string) *BackupCollector {
	labels := []string{"dir"}
	return &BackupCollector{
		dir:    dir,
		up:     prometheus.NewDesc("backup_up", "1 if the backup directory could be read, 0 otherwise.", labels, nil),
		files:  prometheus.NewDesc("backup_files", "Number of regular files in the backup directory.", labels, nil),
		size:   prometheus.NewDesc("backup_size_bytes", "Total size of the files in the backup directory.", labels, nil),
		newest: prometheus.NewDesc("backup_newest_file_timestamp_seconds", "Modification time of the newest file, in Unix seconds.", labels, nil),
	}
}

// Describe sends every metric description.
func (c *BackupCollector) Describe(ch chan<- *prometheus.Desc) {
	ch <- c.up
	ch <- c.files
	ch <- c.size
	ch <- c.newest
}

// Collect reads the directory and sends the current values.
func (c *BackupCollector) Collect(ch chan<- prometheus.Metric) {
	files, size, newest, err := scan(c.dir)
	if err != nil {
		ch <- prometheus.MustNewConstMetric(c.up, prometheus.GaugeValue, 0, c.dir)
		return
	}
	ch <- prometheus.MustNewConstMetric(c.up, prometheus.GaugeValue, 1, c.dir)
	ch <- prometheus.MustNewConstMetric(c.files, prometheus.GaugeValue, float64(files), c.dir)
	ch <- prometheus.MustNewConstMetric(c.size, prometheus.GaugeValue, float64(size), c.dir)
	if !newest.IsZero() {
		ch <- prometheus.MustNewConstMetric(c.newest, prometheus.GaugeValue, float64(newest.Unix()), c.dir)
	}
}

// scan returns the number of regular files directly inside dir, their
// total size and the newest modification time.
func scan(dir string) (files int, size int64, newest time.Time, err error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return 0, 0, time.Time{}, err
	}
	for _, e := range entries {
		if !e.Type().IsRegular() {
			continue
		}
		info, err := e.Info()
		if err != nil {
			continue // removed while scanning
		}
		files++
		size += info.Size()
		if info.ModTime().After(newest) {
			newest = info.ModTime()
		}
	}
	return files, size, newest, nil
}

// NewHandler builds a dedicated registry (instead of the global default)
// with the backup collector plus Go runtime and process metrics.
func NewHandler(dir string) http.Handler {
	reg := prometheus.NewRegistry()
	reg.MustRegister(
		NewBackupCollector(dir),
		collectors.NewGoCollector(),
		collectors.NewProcessCollector(collectors.ProcessCollectorOpts{}),
	)
	mux := http.NewServeMux()
	mux.Handle("GET /metrics", promhttp.HandlerFor(reg, promhttp.HandlerOpts{}))
	mux.HandleFunc("GET /", func(w http.ResponseWriter, _ *http.Request) {
		fmt.Fprintln(w, `<html><body><a href="/metrics">metrics</a></body></html>`)
	})
	return mux
}

func run(ctx context.Context, args []string, stderr io.Writer) int {
	fs := flag.NewFlagSet("prometheus_exporter", flag.ContinueOnError)
	fs.SetOutput(stderr)
	dir := fs.String("dir", ".", "backup directory to watch")
	addr := fs.String("addr", ":9101", "listen address")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	logger := slog.New(slog.NewJSONHandler(stderr, nil))

	srv := &http.Server{Addr: *addr, Handler: NewHandler(*dir), ReadHeaderTimeout: 5 * time.Second}
	errCh := make(chan error, 1)
	go func() { errCh <- srv.ListenAndServe() }()
	logger.Info("exporter started", "addr", *addr, "dir", *dir)

	select {
	case err := <-errCh:
		logger.Error("server failed", "err", err)
		return 1
	case <-ctx.Done():
	}
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil && !errors.Is(err, http.ErrServerClosed) {
		logger.Error("shutdown failed", "err", err)
		return 1
	}
	logger.Info("exporter stopped")
	return 0
}

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	code := run(ctx, os.Args[1:], os.Stderr)
	stop()
	os.Exit(code)
}
