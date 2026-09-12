## Why

`kp` has no way to report which build is running. That makes bug reports,
deployment verification, and "am I running the freshly built binary?"
checks guesswork.

## What Changes

- Add a package-level `version` variable, defaulting to `dev`, that a build
  can override with `-ldflags "-X main.version=<value>"` (no new dependency,
  no generated file).
- Add `kp version`, `kp --version`, and `kp -v`: print the version string to
  stdout and exit 0. `version` is a subcommand, so `-v`/`--version` are
  recognized as the command itself, not as auth flags.
- Document the version command in `printUsage()` and in the `src/kp.go` doc
  comment, and mention the build-time injection in `README.md`.

## Capabilities

### New Capabilities

- `version`: report the running `kp` version through a subcommand and flags,
  with the value injectable at build time.

### Modified Capabilities

None.

## Impact

- Code: `src/kp.go` only — a `version` variable, a case in the `run()`
  dispatch switch, and one line in `printUsage()`. No dependency changes.
- Build: optional `-ldflags "-X main.version=..."`; plain `go build` still
  yields `dev`.
- Docs: root `README.md` gains a short version/build note.
