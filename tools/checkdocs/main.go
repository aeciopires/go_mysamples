// Command checkdocs validates the repository's Markdown files against the
// conventions in CLAUDE.md (section "Markdown"):
//
//   - a file with more than 3 "##" sections has a TOC between
//     <!-- TOC --> markers, and every TOC entry points to an existing
//     heading, and every ##/### heading is listed in the TOC;
//   - every relative link points to an existing file and, when it has an
//     #anchor, to an existing heading in that file;
//   - every lesson README (lessons/NN_topic/README.md) has the mandatory
//     sections, in order.
//
// Usage (from the repository root):
//
//	cd tools && go run ./checkdocs -root ..
//
// Anchors follow GitHub's rule: lower case; drop everything except
// letters, digits, spaces, "-" and "_"; spaces become "-"; repeated
// headings get "-1", "-2", ... suffixes.
package main

import (
	"bufio"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"unicode"
)

// LessonSections are the mandatory "##" sections of a lesson README, in
// order. Other sections may appear between them.
var LessonSections = []string{
	"Visão geral",
	"O que você vai aprender",
	"Analogia",
	"Conceitos",
	"Código",
	"Executar",
	"Testes",
	"Exercícios",
	"Erros comuns",
	"Referências",
}

// skipDirs are never scanned: legacy code, dependencies and tool output.
var skipDirs = []string{".git", "src", "node_modules", "vendor", "bin", ".venv"}

var (
	headingRe = regexp.MustCompile(`^(#{1,6})\s+(.+?)\s*#*\s*$`)
	linkRe    = regexp.MustCompile(`\[(?:\\.|[^\]\\])*\]\(([^)\s]+)(?:\s+"[^"]*")?\)`)
	lessonRe  = regexp.MustCompile(`^lessons/\d{2}_[a-z0-9_]+/README\.md$`)
	mdLinkRe  = regexp.MustCompile(`\[([^\]]*)\]\([^)]*\)`)
	codeRe    = regexp.MustCompile("`[^`]*`")
)

// Heading is a Markdown heading with its level and GitHub anchor.
type Heading struct {
	Level  int
	Text   string
	Anchor string
}

// Doc is a parsed Markdown file.
type Doc struct {
	Headings []Heading
	TOC      []string // anchors linked inside the TOC block
	HasTOC   bool
	Links    []string // every link target outside the TOC block
}

// Slug converts heading text into a GitHub anchor (without duplicates
// handling, which Parse does).
func Slug(text string) string {
	// Inline code and links keep only their text.
	text = mdLinkRe.ReplaceAllString(text, "$1")
	var b strings.Builder
	for _, r := range strings.ToLower(text) {
		switch {
		case unicode.IsLetter(r) || unicode.IsDigit(r) || r == '-' || r == '_':
			b.WriteRune(r)
		case r == ' ':
			b.WriteRune('-')
		}
	}
	return b.String()
}

// Parse reads Markdown, ignoring fenced code blocks.
func Parse(r io.Reader) (Doc, error) {
	var doc Doc
	seen := map[string]int{}
	inFence, inTOC, tocMarkers := false, false, 0
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 1024*1024), 1024*1024)
	for scanner.Scan() {
		line := scanner.Text()
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "```") || strings.HasPrefix(trimmed, "~~~") {
			inFence = !inFence
			continue
		}
		if inFence {
			continue
		}
		if trimmed == "<!-- TOC -->" {
			tocMarkers++
			inTOC = tocMarkers%2 == 1
			doc.HasTOC = true
			continue
		}
		if m := headingRe.FindStringSubmatch(line); m != nil {
			base := Slug(m[2])
			anchor := base
			if n := seen[base]; n > 0 {
				anchor = fmt.Sprintf("%s-%d", base, n)
			}
			seen[base]++
			doc.Headings = append(doc.Headings, Heading{Level: len(m[1]), Text: m[2], Anchor: anchor})
			continue
		}
		for _, m := range linkRe.FindAllStringSubmatch(stripInlineCode(line), -1) {
			if inTOC {
				if anchor, ok := strings.CutPrefix(m[1], "#"); ok {
					doc.TOC = append(doc.TOC, anchor)
				}
				continue
			}
			doc.Links = append(doc.Links, m[1])
		}
	}
	if tocMarkers%2 != 0 {
		return doc, fmt.Errorf("unbalanced <!-- TOC --> markers")
	}
	return doc, scanner.Err()
}

// stripInlineCode removes `code spans`, whose content is not a link.
func stripInlineCode(line string) string {
	return codeRe.ReplaceAllString(line, "")
}

func (d Doc) hasAnchor(anchor string) bool {
	return slices.ContainsFunc(d.Headings, func(h Heading) bool { return h.Anchor == anchor })
}

// Checker validates every Markdown file under Root.
type Checker struct {
	Root string
	docs map[string]Doc // relative path -> parsed doc
}

