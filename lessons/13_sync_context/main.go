// Command sync_context shows how to share state safely (sync.Mutex,
// sync/atomic, sync.Once) and how to cancel work with context.Context.
//
//	go run ./13_sync_context
//	go test -race ./13_sync_context
//
// Official references:
//   - https://go.dev/tour/concurrency/9 (sync.Mutex)
//   - https://pkg.go.dev/sync and https://pkg.go.dev/sync/atomic
//   - https://pkg.go.dev/context
//   - https://go.dev/blog/context
//   - https://go.dev/doc/articles/race_detector
package main

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
	"time"
)

// RequestCounter counts requests per path. Maps are not safe for
// concurrent writes, so a Mutex guards it: only one goroutine at a time
// can hold the lock.
type RequestCounter struct {
	mu     sync.Mutex
	counts map[string]int
}

// NewRequestCounter returns an empty counter.
func NewRequestCounter() *RequestCounter {
	return &RequestCounter{counts: make(map[string]int)}
}

// Inc adds one to path. defer Unlock guarantees the lock is released.
func (c *RequestCounter) Inc(path string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.counts[path]++
}

// Get returns the count for path.
func (c *RequestCounter) Get(path string) int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.counts[path]
}

// CountConcurrently increments an atomic counter from n goroutines. For a
// single number, sync/atomic is simpler than a Mutex.
func CountConcurrently(n int) int64 {
	var total atomic.Int64
	var wg sync.WaitGroup
	for range n {
		wg.Go(func() { total.Add(1) })
	}
	wg.Wait()
	return total.Load()
}

// Config is loaded only once, however many goroutines ask for it.
type Config struct {
	once  sync.Once
	loads int
	value string
}

// Value runs the expensive load the first time only.
func (c *Config) Value() string {
	c.once.Do(func() {
		c.loads++
		c.value = "loaded"
	})
	return c.value
}

// Deploy simulates a slow operation that respects cancellation: it stops
// as soon as ctx is done (timeout or explicit cancel).
func Deploy(ctx context.Context, steps int, stepTime time.Duration) (completed int, err error) {
	for range steps {
		select {
		case <-ctx.Done():
			return completed, fmt.Errorf("deploy interrupted: %w", ctx.Err())
		case <-time.After(stepTime):
			completed++
		}
	}
	return completed, nil
}

func main() {
	counter := NewRequestCounter()
	var wg sync.WaitGroup
	for range 100 {
		wg.Go(func() { counter.Inc("/healthz") })
	}
	wg.Wait()
	fmt.Println("/healthz requests:", counter.Get("/healthz"))

	fmt.Println("atomic total:", CountConcurrently(1000))

	cfg := &Config{}
	for range 3 {
		cfg.Value()
	}
	fmt.Println("config loads:", cfg.loads)

	// WithTimeout cancels the context automatically after 120ms. Always
	// call cancel (here via defer) to release its resources.
	ctx, cancel := context.WithTimeout(context.Background(), 120*time.Millisecond)
	defer cancel()
	done, err := Deploy(ctx, 5, 50*time.Millisecond)
	fmt.Println("finished all 5 steps:", done == 5)
	if errors.Is(err, context.DeadlineExceeded) {
		fmt.Println("error:", err)
	}
}
