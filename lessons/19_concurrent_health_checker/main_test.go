package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestReadURLs(t *testing.T) {
	in := "# comment\n\nhttps://a.example\n  https://b.example  \n"
	got, err := ReadURLs(strings.NewReader(in))
	if err != nil || !slices.Equal(got, []string{"https://a.example", "https://b.example"}) {
		t.Errorf("got %v, %v", got, err)
	}
}

// newServer answers with the status code in the path, e.g. /503, after an
// optional delay, and tracks the maximum number of requests in flight.
func newServer(t *testing.T, delay time.Duration, inFlight, maxInFlight *atomic.Int32) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n := inFlight.Add(1)
		defer inFlight.Add(-1)
		for {
			m := maxInFlight.Load()
			if n <= m || maxInFlight.CompareAndSwap(m, n) {
				break
			}
		}
		time.Sleep(delay)
		switch r.URL.Path {
		case "/503":
			w.WriteHeader(http.StatusServiceUnavailable)
		case "/301":
			http.Redirect(w, r, "/200", http.StatusMovedPermanently)
		default:
			w.WriteHeader(http.StatusOK)
		}
	}))
	t.Cleanup(srv.Close)
	return srv
}

func TestCheckAllRespectsLimitAndOrder(t *testing.T) {
	var inFlight, maxInFlight atomic.Int32
	srv := newServer(t, 30*time.Millisecond, &inFlight, &maxInFlight)
	urls := []string{srv.URL + "/200", srv.URL + "/503", srv.URL + "/301", srv.URL + "/200", srv.URL + "/200", srv.URL + "/200"}

	results := CheckAll(t.Context(), &http.Client{Timeout: time.Second}, urls, 2)

	if got := maxInFlight.Load(); got > 2 {
		t.Errorf("max in flight = %d, want <= 2", got)
	}
	wantHealthy := []bool{true, false, true, true, true, true}
	for i, r := range results {
		if r.URL != urls[i] || r.Healthy() != wantHealthy[i] {
			t.Errorf("result %d = %+v, want healthy=%v", i, r, wantHealthy[i])
		}
	}
}

func TestCheckAllErrors(t *testing.T) {
	var a, b atomic.Int32
	slow := newServer(t, 200*time.Millisecond, &a, &b)
	results := CheckAll(t.Context(), &http.Client{Timeout: 20 * time.Millisecond}, []string{slow.URL, "://bad"}, 5)
	for _, r := range results {
		if r.Err == nil || r.Healthy() {
			t.Errorf("expected an error: %+v", r)
		}
	}
}

func TestPrintTable(t *testing.T) {
	var out strings.Builder
	n := PrintTable(&out, []Result{
		{URL: "https://ok", Status: 200},
		{URL: "https://down", Status: 500},
		{URL: "https://err", Err: os.ErrDeadlineExceeded},
	})
	if n != 2 {
		t.Errorf("unhealthy = %d, want 2", n)
	}
	for _, want := range []string{"STATUS  CODE", "OK      200", "FAIL    500", "FAIL    -"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("table lacks %q:\n%s", want, out.String())
		}
	}
}

func TestRun(t *testing.T) {
	var a, b atomic.Int32
	srv := newServer(t, 0, &a, &b)
	file := filepath.Join(t.TempDir(), "urls.txt")
	if err := os.WriteFile(file, []byte(srv.URL+"/200\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		args []string
		want int
	}{
		{[]string{"-file", file}, 0},
		{[]string{"-file", file, srv.URL + "/503"}, 1},
		{[]string{"-file", filepath.Join(t.TempDir(), "missing")}, 2},
		{[]string{"-concurrency", "0", srv.URL}, 2},
		{[]string{}, 2},
		{[]string{"-nope"}, 2},
	}
	for _, tt := range tests {
		var stdout, stderr strings.Builder
		if got := run(t.Context(), tt.args, &stdout, &stderr); got != tt.want {
			t.Errorf("run(%v) = %d, want %d; stderr %q", tt.args, got, tt.want, stderr.String())
		}
	}
}
