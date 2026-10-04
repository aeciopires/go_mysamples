// Command build_distribute prints build information: a version injected
// at build time with -ldflags "-X", plus what the Go toolchain embeds in
// every binary (Go version, VCS revision, GOOS/GOARCH). It is the binary
// built by this lesson's Makefile targets and Dockerfile.
//
//	go run ./22_build_distribute
//	go build -ldflags "-X main.version=1.2.3" -o ../bin/build_distribute ./22_build_distribute && ../bin/build_distribute
//	GOOS=darwin GOARCH=arm64 go build -o ../bin/build_distribute-darwin-arm64 ./22_build_distribute
//	go version -m ../bin/build_distribute
//
// Official references:
//   - https://pkg.go.dev/cmd/go#hdr-Compile_packages_and_dependencies (go build)
//   - https://pkg.go.dev/cmd/link (-X importpath.name=value, -s, -w)
//   - https://pkg.go.dev/runtime/debug#ReadBuildInfo
//   - https://go.dev/doc/install/source#environment (GOOS and GOARCH values)
//   - https://hub.docker.com/_/golang
//   - https://github.com/GoogleContainerTools/distroless
package main

import (
	"fmt"
	"io"
	"os"
	"runtime"
	"runtime/debug"
)

// version is overwritten at link time: -ldflags "-X main.version=1.2.3".
// It must be a package-level string variable (not a constant).
var version = "dev"

// Info is the build information the program reports.
type Info struct {
	Version   string
	GoVersion string
	OS        string
	Arch      string
	Revision  string
	Modified  bool
}

// ReadInfo combines the injected version with debug.ReadBuildInfo. The
// vcs.* settings are only present when building inside a VCS checkout
// (go build stamps them by default; -buildvcs=false turns it off).
func ReadInfo(read func() (*debug.BuildInfo, bool)) Info {
	info := Info{Version: version, GoVersion: runtime.Version(), OS: runtime.GOOS, Arch: runtime.GOARCH, Revision: "unknown"}
	bi, ok := read()
	if !ok {
		return info
	}
	for _, s := range bi.Settings {
		switch s.Key {
		case "vcs.revision":
			info.Revision = s.Value
		case "vcs.modified":
			info.Modified = s.Value == "true"
		}
	}
	return info
}

// Print writes the information in a "key: value" format.
func Print(w io.Writer, info Info) {
	fmt.Fprintf(w, "version:    %s\n", info.Version)
	fmt.Fprintf(w, "go:         %s\n", info.GoVersion)
	fmt.Fprintf(w, "platform:   %s/%s\n", info.OS, info.Arch)
	fmt.Fprintf(w, "revision:   %s (modified: %t)\n", info.Revision, info.Modified)
}

func main() {
	Print(os.Stdout, ReadInfo(debug.ReadBuildInfo))
}
