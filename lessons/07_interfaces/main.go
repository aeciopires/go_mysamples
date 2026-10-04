// Command interfaces shows interfaces, implicit implementation, type
// assertions, type switches and the fmt.Stringer interface.
//
//	go run ./07_interfaces
//
// Official references:
//   - https://go.dev/tour/methods/9 to /methods/18
//   - https://go.dev/doc/effective_go#interfaces
//   - https://go.dev/ref/spec#Type_assertions
//   - https://go.dev/ref/spec#Type_switches
package main

import (
	"fmt"
	"strings"
)

// Notifier is an interface: a set of method signatures. Any type with a
// Notify(string) error method satisfies it - there is no "implements"
// keyword.
type Notifier interface {
	Notify(message string) error
}

// SlackNotifier pretends to post to a Slack channel.
type SlackNotifier struct {
	Channel string
	sent    []string
}

// Notify satisfies Notifier.
func (s *SlackNotifier) Notify(message string) error {
	s.sent = append(s.sent, "#"+s.Channel+": "+message)
	return nil
}

// EmailNotifier pretends to send an e-mail.
type EmailNotifier struct {
	To   string
	sent []string
}

// Notify satisfies Notifier.
func (e *EmailNotifier) Notify(message string) error {
	if !strings.Contains(e.To, "@") {
		return fmt.Errorf("invalid e-mail address %q", e.To)
	}
	e.sent = append(e.sent, e.To+": "+message)
	return nil
}

// Broadcast depends only on the interface, so it works with any notifier,
// including fakes in tests. It returns how many notifications failed.
func Broadcast(notifiers []Notifier, message string) (failed int) {
	for _, n := range notifiers {
		if err := n.Notify(message); err != nil {
			failed++
		}
	}
	return failed
}

// Severity implements fmt.Stringer (String() string), so fmt.Println
// prints its name.
type Severity int

// Severity levels.
const (
	Info Severity = iota
	Warning
	Critical
)

func (s Severity) String() string {
	return [...]string{"INFO", "WARNING", "CRITICAL"}[s]
}

// Describe uses a type switch to act differently for each concrete type
// stored in an empty interface (any).
func Describe(value any) string {
	switch v := value.(type) {
	case nil:
		return "nil"
	case int:
		return fmt.Sprintf("int %d", v)
	case string:
		return fmt.Sprintf("string %q", v)
	case fmt.Stringer: // any type with a String() method
		return "stringer " + v.String()
	default:
		return fmt.Sprintf("other %T", v)
	}
}

// ChannelOf uses a type assertion with "comma ok" to get the concrete
// type back from an interface value without panicking.
func ChannelOf(n Notifier) (string, bool) {
	slack, ok := n.(*SlackNotifier)
	if !ok {
		return "", false
	}
	return slack.Channel, true
}

func main() {
	slack := &SlackNotifier{Channel: "alerts"}
	email := &EmailNotifier{To: "oncall@example.com"}
	broken := &EmailNotifier{To: "nobody"}

	failed := Broadcast([]Notifier{slack, email, broken}, "disk usage at 91%")
	fmt.Println("failed:", failed)
	fmt.Println(slack.sent, email.sent)

	fmt.Println("severity:", Critical)
	for _, v := range []any{42, "pod", Warning, 3.14, nil} {
		fmt.Println(Describe(v))
	}

	if ch, ok := ChannelOf(slack); ok {
		fmt.Println("slack channel:", ch)
	}
	_, ok := ChannelOf(email)
	fmt.Println("email is slack?", ok)
}
