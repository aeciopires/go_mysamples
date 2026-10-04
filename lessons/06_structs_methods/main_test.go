package main

import "testing"

func TestNewServer(t *testing.T) {
	s := NewServer("web", "10.0.0.1", 2)
	if s.Name != "web" || s.IP != "10.0.0.1" || s.CPUs != 2 || s.Tags == nil {
		t.Errorf("unexpected server: %+v", s)
	}
	if s.Status() != "web is stopped (restarts: 0)" {
		t.Errorf("Status() = %q", s.Status())
	}
}

func TestPointerReceivers(t *testing.T) {
	s := NewServer("web", "10.0.0.1", 2)
	s.Start()
	s.Restart()
	s.Restart()
	if got, want := s.Status(), "web is running (restarts: 2)"; got != want {
		t.Errorf("Status() = %q, want %q", got, want)
	}
}

func TestAddress(t *testing.T) {
	if got := NewServer("w", "10.0.0.1", 1).Address(80); got != "10.0.0.1:80" {
		t.Errorf("Address = %q", got)
	}
}

func TestValueVersusPointer(t *testing.T) {
	s := NewServer("web", "10.0.0.1", 2)
	ResizeCopy(*s, 8)
	if s.CPUs != 2 {
		t.Errorf("ResizeCopy changed the original: %d", s.CPUs)
	}
	ResizePointer(s, 8)
	if s.CPUs != 8 {
		t.Errorf("ResizePointer did not change the original: %d", s.CPUs)
	}
}

func TestEmbeddedPromotion(t *testing.T) {
	s := NewServer("web", "10.0.0.1", 2)
	s.Tags["Team"] = "platform"
	if s.Tag("Team") != "platform" || s.Tag("missing") != "" {
		t.Error("promoted Tag method returned an unexpected value")
	}
}

// Example_main runs the whole program; go test compares what it prints
// with the Output comment below.
func Example_main() {
	main()
	// Output:
	// 10.0.1.10:443
	// web-01 is stopped (restarts: 0)
	// web-01 is running (restarts: 1)
	// created: 2026-01-02 env: dev
	// after ResizeCopy: 2
	// after ResizePointer: 8
	// replicas: 5
	// {Metadata:{CreatedAt:0001-01-01 00:00:00 +0000 UTC Tags:map[]} Name:db-01 IP:10.0.2.20 CPUs:4 running:false restarts:0}
}
