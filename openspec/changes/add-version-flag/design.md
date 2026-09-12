## Context

`kp` is a single-file Go CLI (`src/kp.go`, package `main`, module `kp`).
`run()` dispatches subcommands with a hardcoded `switch`; there is no
version handling anywhere today. The project has no build flags or release
tooling (`AGENTS.md`: no Makefile, no CI), so the version interface must
work with a plain `go build` and with an optional linker override.

## Goals / Non-Goals

**Goals:**

- One canonical way to read the version: `kp version` plus `-v`/`--version`.
- Zero cost when unused and no new dependencies.
- Allow CI/release builds to stamp a real version without editing source.

**Non-Goals:**

- Semantic-version parsing, `--json` output, build metadata (commit, date),
  or self-update checks.
- Adding a flag-parsing library; the project hand-rolls argument handling.

## Decisions

### 1. Package-level `version` variable with a `dev` default

Add `var version = "dev"` near the other package-level state. A release
build overrides it with `-ldflags "-X main.version=..."`; a plain
`go build` keeps `dev`. No generated file and no `runtime/debug` fallback:
`debug.ReadBuildInfo` returns `(devel)` for `go build` without VCS stamping
and would add noise for little gain.

### 2. `version` as both a subcommand and a flag, handled in `run()`

Add `version` to the dispatch switch, and handle `-v`/`--version` in the
same case. These reach `run()` as `clean[0]` because the existing auth
parser passes unrecognized tokens through, so no parser changes are needed.
Unlike the auth flags, `-v` is only meaningful as the command; it is not
stripped from other positions, which keeps the change minimal and matches
how `-h`/`--help` already behave. The command returns before auth resolution
and before any database open, so it works with no credentials configured.

- Alternative considered: stripping `-v`/`--version` in any position like
  `--no-clipboard`. Rejected as unnecessary scope; a version request is a
  standalone invocation.
- Alternative considered: a `flag` package subcommand. Rejected — the rest
  of the CLI is hand-parsed and a second parsing style would be inconsistent.

### 3. Print only the version string

`kp version` prints just the value (`dev` or the injected version) followed
by a newline, so scripts can capture it directly. The program name is
already known to the caller and is not part of the output.

## Risks / Trade-offs

- `-v` could be confused with a future "verbose" flag. Acceptable: no
  verbose mode exists, and this matches the convention of many CLIs.
- If the module path or package layout changes, the `-X main.version`
  symbol path must be revisited; documented in the README note.
