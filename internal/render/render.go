package render

import (
	"fmt"
	"os"
	"regexp"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/charmbracelet/glamour"
	"github.com/charmbracelet/glamour/ansi"
	"github.com/charmbracelet/glamour/styles"
	"github.com/muesli/termenv"
	"golang.org/x/term"
)

const fallbackWidth = 80

var (
	getSize           = term.GetSize
	hasDarkBackground = termenv.HasDarkBackground
	lookupEnv         = os.LookupEnv
	ansiPattern       = regexp.MustCompile("\x1b\\[[0-9;]*m")
)

type headingFormat struct {
	open string
	rule string
}

func DetectWidth(fd int) int {
	if width, _, err := getSize(fd); err == nil && width > 0 {
		return width
	}

	if raw, ok := lookupEnv("COLUMNS"); ok {
		if width, err := strconv.Atoi(raw); err == nil && width > 0 {
			return width
		}
	}

	return fallbackWidth
}

func Render(markdown string, width int) (string, error) {
	renderer, err := glamour.NewTermRenderer(
		glamour.WithStyles(defaultStyle()),
		glamour.WithWordWrap(normalizeWidth(width)),
		glamour.WithColorProfile(termenv.ANSI256),
		glamour.WithTableWrap(true),
	)
	if err != nil {
		return "", err
	}

	rendered, err := renderer.Render(markdown)
	if err != nil {
		return "", err
	}

	return trimRenderedPadding(postprocessHeadings(rendered, normalizeWidth(width))), nil
}

func defaultStyle() ansi.StyleConfig {
	style := styles.LightStyleConfig
	if hasDarkBackground() {
		style = styles.DarkStyleConfig
	}

	style.Document.Color = nil
	style.Document.Margin = uintPtr(0)
	style.CodeBlock.Margin = uintPtr(0)
	style.Heading = ansi.StyleBlock{
		StylePrimitive: ansi.StylePrimitive{
			BlockSuffix: "\n",
		},
	}

	style.H1 = headingStyleBlock(1)
	style.H2 = headingStyleBlock(2)
	style.H3 = headingStyleBlock(3)
	style.H4 = headingStyleBlock(4)
	style.H5 = headingStyleBlock(5)
	style.H6 = headingStyleBlock(6)

	return style
}

func normalizeWidth(width int) int {
	if width <= 0 {
		return fallbackWidth
	}

	return width
}

func boolPtr(v bool) *bool {
	return &v
}

func uintPtr(v uint) *uint {
	return &v
}

func headingStyleBlock(level int) ansi.StyleBlock {
	return ansi.StyleBlock{
		StylePrimitive: ansi.StylePrimitive{
			Prefix: headingStartToken(level),
			Suffix: headingEndToken(level),
		},
	}
}

func postprocessHeadings(rendered string, width int) string {
	for level := 1; level <= 6; level++ {
		rendered = replaceHeadingLevel(rendered, level, width)
	}

	return rendered
}

func replaceHeadingLevel(rendered string, level int, width int) string {
	startToken := headingStartToken(level)
	endToken := headingEndToken(level)

	for {
		start := strings.Index(rendered, startToken)
		if start == -1 {
			return rendered
		}

		end := strings.Index(rendered[start+len(startToken):], endToken)
		if end == -1 {
			return rendered
		}
		end += start + len(startToken)

		replacement := formatHeading(level, rendered[start+len(startToken):end], width)
		rendered = rendered[:start] + replacement + rendered[end+len(endToken):]
	}
}

func formatHeading(level int, inner string, width int) string {
	lines := normalizeHeadingLines(inner)
	if len(lines) == 0 {
		return ""
	}

	format := headingFormats()[level]
	styledLines := make([]string, 0, len(lines))
	maxVisibleWidth := 0

	for _, line := range lines {
		if visibleWidth := renderedWidth(line); visibleWidth > maxVisibleWidth {
			maxVisibleWidth = visibleWidth
		}
		styledLines = append(styledLines, applyPersistentStyle(line, format.open))
	}

	block := strings.Join(styledLines, "\n")
	if format.rule == "" {
		return block
	}

	ruleWidth := maxVisibleWidth
	if width > 0 && ruleWidth > width {
		ruleWidth = width
	}
	if ruleWidth < 3 {
		ruleWidth = 3
	}

	rule := strings.Repeat(format.rule, ruleWidth)
	return block + "\n" + applyPersistentStyle(rule, format.open)
}

func normalizeHeadingLines(inner string) []string {
	lines := strings.Split(inner, "\n")
	normalized := make([]string, 0, len(lines))

	for _, line := range lines {
		line = strings.TrimRightFunc(line, unicode.IsSpace)
		line = strings.TrimLeftFunc(line, unicode.IsSpace)
		if line == "" {
			continue
		}

		normalized = append(normalized, line)
	}

	return normalized
}

func headingFormats() map[int]headingFormat {
	if hasDarkBackground() {
		return map[int]headingFormat{
			1: {open: ansiOpen("1", "38;5;81"), rule: "="},
			2: {open: ansiOpen("1", "38;5;75"), rule: "-"},
			3: {open: ansiOpen("1", "38;5;114")},
			4: {open: ansiOpen("1", "38;5;180")},
			5: {open: ansiOpen("1", "38;5;145")},
			6: {open: ansiOpen("2", "38;5;244")},
		}
	}

	return map[int]headingFormat{
		1: {open: ansiOpen("1", "38;5;25"), rule: "="},
		2: {open: ansiOpen("1", "38;5;31"), rule: "-"},
		3: {open: ansiOpen("1", "38;5;29")},
		4: {open: ansiOpen("1", "38;5;94")},
		5: {open: ansiOpen("1", "38;5;59")},
		6: {open: ansiOpen("2", "38;5;102")},
	}
}

func headingStartToken(level int) string {
	return fmt.Sprintf("<<MDCAT:H%d:START>>", level)
}

func headingEndToken(level int) string {
	return fmt.Sprintf("<<MDCAT:H%d:END>>", level)
}

func ansiOpen(codes ...string) string {
	return "\x1b[" + strings.Join(codes, ";") + "m"
}

func applyPersistentStyle(content string, open string) string {
	if content == "" || open == "" {
		return content
	}

	return open + strings.ReplaceAll(content, "\x1b[0m", "\x1b[0m"+open) + "\x1b[0m"
}

func renderedWidth(value string) int {
	return utf8.RuneCountInString(stripANSI(value))
}

func stripANSI(value string) string {
	return ansiPattern.ReplaceAllString(value, "")
}

func trimRenderedPadding(rendered string) string {
	lines := strings.Split(rendered, "\n")
	for i, line := range lines {
		lines[i] = strings.TrimRightFunc(line, unicode.IsSpace)
	}

	return strings.Join(lines, "\n")
}
