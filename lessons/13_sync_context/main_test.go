package main

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"
)

func TestRequestCounterConcurrent(t *testing.T) {
	c := NewRequestCounter()
	var wg sync.WaitGroup
	for range 500 {
		wg.Go(func() { c.Inc("/") })
	}
	wg.Wait()
	if got := c.Get("/"); got != 500 {
		t.Errorf("Get(/) = %d, want 500", got)
	}
}

func TestCountConcurrently(t *testing.T) {
	if got := CountConcurrently(200); got != 200 {
		t.Errorf("got %d, want 200", got)
	}
}

func TestConfigOnce(t *testing.T) {
	cfg := &Config{}
	var wg sync.WaitGroup
	for range 10 {
		wg.Go(func() { _ = cfg.Value() })
	}
	wg.Wait()
	if cfg.loads != 1 || cfg.Value() != "loaded" {
		t.Errorf("loads = %d, value = %q", cfg.loads, cfg.Value())
	}
}

func TestDeployCompletes(t *testing.T) {
	done, err := Deploy(t.Context(), 3, time.Millisecond) // t.Context: Go 1.24+
	if err != nil || done != 3 {
		t.Errorf("got %d, %v", done, err)
	}
}

func TestDeployCanceled(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel() // already canceled before Deploy starts
	done, err := Deploy(ctx, 3, time.Second)
	if !errors.Is(err, context.Canceled) || done != 0 {
		t.Errorf("got %d, %v; want 0, context.Canceled", done, err)
	}
}

func TestDeployTimeout(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 20*time.Millisecond)
	defer cancel()
	if _, err := Deploy(ctx, 100, 10*time.Millisecond); !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("err = %v, want context.DeadlineExceeded", err)
	}
}

// Example_main runs the whole program; go test compares what it prints
// with the Output comment below.
func Example_main() {
	main()
	// Output:
	// /healthz requests: 100
	// atomic total: 1000
	// config loads: 1
	// finished all 5 steps: false
	// error: deploy interrupted: context deadline exceeded
}
