package main

import (
	"errors"
	"testing"
)

// fakeNotifier is a test double: because Broadcast depends on the
// Notifier interface, tests don't need Slack or an e-mail server.
type fakeNotifier struct {
	err      error
	messages []string
}

func (f *fakeNotifier) Notify(message string) error {
	f.messages = append(f.messages, message)
	return f.err
}

// Compile-time checks that the types satisfy the interface.
var (
	_ Notifier = (*SlackNotifier)(nil)
	_ Notifier = (*EmailNotifier)(nil)
)

func TestBroadcast(t *testing.T) {
	ok := &fakeNotifier{}
	bad := &fakeNotifier{err: errors.New("boom")}
	if failed := Broadcast([]Notifier{ok, bad, ok}, "hi"); failed != 1 {
		t.Errorf("failed = %d, want 1", failed)
	}
	if len(ok.messages) != 2 || ok.messages[0] != "hi" {
		t.Errorf("messages = %v", ok.messages)
	}
}

func TestRealNotifiers(t *testing.T) {
	s := &SlackNotifier{Channel: "ops"}
	if err := s.Notify("up"); err != nil || s.sent[0] != "#ops: up" {
		t.Errorf("slack: %v %v", err, s.sent)
	}
	if err := (&EmailNotifier{To: "bad"}).Notify("x"); err == nil {
		t.Error("expected an error for an invalid address")
	}
	e := &EmailNotifier{To: "a@b.c"}
	if err := e.Notify("x"); err != nil || len(e.sent) != 1 {
		t.Errorf("email: %v %v", err, e.sent)
	}
}

func TestDescribe(t *testing.T) {
	tests := []struct {
		in   any
		want string
	}{
		{nil, "nil"}, {7, "int 7"}, {"a", `string "a"`},
		{Critical, "stringer CRITICAL"}, {1.5, "other float64"},
	}
	for _, tt := range tests {
		if got := Describe(tt.in); got != tt.want {
			t.Errorf("Describe(%v) = %q, want %q", tt.in, got, tt.want)
		}
	}
}

func TestChannelOf(t *testing.T) {
	if ch, ok := ChannelOf(&SlackNotifier{Channel: "x"}); !ok || ch != "x" {
		t.Errorf("got %q %v", ch, ok)
	}
	if _, ok := ChannelOf(&fakeNotifier{}); ok {
		t.Error("fakeNotifier is not a *SlackNotifier")
	}
}

// Example_main runs the whole program; go test compares what it prints
// with the Output comment below.
func Example_main() {
	main()
	// Output:
	// failed: 1
	// [#alerts: disk usage at 91%] [oncall@example.com: disk usage at 91%]
	// severity: CRITICAL
	// int 42
	// string "pod"
	// stringer WARNING
	// other float64
	// nil
	// slack channel: alerts
	// email is slack? false
}
