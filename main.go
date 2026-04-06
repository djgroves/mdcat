package main

import (
	"fmt"
	"io"
	"os"

	"golang.org/x/term"

	"mdcat/internal/pager"
	"mdcat/internal/render"
)

type inputStream interface {
	io.Reader
	Fd() uintptr
}

type outputStream interface {
	io.Writer
	Fd() uintptr
}

var (
	detectWidth    = render.DetectWidth
	displayOutput  = pageOutput
	renderMarkdown = render.Render
	stdinIsTTY     = term.IsTerminal
)

func main() {
	if err := run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr); err != nil {
		fmt.Fprintf(os.Stderr, "mdcat: %v\n", err)
		os.Exit(1)
	}
}

func run(args []string, stdin inputStream, stdout outputStream, stderr io.Writer) error {
	markdown, err := readInput(args, stdin)
	if err != nil {
		return err
	}

	rendered, err := renderMarkdown(string(markdown), detectWidth(int(stdout.Fd())))
	if err != nil {
		return fmt.Errorf("render markdown: %w", err)
	}

	if err := displayOutput(rendered, stdout, stderr); err != nil {
		return fmt.Errorf("display output: %w", err)
	}

	return nil
}

func readInput(args []string, stdin inputStream) ([]byte, error) {
	if len(args) > 1 {
		return nil, usageError("expected at most one markdown file")
	}

	if len(args) == 1 && args[0] != "-" {
		markdown, err := os.ReadFile(args[0])
		if err != nil {
			return nil, fmt.Errorf("read %s: %w", args[0], err)
		}

		return markdown, nil
	}

	if len(args) == 0 && stdinIsTTY(int(stdin.Fd())) {
		return nil, usageError("provide a markdown file or pipe markdown to stdin")
	}

	markdown, err := io.ReadAll(stdin)
	if err != nil {
		return nil, fmt.Errorf("read stdin: %w", err)
	}

	return markdown, nil
}

func usageError(message string) error {
	return fmt.Errorf("%s\nusage: mdcat [FILE|-]", message)
}

func pageOutput(rendered string, stdout outputStream, stderr io.Writer) error {
	return pager.Display(rendered, stdout, stderr)
}
