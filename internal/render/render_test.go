package render

import (
	"errors"
	"os"
	"regexp"
	"strings"
	"testing"

	"github.com/muesli/termenv"
	"golang.org/x/term"
)

var (
	sgrBold          = regexp.MustCompile("\x1b\\[(?:\\d+;)*1(?:;\\d+)*m")
	sgrItalic        = regexp.MustCompile("\x1b\\[(?:\\d+;)*3(?:;\\d+)*m")
	sgrStrikethrough = regexp.MustCompile("\x1b\\[(?:\\d+;)*9(?:;\\d+)*m")
	sgrSequence      = regexp.MustCompile("\x1b\\[[0-9;]*m")
)

func TestRenderStylesInlineEmphasis(t *testing.T) {
	t.Cleanup(resetRenderHooks)
	hasDarkBackground = func() bool { return true }

	rendered, err := Render("**bold** *italic* ~~gone~~", 80)
	if err != nil {
		t.Fatalf("Render returned error: %v", err)
	}

	if !strings.Contains(rendered, "bold") {
		t.Fatalf("rendered output missing bold text: %q", rendered)
	}
	if !sgrBold.MatchString(rendered) {
		t.Fatalf("rendered output missing bold ANSI sequence: %q", rendered)
	}
	if !sgrItalic.MatchString(rendered) {
		t.Fatalf("rendered output missing italic ANSI sequence: %q", rendered)
	}
	if !sgrStrikethrough.MatchString(rendered) {
		t.Fatalf("rendered output missing strikethrough ANSI sequence: %q", rendered)
	}
}

func TestRenderGitHubStyleBlocks(t *testing.T) {
	t.Cleanup(resetRenderHooks)
	hasDarkBackground = func() bool { return true }

	markdown := strings.Join([]string{
		"# Heading",
		"",
		"- item one",
		"- item two",
		"",
		"> quoted",
		"",
		"- [x] done",
		"",
		"| name | value |",
		"| --- | --- |",
		"| a | b |",
	}, "\n")

	rendered, err := Render(markdown, 80)
	if err != nil {
		t.Fatalf("Render returned error: %v", err)
	}

	plain := stripANSI(rendered)
	for _, want := range []string{"Heading", "item one", "quoted", "[✓]", "name", "value", "a", "b"} {
		if !strings.Contains(plain, want) {
			t.Fatalf("rendered output missing %q: %q", want, plain)
		}
	}
}

func TestRenderUsesCustomHeadingHierarchy(t *testing.T) {
	t.Cleanup(resetRenderHooks)
	hasDarkBackground = func() bool { return true }

	markdown := strings.Join([]string{
		"# Title",
		"",
		"## Section",
		"",
		"### Detail",
		"",
		"#### Minor",
	}, "\n")

	rendered, err := Render(markdown, 80)
	if err != nil {
		t.Fatalf("Render returned error: %v", err)
	}

	plain := stripANSI(rendered)
	if strings.Contains(plain, "# Title") || strings.Contains(plain, "## Section") || strings.Contains(plain, "### Detail") {
		t.Fatalf("rendered headings still contain markdown markers: %q", plain)
	}
	if !strings.Contains(plain, "Title\n=====") {
		t.Fatalf("rendered output missing H1 underline: %q", plain)
	}
	if !strings.Contains(plain, "Section\n-------") {
		t.Fatalf("rendered output missing H2 underline: %q", plain)
	}
	for _, want := range []string{"Detail", "Minor"} {
		if !strings.Contains(plain, want) {
			t.Fatalf("rendered output missing %q: %q", want, plain)
		}
	}
}

func TestRenderHighlightsFencedCode(t *testing.T) {
	t.Cleanup(resetRenderHooks)
	hasDarkBackground = func() bool { return true }

	markdown := "```go\nfmt.Println(\"hi\")\n```\n"
	rendered, err := Render(markdown, 80)
	if err != nil {
		t.Fatalf("Render returned error: %v", err)
	}

	if !strings.Contains(stripANSI(rendered), "fmt.Println") {
		t.Fatalf("rendered output missing code: %q", stripANSI(rendered))
	}

	if matches := sgrSequence.FindAllString(rendered, -1); len(matches) < 4 {
		t.Fatalf("rendered output has too few ANSI sequences for highlighted code: %q", rendered)
	}
}

func TestDetectWidthFallsBackToColumnsEnv(t *testing.T) {
	t.Cleanup(resetRenderHooks)
	getSize = func(fd int) (int, int, error) {
		return 0, 0, errors.New("no tty")
	}
	lookupEnv = func(key string) (string, bool) {
		if key == "COLUMNS" {
			return "132", true
		}

		return "", false
	}

	if got := DetectWidth(1); got != 132 {
		t.Fatalf("DetectWidth = %d, want 132", got)
	}
}

func resetRenderHooks() {
	getSize = term.GetSize
	hasDarkBackground = termenv.HasDarkBackground
	lookupEnv = os.LookupEnv
}
