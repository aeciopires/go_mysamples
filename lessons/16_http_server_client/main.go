// Command http_server_client runs a small HTTP service with health and
// readiness endpoints, a JSON API and graceful shutdown, plus an HTTP
// client with a timeout - the shape of many internal tools and sidecars.
//
//	go run ./16_http_server_client                    # server on :8080
//	curl -i localhost:8080/healthz
//	curl -s localhost:8080/api/v1/info
//	curl -s -X POST localhost:8080/api/v1/echo -d '{"message":"hi"}'
//	go run ./16_http_server_client -check http://localhost:8080/healthz
//
// Official references:
//   - https://pkg.go.dev/net/http
//   - https://go.dev/blog/routing-enhancements (method and wildcard patterns, Go 1.22+)
//   - https://pkg.go.dev/net/http#Server.Shutdown
//   - https://pkg.go.dev/os/signal#NotifyContext
//   - https://pkg.go.dev/net/http/httptest
//   - https://kubernetes.io/docs/tasks/configure-pod-container/configure-liveness-readiness-startup-probes/
package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"sync/atomic"
	"syscall"
	"time"
)

// App holds the state the handlers need. ready flips to true once the app
// can serve traffic; a readiness probe uses it to decide whether to send
// requests here.
type App struct {
	Version string
	ready   atomic.Bool
}

// Routes registers every endpoint. Patterns such as "GET /healthz" and
// "/api/v1/services/{name}" need Go 1.22+.
func (a *App) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", a.handleHealth)
	mux.HandleFunc("GET /readyz", a.handleReady)
	mux.HandleFunc("GET /api/v1/info", a.handleInfo)
	mux.HandleFunc("GET /api/v1/services/{name}", a.handleService)
	mux.HandleFunc("POST /api/v1/echo", a.handleEcho)
	return mux
}

// handleHealth (liveness): the process is up and answering.
func (a *App) handleHealth(w http.ResponseWriter, _ *http.Request) {
	w.WriteHeader(http.StatusOK)
	fmt.Fprintln(w, "ok")
}

// handleReady (readiness): 503 until the app is ready.
func (a *App) handleReady(w http.ResponseWriter, _ *http.Request) {
	if !a.ready.Load() {
		http.Error(w, "not ready", http.StatusServiceUnavailable)
		return
	}
	fmt.Fprintln(w, "ready")
}

func (a *App) handleInfo(w http.ResponseWriter, _ *http.Request) {
	hostname, _ := os.Hostname()
	writeJSON(w, http.StatusOK, map[string]string{"version": a.Version, "hostname": hostname})
}

// handleService reads the {name} wildcard with r.PathValue.
func (a *App) handleService(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"service": r.PathValue("name"), "status": "running"})
}

type echoRequest struct {
	Message string `json:"message"`
}

// handleEcho decodes a JSON body, limited to 1 MiB.
func (a *App) handleEcho(w http.ResponseWriter, r *http.Request) {
	var req echoRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&req); err != nil || req.Message == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "body must be JSON with a non-empty message"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"echo": req.Message})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

// Check calls url with a timeout and returns the status code. Never use
// http.Get in tools: the default client has no timeout.
func Check(ctx context.Context, client *http.Client, url string) (int, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return 0, err
	}
	resp, err := client.Do(req)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, resp.Body) // drain so the connection can be reused
	return resp.StatusCode, nil
}

// Serve runs srv until ctx is canceled, then shuts down gracefully: it
// stops accepting connections and waits for in-flight requests.
func Serve(ctx context.Context, srv *http.Server, app *App) error {
	// Bind the port first: if it fails (e.g. port already in use) we return
	// the error, and the app only reports ready once it can accept requests.
	var lc net.ListenConfig
	ln, err := lc.Listen(ctx, "tcp", srv.Addr)
	if err != nil {
		return err
	}
	app.ready.Store(true)
	errCh := make(chan error, 1)
	go func() { errCh <- srv.Serve(ln) }()

	select {
	case err := <-errCh:
		app.ready.Store(false)
		return err
	case <-ctx.Done():
	}
	app.ready.Store(false)
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		return err
	}
	if err := <-errCh; !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}

// run parses flags and either checks a URL or serves until ctx is done.
func run(ctx context.Context, args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("http_server_client", flag.ContinueOnError)
	fs.SetOutput(stderr)
	addr := fs.String("addr", ":8080", "listen address")
	check := fs.String("check", "", "instead of serving, GET this URL and exit 0 on 2xx")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	logger := log.New(stderr, "", log.LstdFlags)

	if *check != "" {
		client := &http.Client{Timeout: 5 * time.Second}
		code, err := Check(ctx, client, *check)
		if err != nil || code < 200 || code > 299 {
			logger.Printf("check failed: code=%d err=%v", code, err)
			return 1
		}
		fmt.Fprintln(stdout, "check ok:", code)
		return 0
	}

	app := &App{Version: "1.0.0"}
	srv := &http.Server{
		Addr:              *addr,
		Handler:           app.Routes(),
		ReadHeaderTimeout: 5 * time.Second,
	}
	logger.Printf("starting server on %s", *addr)
	if err := Serve(ctx, srv, app); err != nil {
		logger.Print(err)
		return 1
	}
	logger.Print("server stopped")
	return 0
}

func main() {
	// SIGINT (Ctrl+C) or SIGTERM (sent by Kubernetes/ECS/systemd on stop)
	// cancels ctx and starts the graceful shutdown.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	code := run(ctx, os.Args[1:], os.Stdout, os.Stderr)
	stop()
	os.Exit(code)
}
