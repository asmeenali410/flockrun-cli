package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"syscall"
	"time"
)

const (
	exitOK      = 0
	exitCommand = 1
	exitUsage   = 2
	exitLocked  = 3
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

// run parses argv, takes the advisory lock, and supervises the trailing command.
func run(argv []string, stdout, stderr io.Writer) int {
	lockPath, flagArgs, command, err := splitArgs(argv)
	if err != nil {
		fmt.Fprintln(stderr, "flockrun:", err)
		fmt.Fprintln(stderr, "usage: flockrun [flags] <lock-path> -- <command> [args...]")
		return exitUsage
	}

	fs := flag.NewFlagSet("flockrun", flag.ContinueOnError)
	fs.SetOutput(stderr)
	timeout := fs.Duration("timeout", 0, "abort the command after this duration; 0 disables")
	quiet := fs.Bool("quiet", false, "suppress the per-line stream prefix")
	if err := fs.Parse(flagArgs); err != nil {
		return exitUsage
	}
	if fs.NArg() > 0 {
		fmt.Fprintln(stderr, "flockrun: unexpected arguments:", fs.Args())
		return exitUsage
	}

	lock, err := Acquire(lockPath)
	if err != nil {
		if errors.Is(err, ErrLocked) {
			fmt.Fprintf(stderr, "flockrun: %s is held by another process\n", lockPath)
			return exitLocked
		}
		fmt.Fprintln(stderr, "flockrun:", err)
		return exitCommand
	}
	defer lock.Unlock()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if *timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, *timeout)
		defer cancel()
	}

	tag := "|"
	if *quiet {
		tag = ""
	}
	result, err := Run(ctx, command, tag, stdout)
	if err != nil {
		fmt.Fprintln(stderr, "flockrun:", err)
		return exitCommand
	}
	if result.ExitCode != 0 {
		return exitCommand
	}
	return exitOK
}

// splitArgs separates the optional flags, the lock path, and the command.
func splitArgs(argv []string) (string, []string, []string, error) {
	sep := -1
	for i, arg := range argv {
		if arg == "--" {
			sep = i
			break
		}
	}
	if sep < 0 {
		return "", nil, nil, errors.New("missing -- separator")
	}
	head := argv[:sep]
	if len(head) == 0 {
		return "", nil, nil, errors.New("missing lock path")
	}
	command := argv[sep+1:]
	if len(command) == 0 {
		return "", nil, nil, errors.New("missing command after --")
	}
	return head[len(head)-1], head[:len(head)-1], command, nil
}

var _ = time.Second
