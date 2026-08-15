package main

import (
	"bytes"
	"context"
	"errors"
	"io"
	"path/filepath"
	"strings"
	"testing"
)

func TestAcquireAndUnlock(t *testing.T) {
	path := filepath.Join(t.TempDir(), "job.lock")
	first, err := Acquire(path)
	if err != nil {
		t.Fatalf("acquire: %v", err)
	}
	if first.Path() != path {
		t.Fatalf("path = %q, want %q", first.Path(), path)
	}
	if _, err := Acquire(path); !errors.Is(err, ErrLocked) {
		t.Fatalf("second acquire err = %v, want ErrLocked", err)
	}
	if err := first.Unlock(); err != nil {
		t.Fatalf("unlock: %v", err)
	}
	second, err := Acquire(path)
	if err != nil {
		t.Fatalf("reacquire: %v", err)
	}
	if err := second.Unlock(); err != nil {
		t.Fatalf("second unlock: %v", err)
	}
}

func TestUnlockIsIdempotent(t *testing.T) {
	path := filepath.Join(t.TempDir(), "job.lock")
	lock, err := Acquire(path)
	if err != nil {
		t.Fatalf("acquire: %v", err)
	}
	if err := lock.Unlock(); err != nil {
		t.Fatalf("first unlock: %v", err)
	}
	if err := lock.Unlock(); err != nil {
		t.Fatalf("second unlock: %v", err)
	}
}

func TestRunCountsStreams(t *testing.T) {
	var out bytes.Buffer
	argv := []string{"sh", "-c", "printf 'alpha\\nbeta\\n' >&2; printf 'one\\n'"}
	result, err := Run(context.Background(), argv, "|", &out)
	if err != nil {
		t.Fatalf("run: %v", err)
	}
	if result.Lines != 3 {
		t.Fatalf("lines = %d, want 3", result.Lines)
	}
	if result.ExitCode != 0 {
		t.Fatalf("exit code = %d, want 0", result.ExitCode)
	}
	if !strings.Contains(out.String(), "| one") {
		t.Fatalf("stdout = %q, want prefixed line", out.String())
	}
}

func TestRunReportsExitCode(t *testing.T) {
	result, err := Run(context.Background(), []string{"sh", "-c", "exit 7"}, "|", io.Discard)
	if err != nil {
		t.Fatalf("run: %v", err)
	}
	if result.ExitCode != 7 {
		t.Fatalf("exit code = %d, want 7", result.ExitCode)
	}
}

func TestSplitArgs(t *testing.T) {
	path, flags, command, err := splitArgs([]string{"-quiet", "/tmp/job.lock", "--", "./job.sh", "-x"})
	if err != nil {
		t.Fatalf("split: %v", err)
	}
	if path != "/tmp/job.lock" {
		t.Fatalf("path = %q", path)
	}
	if len(flags) != 1 || flags[0] != "-quiet" {
		t.Fatalf("flags = %v", flags)
	}
	if len(command) != 2 || command[0] != "./job.sh" {
		t.Fatalf("command = %v", command)
	}
}

func TestSplitArgsRejectsMissingSeparator(t *testing.T) {
	if _, _, _, err := splitArgs([]string{"/tmp/job.lock"}); err == nil {
		t.Fatal("expected an error for a missing separator")
	}
}
