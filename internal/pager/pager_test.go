package pager

import (
	"bytes"
	"errors"
	"io"
	"os"
	"os/exec"
	"testing"

	"golang.org/x/term"
)

type fakeOutput struct {
	bytes.Buffer
	fd uintptr
}

func (s *fakeOutput) Fd() uintptr {
	return s.fd
}

func TestDisplayWritesDirectlyWhenStdoutIsNotTTY(t *testing.T) {
	t.Cleanup(resetPagerHooks)

	isTTY = func(fd int) bool { return false }
	getenv = func(string) string { return "" }

	stdout := &fakeOutput{fd: 1}
	if err := Display("hello", stdout, io.Discard); err != nil {
		t.Fatalf("Display returned error: %v", err)
	}

	if got := stdout.String(); got != "hello" {
		t.Fatalf("stdout = %q, want hello", got)
	}
}

func TestDisplayWritesDirectlyWhenOutputFitsScreen(t *testing.T) {
	t.Cleanup(resetPagerHooks)

	isTTY = func(fd int) bool { return true }
	getSize = func(fd int) (int, int, error) { return 80, 20, nil }
	getenv = func(string) string { return "" }

	stdout := &fakeOutput{fd: 1}
	if err := Display("short\ntext\n", stdout, io.Discard); err != nil {
		t.Fatalf("Display returned error: %v", err)
	}

	if got := stdout.String(); got != "short\ntext\n" {
		t.Fatalf("stdout = %q, want original content", got)
	}
}

func TestDisplayUsesPagerForLongTTYOutput(t *testing.T) {
	t.Cleanup(resetPagerHooks)

	isTTY = func(fd int) bool { return true }
	getSize = func(fd int) (int, int, error) { return 80, 3, nil }
	getenv = func(string) string { return "" }
	lookPath = func(file string) (string, error) { return "/usr/bin/less", nil }

	var calledName string
	var calledArgs []string
	runCommand = func(name string, args []string, stdin io.Reader, stdout, stderr io.Writer) error {
		calledName = name
		calledArgs = append([]string(nil), args...)
		return nil
	}

	stdout := &fakeOutput{fd: 1}
	err := Display("one\ntwo\nthree\nfour\n", stdout, io.Discard)
	if err != nil {
		t.Fatalf("Display returned error: %v", err)
	}

	if calledName != "less" {
		t.Fatalf("pager command = %q, want less", calledName)
	}
	if len(calledArgs) != 2 || calledArgs[0] != "-R" || calledArgs[1] != "-F" {
		t.Fatalf("pager args = %v, want [-R -F]", calledArgs)
	}
	if stdout.Len() != 0 {
		t.Fatalf("stdout should be empty when pager is used, got %q", stdout.String())
	}
}

func TestDisplayFallsBackWhenPagerIsUnavailable(t *testing.T) {
	t.Cleanup(resetPagerHooks)

	isTTY = func(fd int) bool { return true }
	getSize = func(fd int) (int, int, error) { return 80, 2, nil }
	getenv = func(string) string { return "" }
	lookPath = func(file string) (string, error) { return "", exec.ErrNotFound }

	stdout := &fakeOutput{fd: 1}
	if err := Display("one\ntwo\nthree\n", stdout, io.Discard); err != nil {
		t.Fatalf("Display returned error: %v", err)
	}

	if got := stdout.String(); got != "one\ntwo\nthree\n" {
		t.Fatalf("stdout = %q, want fallback content", got)
	}
}

func TestDisplayReturnsPagerErrors(t *testing.T) {
	t.Cleanup(resetPagerHooks)

	isTTY = func(fd int) bool { return true }
	getSize = func(fd int) (int, int, error) { return 80, 2, nil }
	getenv = func(string) string { return "broken-pager" }
	runCommand = func(name string, args []string, stdin io.Reader, stdout, stderr io.Writer) error {
		return errors.New("pager exploded")
	}

	err := Display("one\ntwo\nthree\n", &fakeOutput{fd: 1}, io.Discard)
	if err == nil {
		t.Fatal("Display returned nil error, want pager error")
	}
}

func resetPagerHooks() {
	getSize = term.GetSize
	getenv = os.Getenv
	isTTY = term.IsTerminal
	lookPath = exec.LookPath
	runCommand = execute
}
