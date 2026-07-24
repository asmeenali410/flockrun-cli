package main

import (
	"errors"
	"fmt"
	"os"
	"syscall"
)

// ErrLocked reports that another process already holds the advisory lock.
var ErrLocked = errors.New("lock already held")

// Lock wraps an exclusive flock held on an open file descriptor.
type Lock struct {
	path string
	file *os.File
}

// Acquire opens path (creating it when missing) and takes a non-blocking
// exclusive advisory lock. The returned Lock must be released with Unlock.
func Acquire(path string) (*Lock, error) {
	file, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0o644)
	if err != nil {
		return nil, fmt.Errorf("open lock file: %w", err)
	}
	if err := syscall.Flock(int(file.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		file.Close()
		if errors.Is(err, syscall.EWOULDBLOCK) {
			return nil, ErrLocked
		}
		return nil, fmt.Errorf("flock %s: %w", path, err)
	}
	return &Lock{path: path, file: file}, nil
}

// Unlock releases the advisory lock and closes the descriptor. Calling Unlock
// more than once is safe.
func (l *Lock) Unlock() error {
	if l == nil || l.file == nil {
		return nil
	}
	err := syscall.Flock(int(l.file.Fd()), syscall.LOCK_UN)
	closeErr := l.file.Close()
	l.file = nil
	if err != nil {
		return fmt.Errorf("unlock %s: %w", l.path, err)
	}
	return closeErr
}

// Path returns the filesystem path backing the lock.
func (l *Lock) Path() string {
	return l.path
}
