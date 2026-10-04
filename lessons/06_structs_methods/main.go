// Command structs_methods shows structs, methods, pointers, value vs
// pointer receivers, constructors and embedding.
//
//	go run ./06_structs_methods
//
// Official references:
//   - https://go.dev/tour/moretypes/1 (pointers) to /moretypes/5 (structs)
//   - https://go.dev/tour/methods/1 to /methods/8
//   - https://go.dev/doc/effective_go#embedding
//   - https://go.dev/doc/faq#methods_on_values_or_pointers
package main

import (
	"fmt"
	"time"
)

// Metadata is embedded in Server below: its fields and methods are
// "promoted" and can be used as if they belonged to Server.
type Metadata struct {
	CreatedAt time.Time
	Tags      map[string]string
}

// Tag returns a tag value, or "" when it doesn't exist.
func (m Metadata) Tag(key string) string {
	return m.Tags[key]
}

// Server groups related data. Fields starting with an upper-case letter
// are exported (visible to other packages); lower-case ones are not.
type Server struct {
	Metadata // embedded struct (no field name)

	Name     string
	IP       string
	CPUs     int
	running  bool
	restarts int
}

// NewServer is a constructor by convention: Go has no special constructor
// syntax, just a function that returns a ready-to-use value.
func NewServer(name, ip string, cpus int) *Server {
	return &Server{
		Metadata: Metadata{CreatedAt: time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC), Tags: map[string]string{}},
		Name:     name,
		IP:       ip,
		CPUs:     cpus,
	}
}

// Address has a value receiver: it gets a copy and only reads it.
func (s Server) Address(port int) string {
	return fmt.Sprintf("%s:%d", s.IP, port)
}

// Start has a pointer receiver (*Server): it changes the original value.
func (s *Server) Start() {
	s.running = true
}

// Restart also needs a pointer receiver because it changes fields.
func (s *Server) Restart() {
	s.running = true
	s.restarts++
}

// Status returns a summary of the private fields.
func (s *Server) Status() string {
	state := "stopped"
	if s.running {
		state = "running"
	}
	return fmt.Sprintf("%s is %s (restarts: %d)", s.Name, state, s.restarts)
}

// ResizeCopy receives a Server by value: the change is lost when the
// function returns.
func ResizeCopy(s Server, cpus int) {
	s.CPUs = cpus
}

// ResizePointer receives a pointer: the change is visible to the caller.
func ResizePointer(s *Server, cpus int) {
	s.CPUs = cpus
}

func main() {
	web := NewServer("web-01", "10.0.1.10", 2)
	web.Tags["Environment"] = "dev"

	fmt.Println(web.Address(443))
	fmt.Println(web.Status())
	web.Start()
	web.Restart()
	fmt.Println(web.Status())

	// Promoted field and method from the embedded Metadata.
	fmt.Println("created:", web.CreatedAt.Format(time.DateOnly), "env:", web.Tag("Environment"))

	ResizeCopy(*web, 8)
	fmt.Println("after ResizeCopy:", web.CPUs)
	ResizePointer(web, 8)
	fmt.Println("after ResizePointer:", web.CPUs)

	// & takes the address of a value; * follows a pointer to its value.
	replicas := 3
	p := &replicas
	*p = 5
	fmt.Println("replicas:", replicas)

	// %+v prints field names, handy for debugging.
	db := Server{Name: "db-01", IP: "10.0.2.20", CPUs: 4}
	fmt.Printf("%+v\n", db)
}
