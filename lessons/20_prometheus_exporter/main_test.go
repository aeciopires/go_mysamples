package main

import (
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/prometheus/client_golang/prometheus/testutil"
)

func writeBackup(t *testing.T, dir, name string, size int, mtime time.Time) {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, make([]byte, size), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(path, mtime, mtime); err != nil {
		t.Fatal(err)
	}
}

// testutil.CollectAndCompare checks the collector's output against the
// Prometheus text exposition format.
func TestBackupCollector(t *testing.T) {
	dir := t.TempDir()
	writeBackup(t, dir, "db-1.sql.gz", 100, time.Unix(1_700_000_000, 0))
	writeBackup(t, dir, "db-2.sql.gz", 50, time.Unix(1_700_086_400, 0))
	if err := os.Mkdir(filepath.Join(dir, "subdir"), 0o755); err != nil { // directories are ignored
		t.Fatal(err)
	}

	expected := fmt.Sprintf(`
# HELP backup_files Number of regular files in the backup directory.
# TYPE backup_files gauge
backup_files{dir=%[1]q} 2
# HELP backup_newest_file_timestamp_seconds Modification time of the newest file, in Unix seconds.
# TYPE backup_newest_file_timestamp_seconds gauge
backup_newest_file_timestamp_seconds{dir=%[1]q} 1.7000864e+09
# HELP backup_size_bytes Total size of the files in the backup directory.
# TYPE backup_size_bytes gauge
backup_size_bytes{dir=%[1]q} 150
# HELP backup_up 1 if the backup directory could be read, 0 otherwise.
# TYPE backup_up gauge
backup_up{dir=%[1]q} 1
`, dir)
	if err := testutil.CollectAndCompare(NewBackupCollector(dir), strings.NewReader(expected)); err != nil {
		t.Error(err)
	}
}

func TestBackupCollectorEmptyAndMissing(t *testing.T) {
	if n := testutil.CollectAndCount(NewBackupCollector(t.TempDir())); n != 3 { // no newest-file metric
		t.Errorf("empty dir: %d metrics, want 3", n)
	}
	missing := filepath.Join(t.TempDir(), "missing")
	expected := fmt.Sprintf("# HELP backup_up 1 if the backup directory could be read, 0 otherwise.\n# TYPE backup_up gauge\nbackup_up{dir=%q} 0\n", missing)
	if err := testutil.CollectAndCompare(NewBackupCollector(missing), strings.NewReader(expected), "backup_up"); err != nil {
		t.Error(err)
	}
}

func TestLint(t *testing.T) {
	problems, err := testutil.CollectAndLint(NewBackupCollector(t.TempDir()))
	if err != nil || len(problems) > 0 {
		t.Errorf("lint problems: %v %v", problems, err)
	}
}

func TestHandler(t *testing.T) {
	srv := httptest.NewServer(NewHandler(t.TempDir()))
	defer srv.Close()
	resp, err := get(t, srv, "/metrics")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	body := string(data)
	for _, want := range []string{"backup_up{", "go_goroutines", "process_"} {
		if !strings.Contains(body, want) {
			t.Errorf("/metrics lacks %q", want)
		}
	}
	home, err := get(t, srv, "/")
	if err != nil {
		t.Fatal(err)
	}
	home.Body.Close()
	if home.StatusCode != 200 {
		t.Errorf("/ status %d", home.StatusCode)
	}
}

func TestRun(t *testing.T) {
	var stderr strings.Builder
	if code := run(t.Context(), []string{"-bogus"}, &stderr); code != 2 {
		t.Errorf("bad flag: %d", code)
	}
	l, err := (&net.ListenConfig{}).Listen(t.Context(), "tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := l.Addr().String()
	if code := run(t.Context(), []string{"-addr", addr}, &stderr); code != 1 {
		t.Errorf("port in use: %d", code)
	}
	l.Close()

	ctx, cancel := context.WithTimeout(t.Context(), 100*time.Millisecond)
	defer cancel()
	if code := run(ctx, []string{"-addr", addr, "-dir", t.TempDir()}, &stderr); code != 0 {
		t.Errorf("graceful stop: %d; %s", code, stderr.String())
	}
}

// get sends a GET request with the test's context to the test server.
func get(t *testing.T, srv *httptest.Server, path string) (*http.Response, error) {
	t.Helper()
	req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, srv.URL+path, nil)
	if err != nil {
		return nil, err
	}
	return srv.Client().Do(req)
}