// Load parses every Markdown file under Root.
func (c *Checker) Load() error {
	c.docs = map[string]Doc{}
	// os.Root (Go 1.24+) keeps every open inside Root, even through symlinks.
	root, err := os.OpenRoot(c.Root)
	if err != nil {
		return err
	}
	defer root.Close()
	return filepath.WalkDir(c.Root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if path != c.Root && slices.Contains(skipDirs, d.Name()) {
				return fs.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(d.Name(), ".md") {
			return nil
		}
		rel, _ := filepath.Rel(c.Root, path)
		f, err := root.Open(rel)
		if err != nil {
			return err
		}
		defer f.Close()
		doc, err := Parse(f)
		rel = filepath.ToSlash(rel)
		if err != nil {
			return fmt.Errorf("%s: %w", rel, err)
		}
		c.docs[rel] = doc
		return nil
	})
}

// Check returns every problem found, sorted.
func (c *Checker) Check() []string {
	var problems []string
	report := func(file, format string, args ...any) {
		problems = append(problems, file+": "+fmt.Sprintf(format, args...))
	}
	for file, doc := range c.docs {
		c.checkTOC(file, doc, report)
		c.checkLinks(file, doc, report)
		if lessonRe.MatchString(file) {
			checkLessonSections(file, doc, report)
		}
	}
	slices.Sort(problems)
	return problems
}

func (c *Checker) checkTOC(file string, doc Doc, report func(string, string, ...any)) {
	sections := 0
	for _, h := range doc.Headings {
		if h.Level == 2 {
			sections++
		}
	}
	if sections > 3 && !doc.HasTOC {
		report(file, "has %d sections but no <!-- TOC --> block", sections)
	}
	if !doc.HasTOC {
		return
	}
	for _, anchor := range doc.TOC {
		if !doc.hasAnchor(anchor) {
			report(file, "TOC entry #%s matches no heading", anchor)
		}
	}
	for _, h := range doc.Headings {
		if (h.Level == 2 || h.Level == 3) && !slices.Contains(doc.TOC, h.Anchor) {
			report(file, "heading %q (#%s) is missing from the TOC", h.Text, h.Anchor)
		}
	}
}

func (c *Checker) checkLinks(file string, doc Doc, report func(string, string, ...any)) {
	for _, link := range doc.Links {
		if strings.Contains(link, "://") || strings.HasPrefix(link, "mailto:") {
			continue // external links are checked by hand, not offline
		}
		target, anchor, _ := strings.Cut(link, "#")
		targetFile := file
		if target != "" {
			targetFile = filepath.ToSlash(filepath.Join(filepath.Dir(file), target))
			if _, err := os.Stat(filepath.Join(c.Root, targetFile)); err != nil {
				report(file, "link %q: %s does not exist", link, targetFile)
				continue
			}
		}
		if anchor == "" {
			continue
		}
		targetDoc, ok := c.docs[targetFile]
		if !ok {
			continue // anchors into non-Markdown files (e.g. #L10) are not checked
		}
		if !targetDoc.hasAnchor(anchor) {
			report(file, "link %q: no heading #%s in %s", link, anchor, targetFile)
		}
	}
}

func checkLessonSections(file string, doc Doc, report func(string, string, ...any)) {
	var found []string
	for _, h := range doc.Headings {
		if h.Level == 2 && slices.Contains(LessonSections, h.Text) {
			found = append(found, h.Text)
		}
	}
	next := 0
	for _, s := range found {
		if next < len(LessonSections) && s == LessonSections[next] {
			next++
		}
	}
	if next != len(LessonSections) || len(found) != len(LessonSections) {
		report(file, "lesson sections must be, in order: %s (found: %s)",
			strings.Join(LessonSections, " | "), strings.Join(found, " | "))
	}
}

func run(args []string, stdout, stderr io.Writer) int {
	fset := flag.NewFlagSet("checkdocs", flag.ContinueOnError)
	fset.SetOutput(stderr)
	root := fset.String("root", ".", "repository root")
	fixTOC := fset.Bool("fix-toc", false, "rewrite the TOC block of the given Markdown files, then exit")
	if err := fset.Parse(args); err != nil {
		return 2
	}
	if *fixTOC {
		for _, path := range fset.Args() {
			if err := FixTOCFile(path); err != nil {
				fmt.Fprintln(stderr, "error:", err)
				return 1
			}
			fmt.Fprintln(stdout, "TOC updated:", path)
		}
		return 0
	}
	c := &Checker{Root: *root}
	if err := c.Load(); err != nil {
		fmt.Fprintln(stderr, "error:", err)
		return 2
	}
	problems := c.Check()
	for _, p := range problems {
		fmt.Fprintln(stdout, p)
	}
	if len(problems) > 0 {
		fmt.Fprintf(stderr, "%d problem(s) in %d Markdown file(s)\n", len(problems), len(c.docs))
		return 1
	}
	fmt.Fprintf(stdout, "OK: %d Markdown file(s) checked\n", len(c.docs))
	return 0
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}
