package main

import (
	"context"
	"encoding/json"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// httptest.NewRecorder captures a handler's response without a network.
func TestRoutes(t *testing.T) {
	app := &App{Version: "test"}
	handler := app.Routes()

	tests := []struct {
		method, path, body string
		wantCode           int
		wantBody           string
	}{
		{"GET", "/healthz", "", 200, "ok"},
		{"GET", "/readyz", "", 503, "not ready"},
		{"GET", "/api/v1/info", "", 200, `"version":"test"`},
		{"GET", "/api/v1/services/billing", "", 200, `"service":"billing"`},
		{"POST", "/api/v1/echo", `{"message":"hi"}`, 200, `"echo":"hi"`},
		{"POST", "/api/v1/echo", `not json`, 400, "error"},
		{"POST", "/api/v1/echo", `{"message":""}`, 400, "error"},
		{"POST", "/healthz", "", 405, ""}, // method not allowed
		{"GET", "/nope", "", 404, ""},
	}
	for _, tt := range tests {
		t.Run(tt.method+" "+tt.path, func(t *testing.T) {
			rec := httptest.NewRecorder()
			req := httptest.NewRequestWithContext(t.Context(), tt.method, tt.path, strings.NewReader(tt.body))
			handler.ServeHTTP(rec, req)
			if rec.Code != tt.wantCode || !strings.Contains(rec.Body.String(), tt.wantBody) {
				t.Errorf("got %d %q, want %d containing %q", rec.Code, rec.Body.String(), tt.wantCode, tt.wantBody)
			}
		})
	}
}

func TestReadyAfterStore(t *testing.T) {
	app := &App{}
	app.ready.Store(true)
	rec := httptest.NewRecorder()
	app.Routes().ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), "GET", "/readyz", nil))
	if rec.Code != 200 {
		t.Errorf("code = %d, want 200", rec.Code)
	}
}

func TestInfoIsJSON(t *testing.T) {
	rec := httptest.NewRecorder()
	(&App{Version: "9"}).Routes().ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), "GET", "/api/v1/info", nil))
	var body map[string]string
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil || body["version"] != "9" {
		t.Errorf("body %q: %v", rec.Body.String(), err)
	}
	if ct := rec.Header().Get("Content-Type"); ct != "application/json" {
		t.Errorf("Content-Type = %q", ct)
	}
}

// httptest.NewServer starts a real server on a random local port.
func TestCheck(t *testing.T) {
	srv := httptest.NewServer((&App{}).Routes())
	defer srv.Close()
	client := &http.Client{Timeout: time.Second}

	if code, err := Check(t.Context(), client, srv.URL+"/healthz"); err != nil || code != 200 {
		t.Errorf("healthz: %d, %v", code, err)
	}
	if code, _ := Check(t.Context(), client, srv.URL+"/readyz"); code != 503 {
		t.Errorf("readyz: %d, want 503", code)
	}
	if _, err := Check(t.Context(), client, "://bad-url"); err == nil {
		t.Error("expected an error for an invalid URL")
	}
}

func TestCheckTimeout(t *testing.T) {
	slow := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		time.Sleep(200 * time.Millisecond)
	}))
	defer slow.Close()
	client := &http.Client{Timeout: 20 * time.Millisecond}
	if _, err := Check(t.Context(), client, slow.URL); err == nil {
		t.Error("expected a timeout error")
	}
}

func freeAddr(t *testing.T) string {
	t.Helper()
	l, err := (&net.ListenConfig{}).Listen(t.Context(), "tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	return l.Addr().String()
}

func TestServeGracefulShutdown(t *testing.T) {
	app := &App{}
	addr := freeAddr(t)
	srv := &http.Server{Addr: addr, Handler: app.Routes(), ReadHeaderTimeout: time.Second}
	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan error, 1)
	go func() { done <- Serve(ctx, srv, app) }()

	client := &http.Client{Timeout: time.Second}
	var code int
	for range 50 { // wait until the server answers
		if code, _ = Check(t.Context(), client, "http://"+addr+"/readyz"); code == 200 {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if code != 200 {
		t.Fatalf("server never became ready (last code %d)", code)
	}
	cancel()
	if err := <-done; err != nil {
		t.Errorf("Serve returned %v", err)
	}
	if app.ready.Load() {
		t.Error("app should not be ready after shutdown")
	}
}

func TestServePortInUse(t *testing.T) {
	l, err := (&net.ListenConfig{}).Listen(t.Context(), "tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	srv := &http.Server{Addr: l.Addr().String(), ReadHeaderTimeout: time.Second}
	if err := Serve(t.Context(), srv, &App{}); err == nil {
		t.Error("expected an error when the port is in use")
	}
}

func TestRun(t *testing.T) {
	srv := httptest.NewServer((&App{}).Routes())
	defer srv.Close()
	var stdout, stderr strings.Builder

	if code := run(t.Context(), []string{"-check", srv.URL + "/healthz"}, &stdout, &stderr); code != 0 || !strings.Contains(stdout.String(), "check ok: 200") {
		t.Errorf("check healthz: code %d, stdout %q", code, stdout.String())
	}
	if code := run(t.Context(), []string{"-check", srv.URL + "/readyz"}, &stdout, &stderr); code != 1 {
		t.Errorf("check readyz: code %d, want 1", code)
	}
	if code := run(t.Context(), []string{"-unknown"}, &stdout, &stderr); code != 2 {
		t.Errorf("unknown flag: code %d, want 2", code)
	}

	// Serving mode: an already-canceled context stops right after starting.
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if code := run(ctx, []string{"-addr", freeAddr(t)}, &stdout, &stderr); code != 0 {
		t.Errorf("serve: code %d, stderr %q", code, stderr.String())
	}
	l, _ := (&net.ListenConfig{}).Listen(t.Context(), "tcp", "127.0.0.1:0")
	defer l.Close()
	if code := run(t.Context(), []string{"-addr", l.Addr().String()}, &stdout, &stderr); code != 1 {
		t.Errorf("port in use: code %d, want 1", code)
	}
}
