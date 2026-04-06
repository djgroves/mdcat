package render

import (
	"os"
	"strconv"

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
)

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

	return renderer.Render(markdown)
}

func defaultStyle() ansi.StyleConfig {
	style := styles.LightStyleConfig
	if hasDarkBackground() {
		style = styles.DarkStyleConfig
	}

	style.H1.Prefix = "# "
	style.H1.Suffix = ""
	style.H1.BackgroundColor = nil
	style.H1.Color = style.Heading.Color
	style.H1.Bold = boolPtr(true)
	style.Document.Margin = uintPtr(0)
	style.CodeBlock.Margin = uintPtr(0)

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
