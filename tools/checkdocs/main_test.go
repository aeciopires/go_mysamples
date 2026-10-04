package main

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestSlug(t *testing.T) {
	tests := map[string]string{
		"1. Sistemas operacionais suportados": "1-sistemas-operacionais-suportados",
		"Visão geral":                         "visão-geral",
		"Go no dia a dia (DevOps/Cloud)":      "go-no-dia-a-dia-devopscloud",
		"`go test` e cobertura":               "go-test-e-cobertura",
		"Link [aqui](x.md)":                   "link-aqui",
		"3.1 - Ubuntu":                        "31---ubuntu",
	}
	for in, want := range tests {
		if got := Slug(in); got != want {
			t.Errorf("Slug(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestParse(t *testing.T) {
	md := "<!-- TOC -->\n- [A](#a)\n- [A again](#a-1)\n<!-- TOC -->\n\n# Title\n## A\n## A\n" +
		"```bash\n## not a heading [x](nope.md)\n```\n" +
		"See [b](other.md#b) and `[code](ignored.md)` and [site](https://go.dev).\n"
	doc, err := Parse(strings.NewReader(md))
	if err != nil {
		t.Fatal(err)
	}
	var anchors []string
	for _, h := range doc.Headings {
		anchors = append(anchors, h.Anchor)
	}
	if !slices.Equal(anchors, []string{"title", "a", "a-1"}) {
		t.Errorf("anchors = %v", anchors)
	}
	if !slices.Equal(doc.TOC, []string{"a", "a-1"}) || !doc.HasTOC {
		t.Errorf("TOC = %v", doc.TOC)
	}
	if !slices.Equal(doc.Links, []string{"other.md#b", "https://go.dev"}) {
		t.Errorf("links = %v", doc.Links)
	}
	if _, err := Parse(strings.NewReader("<!-- TOC -->\n")); err == nil {
		t.Error("expected an error for unbalanced TOC markers")
	}
}

// writeTree creates files from a map of relative path -> content.
func writeTree(t *testing.T, files map[string]string) string {
	t.Helper()
	root := t.TempDir()
	for name, content := range files {
		path := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

func lessonREADME(sections []string) string {
	var b strings.Builder
	b.WriteString("<!-- TOC -->\n")
	for _, s := range sections {
		b.WriteString("- [" + s + "](#" + Slug(s) + ")\n")
	}
	b.WriteString("<!-- TOC -->\n\n# Lesson\n")
	for _, s := range sections {
		b.WriteString("## " + s + "\n\ntext\n")
	}
	return b.String()
}

func TestCheckValidTree(t *testing.T) {
	root := writeTree(t, map[string]string{
		"README.md":                     "# R\n## Um\nSee [doc](docs/A.md#dois) and [code](lessons/01_x/main.go#L3).\n",
		"docs/A.md":                     "# A\n## Dois\n[back](../README.md)\n",
		"lessons/01_x/README.md":        lessonREADME(LessonSections),
		"lessons/01_x/main.go":          "package main\n",
		"src/legacy/README.md":          "[broken](nope.md)\n", // skipped directory
		"lessons/01_x/testdata/note.md": "# n\n",
	})
	c := &Checker{Root: root}
	if err := c.Load(); err != nil {
		t.Fatal(err)
	}
	if problems := c.Check(); len(problems) != 0 {
		t.Errorf("unexpected problems:\n%s", strings.Join(problems, "\n"))
	}
}

func TestCheckFindsProblems(t *testing.T) {
	wrongOrder := slices.Clone(LessonSections)
	wrongOrder[0], wrongOrder[1] = wrongOrder[1], wrongOrder[0]
	root := writeTree(t, map[string]string{
		"README.md": "<!-- TOC -->\n- [Gone](#gone)\n<!-- TOC -->\n# R\n## Listed\n" +
			"[missing file](docs/none.md) [bad anchor](docs/A.md#nope) [self](#nope2)\n",
		"docs/A.md":              "# A\n## a\n## b\n## c\n## d\n",
		"lessons/02_y/README.md": lessonREADME(wrongOrder),
	})
	c := &Checker{Root: root}
	if err := c.Load(); err != nil {
		t.Fatal(err)
	}
	got := strings.Join(c.Check(), "\n")
	for _, want := range []string{
		"README.md: TOC entry #gone matches no heading",
		`README.md: heading "Listed" (#listed) is missing from the TOC`,
		"docs/none.md does not exist",
		"no heading #nope in docs/A.md",
		"no heading #nope2 in README.md",
		"docs/A.md: has 4 sections but no <!-- TOC --> block",
		"lessons/02_y/README.md: lesson sections must be, in order",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("missing problem %q in:\n%s", want, got)
		}
	}
}

func TestRun(t *testing.T) {
	good := writeTree(t, map[string]string{"README.md": "# ok\n"})
	bad := writeTree(t, map[string]string{"README.md": "[x](missing.md)\n"})
	unbalanced := writeTree(t, map[string]string{"README.md": "<!-- TOC -->\n"})
	var out, errOut strings.Builder
	if code := run([]string{"-root", good}, &out, &errOut); code != 0 || !strings.Contains(out.String(), "OK: 1") {
		t.Errorf("good: %d %q", code, out.String())
	}
	if code := run([]string{"-root", bad}, &out, &errOut); code != 1 {
		t.Errorf("bad: %d", code)
	}
	if code := run([]string{"-root", unbalanced}, &out, &errOut); code != 2 {
		t.Errorf("unbalanced: %d", code)
	}
	if code := run([]string{"-root", filepath.Join(good, "missing")}, &out, &errOut); code != 2 {
		t.Errorf("missing root: %d", code)
	}
	if code := run([]string{"-x"}, &out, &errOut); code != 2 {
		t.Errorf("bad flag: %d", code)
	}
}

func TestFixTOC(t *testing.T) {
	in := "<!-- TOC -->\n- [old](#old)\n<!-- TOC -->\n\n# Título\n## [1.0] Seção\n### Sub\n#### Deep\n## Seção\n"
	got, err := FixTOC(in)
	if err != nil {
		t.Fatal(err)
	}
	want := "<!-- TOC -->\n\n- [Título](#título)\n  - [\\[1.0\\] Seção](#10-seção)\n    - [Sub](#sub)\n  - [Seção](#seção)\n\n<!-- TOC -->\n\n# Título\n"
	if !strings.HasPrefix(got, want) {
		t.Errorf("got:\n%s\nwant prefix:\n%s", got, want)
	}
	doc, _ := Parse(strings.NewReader(got))
	if len(doc.TOC) != 4 {
		t.Errorf("TOC anchors = %v", doc.TOC)
	}
	if same, _ := FixTOC("# no markers\n"); same != "# no markers\n" {
		t.Error("content without markers must not change")
	}
	if _, err := FixTOC("<!-- TOC -->\n# x\n"); err == nil {
		t.Error("expected an error for unbalanced markers")
	}
}

func TestFixTOCFileAndFlag(t *testing.T) {
	root := writeTree(t, map[string]string{"a.md": "<!-- TOC -->\n<!-- TOC -->\n# A\n## B\n"})
	path := filepath.Join(root, "a.md")
	var out, errOut strings.Builder
	if code := run([]string{"-fix-toc", path}, &out, &errOut); code != 0 {
		t.Fatalf("code %d: %s", code, errOut.String())
	}
	data, _ := os.ReadFile(path)
	if !strings.Contains(string(data), "  - [B](#b)") {
		t.Errorf("TOC not written:\n%s", data)
	}
	if code := run([]string{"-fix-toc", filepath.Join(root, "missing.md")}, &out, &errOut); code != 1 {
		t.Errorf("missing file: code %d", code)
	}
	bad := writeTree(t, map[string]string{"b.md": "<!-- TOC -->\n"})
	if err := FixTOCFile(filepath.Join(bad, "b.md")); err == nil {
		t.Error("expected an error for unbalanced markers")
	}
}
