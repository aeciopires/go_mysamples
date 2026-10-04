// Command concurrent_health_checker checks many HTTP endpoints at the same
// time, with a limit on concurrency and a timeout per request, prints a
// table and exits non-zero if any endpoint is unhealthy - usable in a CI
// pipeline, a cron job or after a deployment.
//
//	go run ./19_concurrent_health_checker -file 19_concurrent_health_checker/testdata/endpoints.txt
//	go run ./19_concurrent_health_checker -concurrency 2 -timeout 2s https://go.dev https://example.invalid
//
// Official references:
//   - https://pkg.go.dev/golang.org/x/sync/errgroup (Group.SetLimit)
//   - https://pkg.go.dev/net/http#Client
//   - https://pkg.go.dev/text/tabwriter
//   - https://pkg.go.dev/bufio#Scanner
//   - https://go.dev/blog/pipelines
package main

import (
	"bufio"
	"context"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"text/tabwriter"
	"time"

	"golang.org/x/sync/errgroup"
)

// Result is the outcome of checking one URL.
type Result struct {
	URL      string
	Status   int
	Duration time.Duration
	Err      error
}

// Healthy reports whether the endpoint answered with a 2xx or 3xx status.
func (r Result) Healthy() bool {
	return r.Err == nil && r.Status >= 200 && r.Status < 400
}

// ReadURLs reads one URL per line, skipping blank lines and # comments.
func ReadURLs(r io.Reader) ([]string, error) {
	var urls []string
	scanner := bufio.NewScanner(r)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		urls = append(urls, line)
	}
	return urls, scanner.Err()
}

// CheckAll checks every URL with at most `concurrency` requests in flight.
// The results keep the input order because each goroutine writes only its
// own index.
func CheckAll(ctx context.Context, client *http.Client, urls []string, concurrency int) []Result {
	results := make([]Result, len(urls))
	g, ctx := errgroup.WithContext(ctx)
	g.SetLimit(concurrency) // g.Go blocks while `concurrency` goroutines are running
	for i, url := range urls {
		g.Go(func() error {
			results[i] = checkOne(ctx, client, url)
			return nil // a failed check is a result, not a reason to stop the others
		})
	}
	_ = g.Wait()
	return results
}

func checkOne(ctx context.Context, client *http.Client, url string) Result {
	start := time.Now()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return Result{URL: url, Err: err}
	}
	req.Header.Set("User-Agent", "go-mysamples-health-checker")
	resp, err := client.Do(req)
	if err != nil {
		return Result{URL: url, Err: err, Duration: time.Since(start)}
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 1<<20))
	return Result{URL: url, Status: resp.StatusCode, Duration: time.Since(start)}
}

// PrintTable writes aligned columns with text/tabwriter and returns how
// many endpoints are unhealthy.
func PrintTable(w io.Writer, results []Result) (unhealthy int) {
	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	fmt.Fprintln(tw, "STATUS\tCODE\tTIME\tURL")
	for _, r := range results {
		state, code := "OK", fmt.Sprint(r.Status)
		if !r.Healthy() {
			state = "FAIL"
			unhealthy++
		}
		if r.Err != nil {
			code = "-"
		}
		fmt.Fprintf(tw, "%s\t%s\t%s\t%s\n", state, code, r.Duration.Round(time.Millisecond), r.URL)
	}
	_ = tw.Flush()
	return unhealthy
}

func run(ctx context.Context, args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("concurrent_health_checker", flag.ContinueOnError)
	fs.SetOutput(stderr)
	file := fs.String("file", "", "file with one URL per line")
	concurrency := fs.Int("concurrency", 10, "maximum requests in flight")
	timeout := fs.Duration("timeout", 5*time.Second, "timeout per request")
	if err := fs.Parse(args); err != nil {
		return 2
	}

	urls := fs.Args()
	if *file != "" {
		f, err := os.Open(*file)
		if err != nil {
			fmt.Fprintln(stderr, "error:", err)
			return 2
		}
		defer f.Close()
		fromFile, err := ReadURLs(f)
		if err != nil {
			fmt.Fprintln(stderr, "error:", err)
			return 2
		}
		urls = append(urls, fromFile...)
	}
	if len(urls) == 0 || *concurrency < 1 {
		fmt.Fprintln(stderr, "usage: concurrent_health_checker [-file FILE] [-concurrency N>=1] [-timeout D] [URL...]")
		return 2
	}

	client := &http.Client{Timeout: *timeout}
	results := CheckAll(ctx, client, urls, *concurrency)
	if unhealthy := PrintTable(stdout, results); unhealthy > 0 {
		fmt.Fprintf(stderr, "%d of %d endpoint(s) unhealthy\n", unhealthy, len(results))
		return 1
	}
	return 0
}

func main() {
	os.Exit(run(context.Background(), os.Args[1:], os.Stdout, os.Stderr))
}
