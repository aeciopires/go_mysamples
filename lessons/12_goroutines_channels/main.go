// Command goroutines_channels shows goroutines, sync.WaitGroup, channels
// (unbuffered and buffered), select with a timeout and a worker pool.
//
//	go run ./12_goroutines_channels
//	go test -race ./12_goroutines_channels
//
// Official references:
//   - https://go.dev/tour/concurrency/1 to /concurrency/6
//   - https://go.dev/doc/effective_go#concurrency
//   - https://go.dev/blog/pipelines
//   - https://pkg.go.dev/sync#WaitGroup.Go (Go 1.25+)
//   - https://go.dev/ref/spec#Select_statements
package main

import (
	"fmt"
	"slices"
	"strings"
	"sync"
	"time"
)

// CheckAll "checks" every host concurrently, one goroutine per host, and
// waits for all of them with a WaitGroup. Each goroutine writes only to
// its own index of results, so no lock is needed.
func CheckAll(hosts []string, check func(string) bool) []bool {
	results := make([]bool, len(hosts))
	var wg sync.WaitGroup
	for i, host := range hosts {
		// wg.Go (Go 1.25+) does wg.Add(1), starts the goroutine and calls
		// wg.Done when the function returns.
		wg.Go(func() {
			results[i] = check(host)
		})
	}
	wg.Wait() // blocks until every goroutine has finished
	return results
}

// Generate sends 1..n on a channel and closes it, so the receiver's range
// loop ends. Closing is the sender's job.
func Generate(n int) <-chan int {
	out := make(chan int) // unbuffered: each send waits for a receiver
	go func() {
		defer close(out)
		for i := range n {
			out <- i + 1
		}
	}()
	return out
}

// Square is a pipeline stage: it reads from in and writes to its output.
func Square(in <-chan int) <-chan int {
	out := make(chan int)
	go func() {
		defer close(out)
		for v := range in {
			out <- v * v
		}
	}()
	return out
}

// WaitFor returns the value received from ch, or an error after timeout.
// select waits on several channel operations and runs the first ready one.
func WaitFor(ch <-chan string, timeout time.Duration) (string, error) {
	select {
	case v := <-ch:
		return v, nil
	case <-time.After(timeout):
		return "", fmt.Errorf("timed out after %s", timeout)
	}
}

// WorkerPool processes jobs with a fixed number of workers. jobs is a
// buffered channel: senders don't wait until the buffer is full.
func WorkerPool(jobs []string, workers int, process func(string) string) []string {
	jobCh := make(chan string, len(jobs))
	resultCh := make(chan string, len(jobs))

	var wg sync.WaitGroup
	for range workers {
		wg.Go(func() {
			for job := range jobCh {
				resultCh <- process(job)
			}
		})
	}
	for _, j := range jobs {
		jobCh <- j
	}
	close(jobCh) // workers leave their range loop once the channel is drained
	wg.Wait()
	close(resultCh)

	var results []string
	for r := range resultCh {
		results = append(results, r)
	}
	slices.Sort(results) // workers finish in any order
	return results
}

func main() {
	hosts := []string{"web-01", "web-02", "db-01"}
	start := time.Now()
	results := CheckAll(hosts, func(h string) bool {
		time.Sleep(100 * time.Millisecond) // pretend to do network I/O
		return !strings.HasPrefix(h, "db")
	})
	// Sequentially this would take 3 x 100ms; concurrently it takes about 100ms.
	fmt.Printf("results %v, faster than sequential: %t\n", results, time.Since(start) < 300*time.Millisecond)

	var squares []int
	for v := range Square(Generate(4)) {
		squares = append(squares, v)
	}
	fmt.Println("squares:", squares)

	slow := make(chan string)
	go func() {
		time.Sleep(200 * time.Millisecond)
		slow <- "deployed"
	}()
	if _, err := WaitFor(slow, 50*time.Millisecond); err != nil {
		fmt.Println("error:", err)
	}

	fmt.Println(WorkerPool([]string{"b.log", "a.log", "c.log"}, 2, strings.ToUpper))
}
