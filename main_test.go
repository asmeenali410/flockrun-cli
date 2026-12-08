package main

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"
)

func TestRunRejectsMissingSeparator(t *testing.T) {
	var out, errOut bytes.Buffer
	if code := run([]string{"/tmp/job.lock"}, &out, &errOut); code != exitUsage {
		t.Fatalf("code = %d, want %d", code, exitUsage)
	}
	if !strings.Contains(errOut.String(), "usage:") {
		t.Fatalf("stderr = %q, want a usage line", errOut.String())
	}
}

func TestRunQuietSuppressesPrefix(t *testing.T) {
	path := filepath.Join(t.TempDir(), "job.lock")
	var out, errOut bytes.Buffer
	argv := []string{"-quiet", path, "--", "sh", "-c", "printf 'plain\\n'"}
	if code := run(argv, &out, &errOut); code != exitOK {
		t.Fatalf("code = %d, want %d (stderr %q)", code, exitOK, errOut.String())
	}
	if got := out.String(); got != "plain\n" {
		t.Fatalf("stdout = %q, want %q", got, "plain\n")
	}
}
