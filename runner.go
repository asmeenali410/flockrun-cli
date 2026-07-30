package main

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"sync"
)

// maxLineBytes caps a single scanned line on either child stream.
const maxLineBytes = 1 << 20

// Result captures the observable outcome of a supervised command.
type Result struct {
	ExitCode int
	Lines    int
}

// Run executes argv with both output streams scanned line by line and written
// to out. A non-empty tag prefixes every emitted line; an empty tag leaves the
// line untouched. Child exit codes are reported in Result rather than returned
// as errors.
func Run(ctx context.Context, argv []string, tag string, out io.Writer) (Result, error) {
	if len(argv) == 0 {
		return Result{}, errors.New("empty command")
	}
	cmd := exec.CommandContext(ctx, argv[0], argv[1:]...)
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return Result{}, fmt.Errorf("stdout pipe: %w", err)
	}
	stderr, err := cmd.StderrPipe()
	if err != nil {
		return Result{}, fmt.Errorf("stderr pipe: %w", err)
	}
	if err := cmd.Start(); err != nil {
		return Result{}, fmt.Errorf("start %s: %w", argv[0], err)
	}

	streams := []struct {
		reader io.Reader
		label  string
	}{
		{stdout, tag},
		{stderr, tag},
	}
	counts := make([]int, len(streams))
	var wg sync.WaitGroup
	for i, stream := range streams {
		wg.Add(1)
		go func(i int, reader io.Reader, label string) {
			defer wg.Done()
			counts[i] = scanStream(reader, label, out)
		}(i, stream.reader, stream.label)
	}
	wg.Wait()

	result := Result{Lines: counts[0] + counts[1]}
	if err := cmd.Wait(); err != nil {
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) {
			result.ExitCode = exitErr.ExitCode()
			return result, nil
		}
		return result, fmt.Errorf("wait: %w", err)
	}
	return result, nil
}

// scanStream copies one stream to out and returns the number of lines seen.
// Scanner errors, for example an over-long line, end the stream silently; the
// child exit code stays the authoritative signal.
func scanStream(r io.Reader, tag string, out io.Writer) int {
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 0, 64*1024), maxLineBytes)
	lines := 0
	for scanner.Scan() {
		lines++
		if tag == "" {
			fmt.Fprintln(out, scanner.Text())
			continue
		}
		fmt.Fprintf(out, "%s %s\n", tag, scanner.Text())
	}
	return lines
}
