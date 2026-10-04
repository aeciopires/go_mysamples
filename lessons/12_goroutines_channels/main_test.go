package main

import (
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestCheckAll(t *testing.T) {
	var calls atomic.Int32
	got := CheckAll([]string{"a", "bad", "c"}, func(h string) bool {
		calls.Add(1)
		return h != "bad"
	})
	if !slices.Equal(got, []bool{true, false, true}) || calls.Load() != 3 {
		t.Errorf("got %v after %d calls", got, calls.Load())
	}
}

func TestPipeline(t *testing.T) {
	var got []int
	for v := range Square(Generate(3)) {
		got = append(got, v)
	}
	if !slices.Equal(got, []int{1, 4, 9}) {
		t.Errorf("got %v", got)
	}
}

func TestWaitFor(t *testing.T) {
	ready := make(chan string, 1) // buffered: the send below doesn't block
	ready <- "ok"
	if v, err := WaitFor(ready, time.Second); err != nil || v != "ok" {
		t.Errorf("got %q, %v", v, err)
	}
	never := make(chan string)
	if _, err := WaitFor(never, 10*time.Millisecond); err == nil {
		t.Error("expected a timeout error")
	}
}

func TestWorkerPool(t *testing.T) {
	got := WorkerPool([]string{"b", "a", "c"}, 3, strings.ToUpper)
	if !slices.Equal(got, []string{"A", "B", "C"}) {
		t.Errorf("got %v", got)
	}
}

// Example_main runs the whole program; go test compares what it prints
// with the Output comment below.
func Example_main() {
	main()
	// Output:
	// results [true true false], faster than sequential: true
	// squares: [1 4 9 16]
	// error: timed out after 50ms
	// [A.LOG B.LOG C.LOG]
}
