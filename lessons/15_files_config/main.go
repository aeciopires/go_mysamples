// Command files_config reads a YAML configuration file, applies defaults,
// validates it, prints it as JSON, writes a file atomically and walks a
// directory tree looking for large files - everyday tasks in automation.
//
//	go run ./15_files_config 15_files_config/testdata/app.yaml
//	go run ./15_files_config -scan /var/log -min-size 10485760
//
// Official references:
//   - https://pkg.go.dev/os#ReadFile, https://pkg.go.dev/os#CreateTemp, https://pkg.go.dev/os#Rename
//   - https://pkg.go.dev/path/filepath#WalkDir
//   - https://pkg.go.dev/encoding/json
//   - https://go.dev/blog/json
//   - https://pkg.go.dev/go.yaml.in/yaml/v3 and https://github.com/yaml/go-yaml
package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"

	"go.yaml.in/yaml/v3"
)

// Config mirrors the YAML file. Struct tags tell each encoder which key
// to use; `omitempty` drops empty values from the JSON output.
type Config struct {
	Name        string            `yaml:"name" json:"name"`
	Environment string            `yaml:"environment" json:"environment"`
	Replicas    int               `yaml:"replicas" json:"replicas"`
	Ports       []int             `yaml:"ports" json:"ports,omitempty"`
	Tags        map[string]string `yaml:"tags" json:"tags,omitempty"`
}

// LoadConfig reads and decodes a YAML file, then applies defaults and
// validates it.
func LoadConfig(path string) (Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Config{}, fmt.Errorf("load config: %w", err)
	}
	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return Config{}, fmt.Errorf("parse %s: %w", path, err)
	}
	if cfg.Environment == "" {
		cfg.Environment = "dev"
	}
	if cfg.Replicas == 0 {
		cfg.Replicas = 1
	}
	if cfg.Name == "" {
		return Config{}, errors.New("config: name is required")
	}
	if !slices.Contains([]string{"dev", "stg", "prd"}, cfg.Environment) {
		return Config{}, fmt.Errorf("config: invalid environment %q", cfg.Environment)
	}
	return cfg, nil
}

// ToJSON encodes the config as indented JSON.
func ToJSON(cfg Config) (string, error) {
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return "", err
	}
	return string(data), nil
}

// WriteFileAtomic writes to a temporary file in the same directory and
// renames it over the target, so readers never see a half-written file.
func WriteFileAtomic(path string, data []byte, perm fs.FileMode) error {
	tmp, err := os.CreateTemp(filepath.Dir(path), ".tmp-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name()) // no-op after a successful rename

	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close() // the write error is the one worth returning
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Chmod(tmp.Name(), perm); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}

// FindLargeFiles walks root and returns the files with at least minSize
// bytes, relative to root and sorted. Unreadable directories are skipped.
func FindLargeFiles(root string, minSize int64) ([]string, error) {
	var found []string
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			if d != nil && d.IsDir() && path != root {
				return fs.SkipDir // e.g. permission denied: keep walking elsewhere
			}
			return err
		}
		if d.IsDir() {
			return nil
		}
		info, err := d.Info()
		if err != nil {
			return nil // the file disappeared while walking
		}
		if info.Size() >= minSize {
			rel, _ := filepath.Rel(root, path)
			found = append(found, rel)
		}
		return nil
	})
	slices.Sort(found)
	return found, err
}

func run(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("files_config", flag.ContinueOnError)
	fs.SetOutput(stderr)
	scan := fs.String("scan", "", "directory to scan for large files")
	minSize := fs.Int64("min-size", 1<<20, "minimum file size in bytes for -scan")
	if err := fs.Parse(args); err != nil {
		return 2
	}

	if *scan != "" {
		files, err := FindLargeFiles(*scan, *minSize)
		if err != nil {
			fmt.Fprintln(stderr, "error:", err)
			return 1
		}
		for _, f := range files {
			fmt.Fprintln(stdout, f)
		}
		return 0
	}

	if fs.NArg() != 1 {
		fmt.Fprintln(stderr, "usage: files_config CONFIG.yaml | -scan DIR [-min-size BYTES]")
		return 2
	}
	cfg, err := LoadConfig(fs.Arg(0))
	if err != nil {
		fmt.Fprintln(stderr, "error:", err)
		return 1
	}
	out, err := ToJSON(cfg)
	if err != nil {
		fmt.Fprintln(stderr, "error:", err)
		return 1
	}
	fmt.Fprintln(stdout, out)
	return 0
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}
