# flockrun-cli

`flockrun` is a small supervisory CLI for batch jobs that must not overlap. It takes an exclusive advisory lock with `flock(2)` on a caller-supplied path, then executes the command that follows `--`. Standard output and standard error are scanned with `bufio.Scanner` and re-emitted line by line, so a log collector sees a stable, prefixed stream while the job runs.

The lock is advisory: every participant must use the same path. It is released when the process exits, including on `SIGINT` or `SIGTERM`.

## Quick start

```
go install github.com/asmeenali410/flockrun-cli@latest
flockrun /tmp/job.lock -- ./job.sh --fast
```

## Flags

| Flag | Type | Default | Description |
| --- | --- | --- | --- |
| `-timeout` | duration | `0` | Cancel the child after this long; `0` waits indefinitely. |
| `-quiet` | bool | `false` | Emit raw lines without the `\|` prefix. |

Flags are parsed before the lock path; anything after `--` is passed to the child unchanged.

## Exit codes

| Code | Meaning |
| --- | --- |
| `0` | Child exited successfully. |
| `1` | Child failed, or could not be started. |
| `2` | Usage error: missing `--`, missing lock path, or unknown flag. |
| `3` | The lock path is already held by another process. |

## Sample session

```
$ flockrun /tmp/job.lock -- sh -c 'echo start; sleep 1; echo done'
| start
| done
$ echo $?
0
$ flockrun /tmp/job.lock -- sleep 5 &
$ flockrun /tmp/job.lock -- true
flockrun: /tmp/job.lock is held by another process
$ echo $?
3
```

## Implementation notes

- The lock file is created with mode `0644` and left in place after the run; deleting it while another process waits would defeat the advisory protocol.
- A single scanned line is capped at 1 MiB. Longer lines end that stream but do not change the exit code.
- Network filesystems vary in `flock` semantics; the runner targets local or well-behaved shared storage.
- Interrupting the runner cancels the child context, then releases the lock in a deferred call.

## Tests

```
go test ./...
```
