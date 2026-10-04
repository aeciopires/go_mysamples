package main

import (
	"fmt"
	"testing"
)

func TestZeroValues(t *testing.T) {
	want := `int=0 float64=0 bool=false string=""`
	if got := ZeroValues(); got != want {
		t.Errorf("ZeroValues() = %s, want %s", got, want)
	}
}

func TestEnvironmentString(t *testing.T) {
	cases := map[Environment]string{Dev: "dev", Stg: "stg", Prd: "prd", Environment(7): "unknown(7)"}
	for env, want := range cases {
		if got := env.String(); got != want {
			t.Errorf("Environment(%d).String() = %q, want %q", int(env), got, want)
		}
	}
}

func TestParsePort(t *testing.T) {
	if port, err := ParsePort("443"); err != nil || port != 443 {
		t.Fatalf("ParsePort(\"443\") = %d, %v; want 443, nil", port, err)
	}
	for _, bad := range []string{"", "http", "0", "65536", "-1"} {
		if _, err := ParsePort(bad); err == nil {
			t.Errorf("ParsePort(%q) returned no error", bad)
		}
	}
}

func TestAverageCPU(t *testing.T) {
	if got := AverageCPU(1000, 4); got != 250 {
		t.Errorf("AverageCPU(1000, 4) = %v, want 250", got)
	}
	if got := AverageCPU(1000, 0); got != 0 {
		t.Errorf("AverageCPU(1000, 0) = %v, want 0", got)
	}
}

func ExampleEnvironment_String() {
	fmt.Println(Prd)
	// Output: prd
}

// Example_main runs the whole program; go test compares what it prints
// with the Output comment below.
func Example_main() {
	main()
	// Output:
	// cluster=learning (string)
	// replicas=3 (int), max=10
	// ratio=0.75 (float64), healthy=true (bool)
	// zero values: int=0 float64=0 bool=false string=""
	// environments: dev stg prd
	// port: 8080 err: <nil>
	// err: invalid port "http": strconv.Atoi: parsing "http": invalid syntax
	// average CPU: 333.3m
}
