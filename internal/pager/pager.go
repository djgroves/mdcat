package pager

import (
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strconv"
	"strings"

	"golang.org/x/term"
)

const fallbackHeight = 24

type outputStream interface {
	io.Writer
	Fd() uintptr
}

var (
	errPagerUnavailable = errors.New("pager unavailable")
	getSize             = term.GetSize
	getenv              = os.Getenv
	isTTY               = term.IsTerminal
	lookPath            = exec.LookPath
	runCommand          = execute
)

func Display(rendered string, stdout outputStream, stderr io.Writer) error {
	if !shouldPage(rendered, int(stdout.Fd())) {
		_, err := io.WriteString(stdout, rendered)
		return err
	}

	err := page(rendered, stdout, stderr)
	if err == nil {
		return nil
	}

	if !errors.Is(err, errPagerUnavailable) {
		return err
	}

	_, writeErr := io.WriteString(stdout, rendered)
	return writeErr
}

func shouldPage(rendered string, fd int) bool {
	if !isTTY(fd) {
		return false
	}

	return countLines(rendered) > detectHeight(fd)
}

func page(rendered string, stdout outputStream, stderr io.Writer) error {
	pagerCommand := strings.TrimSpace(getenv("PAGER"))
	if pagerCommand != "" {
		if err := runCommand("sh", []string{"-c", pagerCommand}, strings.NewReader(rendered), stdout, stderr); err != nil {
			if shellReportedMissing(err) {
				return errPagerUnavailable
			}

			return fmt.Errorf("run pager %q: %w", pagerCommand, err)
		}

		return nil
	}

	if _, err := lookPath("less"); err != nil {
		return errPagerUnavailable
	}

	if err := runCommand("less", []string{"-R", "-F"}, strings.NewReader(rendered), stdout, stderr); err != nil {
		if errors.Is(err, exec.ErrNotFound) {
			return errPagerUnavailable
		}

		return fmt.Errorf("run pager less: %w", err)
	}

	return nil
}

func detectHeight(fd int) int {
	if _, height, err := getSize(fd); err == nil && height > 0 {
		return height
	}

	if raw := getenv("LINES"); raw != "" {
		if height, err := strconv.Atoi(raw); err == nil && height > 0 {
			return height
		}
	}

	return fallbackHeight
}

func countLines(rendered string) int {
	if rendered == "" {
		return 0
	}

	lines := strings.Count(rendered, "\n")
	if !strings.HasSuffix(rendered, "\n") {
		lines++
	}

	return lines
}

func shellReportedMissing(err error) bool {
	var exitErr *exec.ExitError
	if !errors.As(err, &exitErr) {
		return false
	}

	return exitErr.ExitCode() == 127
}

func execute(name string, args []string, stdin io.Reader, stdout, stderr io.Writer) error {
	cmd := exec.Command(name, args...)
	cmd.Stdin = stdin
	cmd.Stdout = stdout
	cmd.Stderr = stderr
	return cmd.Run()
}
