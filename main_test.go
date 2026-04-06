package main

import (
	"bytes"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"golang.org/x/term"

	"mdcat/internal/render"
)

type fakeInput struct {
	*bytes.Buffer
	fd uintptr
}

type fakeOutput struct {
	bytes.Buffer
	fd uintptr
}

func (s fakeInput) Fd() uintptr {
	return s.fd
}

func (s *fakeOutput) Fd() uintptr {
	return s.fd
}

func TestRunReadsFileArgument(t *testing.T) {
	t.Cleanup(resetMainHooks)

	tempDir := t.TempDir()
	path := filepath.Join(tempDir, "README.md")
	if err := os.WriteFile(path, []byte("# from file\n"), 0o644); err != nil {
		t.Fatalf("write markdown file: %v", err)
	}

	var gotMarkdown string
	renderMarkdown = func(markdown string, width int) (string, error) {
		gotMarkdown = markdown
		if width != 72 {
			t.Fatalf("render width = %d, want 72", width)
		}

		return "rendered file", nil
	}
	detectWidth = func(fd int) int {
		if fd != 11 {
			t.Fatalf("detect width fd = %d, want 11", fd)
		}

		return 72
	}
	displayOutput = func(rendered string, stdout outputStream, stderr io.Writer) error {
		if rendered != "rendered file" {
			t.Fatalf("rendered output = %q, want rendered file", rendered)
		}

		return nil
	}

	err := run([]string{path}, fakeInput{Buffer: bytes.NewBufferString("ignored"), fd: 99}, &fakeOutput{fd: 11}, io.Discard)
	if err != nil {
		t.Fatalf("run returned error: %v", err)
	}

	if gotMarkdown != "# from file\n" {
		t.Fatalf("markdown = %q, want file contents", gotMarkdown)
	}
}

func TestRunReadsDashFromStdin(t *testing.T) {
	t.Cleanup(resetMainHooks)

	stdinIsTTY = func(fd int) bool {
		return true
	}
	detectWidth = func(int) int { return 80 }

	var gotMarkdown string
	renderMarkdown = func(markdown string, width int) (string, error) {
		gotMarkdown = markdown
		return "rendered stdin", nil
	}
	displayOutput = func(rendered string, stdout outputStream, stderr io.Writer) error {
		if rendered != "rendered stdin" {
			t.Fatalf("rendered output = %q, want rendered stdin", rendered)
		}

		return nil
	}

	err := run([]string{"-"}, fakeInput{Buffer: bytes.NewBufferString("**stdin**"), fd: 5}, &fakeOutput{fd: 6}, io.Discard)
	if err != nil {
		t.Fatalf("run returned error: %v", err)
	}

	if gotMarkdown != "**stdin**" {
		t.Fatalf("markdown = %q, want stdin content", gotMarkdown)
	}
}

func TestRunReadsPipedStdinWithoutArgs(t *testing.T) {
	t.Cleanup(resetMainHooks)

	stdinIsTTY = func(fd int) bool {
		return false
	}
	detectWidth = func(int) int { return 80 }

	var gotMarkdown string
	renderMarkdown = func(markdown string, width int) (string, error) {
		gotMarkdown = markdown
		return "rendered", nil
	}
	displayOutput = func(string, outputStream, io.Writer) error {
		return nil
	}

	err := run(nil, fakeInput{Buffer: bytes.NewBufferString("# piped\n"), fd: 4}, &fakeOutput{fd: 7}, io.Discard)
	if err != nil {
		t.Fatalf("run returned error: %v", err)
	}

	if gotMarkdown != "# piped\n" {
		t.Fatalf("markdown = %q, want piped stdin", gotMarkdown)
	}
}

func TestRunRejectsInteractiveStdinWithoutArgs(t *testing.T) {
	t.Cleanup(resetMainHooks)

	stdinIsTTY = func(fd int) bool {
		return true
	}

	err := run(nil, fakeInput{Buffer: bytes.NewBuffer(nil), fd: 1}, &fakeOutput{fd: 2}, io.Discard)
	if err == nil {
		t.Fatal("run returned nil error, want usage error")
	}

	if !strings.Contains(err.Error(), "usage: mdcat [FILE|-]") {
		t.Fatalf("error = %q, want usage text", err)
	}
}

func TestRunRejectsTooManyArgs(t *testing.T) {
	t.Cleanup(resetMainHooks)

	err := run([]string{"one.md", "two.md"}, fakeInput{Buffer: bytes.NewBuffer(nil), fd: 1}, &fakeOutput{fd: 2}, io.Discard)
	if err == nil {
		t.Fatal("run returned nil error, want usage error")
	}

	if !strings.Contains(err.Error(), "expected at most one markdown file") {
		t.Fatalf("error = %q, want argument error", err)
	}
}

func TestRunWrapsRendererErrors(t *testing.T) {
	t.Cleanup(resetMainHooks)

	stdinIsTTY = func(fd int) bool {
		return false
	}
	detectWidth = func(int) int { return 80 }
	renderMarkdown = func(markdown string, width int) (string, error) {
		return "", errors.New("boom")
	}

	err := run(nil, fakeInput{Buffer: bytes.NewBufferString("# doc"), fd: 1}, &fakeOutput{fd: 2}, io.Discard)
	if err == nil {
		t.Fatal("run returned nil error, want wrapped renderer error")
	}

	if !strings.Contains(err.Error(), "render markdown: boom") {
		t.Fatalf("error = %q, want wrapped renderer error", err)
	}
}

func resetMainHooks() {
	detectWidth = render.DetectWidth
	displayOutput = pageOutput
	renderMarkdown = render.Render
	stdinIsTTY = term.IsTerminal
}
