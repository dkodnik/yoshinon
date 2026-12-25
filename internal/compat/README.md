# Compatibility harness

`internal/compat` is an opt-in test harness that runs the same widget
invocation through yoshinon and an installed reference `dialog` or `whiptail`
binary, then compares:

- the process exit code,
- the result stream (stdout for native yoshinon, stderr for dialog/whiptail),
- timeout state.

Terminal screen drawing is captured only for diagnostics and is intentionally
not compared. The harness uses a pseudo-terminal for the UI and sends
keystrokes after the first screen output.

## Running

The default `go test ./...` and CI run stay green without reference binaries.
Enable comparison tests explicitly:

```sh
YOSHINON_COMPAT=1 go test .
YOSHINON_COMPAT=1 go test -run TestCompat ./...
```

The harness skips cleanly when no real `dialog`/`whiptail` executable is
installed. Symlinks and scripts belonging to `yoshinon-wrapper` are rejected
so the test never compares yoshinon with itself. To point at an explicit
reference executable, set `YOSHINON_COMPAT_DIALOG` and/or
`YOSHINON_COMPAT_WHIPTAIL` to its absolute path.

## Conventions

- Native yoshinon takes the box type first and writes its result to stdout;
  the UI is drawn on stderr.
- dialog/whiptail take global options anywhere and write results to stderr
  (the UI occupies stdout on a terminal or `/dev/tty` through the wrapper).
- Wrapper argument reordering and legacy fd conventions are exercised by the
  compatibility corpus in Stage 4.3, not by the baseline smoke test here.

## Known intentional differences

The baseline harness has no corpus yet. Known differences and exclusions are
tracked here as Stage 4.3 and Stage 4.4 add cases.
