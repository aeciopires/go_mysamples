package main

import (
	"fmt"
	"os"
	"strings"
)

const tocMarker = "<!-- TOC -->"

// RenderTOC builds the list that goes between the TOC markers: one entry
// per #, ## and ### heading, indented two spaces per level below #.
func RenderTOC(headings []Heading) string {
	var b strings.Builder
	for _, h := range headings {
		if h.Level > 3 {
			continue
		}
		text := strings.NewReplacer("[", `\[`, "]", `\]`).Replace(h.Text)
		fmt.Fprintf(&b, "%s- [%s](#%s)\n", strings.Repeat("  ", h.Level-1), text, h.Anchor)
	}
	return b.String()
}

// FixTOC replaces the content between the first pair of TOC markers with
// a freshly rendered TOC. Content without markers is returned unchanged.
func FixTOC(content string) (string, error) {
	start := strings.Index(content, tocMarker)
	if start < 0 {
		return content, nil
	}
	afterStart := start + len(tocMarker)
	end := strings.Index(content[afterStart:], tocMarker)
	if end < 0 {
		return "", fmt.Errorf("unbalanced %s markers", tocMarker)
	}
	end += afterStart
	doc, err := Parse(strings.NewReader(content))
	if err != nil {
		return "", err
	}
	return content[:afterStart] + "\n\n" + RenderTOC(doc.Headings) + "\n" + content[end:], nil
}

// FixTOCFile rewrites path's TOC in place.
func FixTOCFile(path string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	fixed, err := FixTOC(string(data))
	if err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	return os.WriteFile(path, []byte(fixed), 0o644) //nolint:gosec // Markdown files are world-readable
}
