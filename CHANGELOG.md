# Changelog

All notable changes to this project are documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [2.0.0] - 2026-12-07

Release version strings no longer carry a leading `v` (VERSION file, dist
paths, and `kp version`).

### Added

- `kp setattr ... -file <path>` / `--file <path>` reads the named file and
  stores its content as single-line standard base64 with no whitespace
  (equivalent to `base64 -w 0`). Both `-file=<path>` and `--file=<path>` are
  accepted.
- `--decode` on `user`, `pass`, and `attr -a <key>` decodes the stored value
  from base64 before printing or copying it. Decoded bytes are written without
  an added newline, so files stored with `-file` round-trip byte-for-byte.

### Removed

- **BREAKING**: `kp setattr ... -stdin` was removed in favor of `-file`/
  `--file`. Scripts that piped values must write them to a temporary file or
  use `-file` instead.

## [1.1.6] - 2026-10-31

### Fixed

- fix help funtion

## [1.1.5] - 2026-10-19

### Fixed

- `kp setattr ... -stdin` now reads all of standard input instead of only the
  first line, so long and multiline values such as wrapped base64 output are
  stored completely. Internal newlines are preserved and at most one trailing
  `LF`/`CRLF` is removed; stdin read failures abort without modifying the
  database. `add -p`/`set -p` password input remains single-line.

### Changed

- `make build` and `make dist` now take the version from the repository-root
  `VERSION` file when present, falling back to the latest git tag and then
  `dev`. `VERSION=<value>` still overrides it on the command line.

## [1.1.4] - 2026-09-13

### Removed

- Removed the `build-versioned`

## [1.1.3] - 2026-09-13

### Removed

- Removed the `kp block` and `kp unblock` commands. The manual access-block
  mechanism (`.blocked` sentinel file + `requireUnblocked`) didn't provide
  real protection beyond what the database credentials already do, so it was
  dropped to simplify the command surface. Concurrency locking (`flock` on
  `.lock`, used by `openDBLocked`) is unaffected and still works the same way.

### Fixed

- Fixed the `Makefile`: `DIST_DIR` used a relative path (`dist/$(VERSION)`)
  that resolved inconsistently depending on the target, since most targets
  do `cd src &&` before invoking `go build`. This caused `build`,
  `build-versioned`, and `install` to write/read binaries under
  `src/dist/...` instead of `dist/...` (at the same level as `src/`), while
  `dist` worked around the issue manually with `../$(DIST_DIR)`.
  - `DIST_DIR` is now defined as an absolute path using `$(CURDIR)`, so every
    target consistently writes to `dist/<version>/` at the repo root,
    regardless of which subdirectory `go build` runs from.
  - `BIN` now points to `$(DIST_DIR)/kp` (it previously pointed to `src/kp`,
    a path `build` never actually produced).
  - `build` and `build-versioned` now create `$(DIST_DIR)` with `mkdir -p`
    before compiling.
  - `clean` simplified to `rm -rf dist`, removing the entire version tree
    instead of just the current version.
  - `dist` simplified since it no longer needs the `../` prefix workaround.
  
## [1.1.2] - 2026-09-12

### Added

- Root `Makefile` with `build`, `build-versioned`, `vet`, `fmt`, `fmt-check`,
  `check`, `install`, `clean`, and `dist` targets.

### Changed

- Distribution artifacts are now written to a versioned repo-root
  `dist/<version>/` directory by both `make dist` and the release workflow,
  instead of `src/dist/`.
- `dist/` and the locally built `src/kp` binary are gitignored.

## [1.1.1] - 2026-09-12

### Fixed

- README build instructions now say `cd src`, matching the module location
  (`src/go.mod`).
- README clarifies that an explicit `group/subgroup/title` path matches
  case-insensitively and structurally, with no cross-group fallback.
- README documents `--no-clipboard` behavior outside `user`/`pass`/`attr -a`:
  `add`/`set` reject it as an unknown option, `show`/`ls`/`find`/`rm`/`block`/
  `unblock` ignore extra trailing args, and `setattr` parses it as a value or
  option.
- README subcommand list now includes `version` (`--version`/`-v`) and `help`
  (`-h`/`--help`).
- README documents the `--auth-method=`/`--key-file=` equals forms, the
  `attr` `" (protected)"` marker, and the "no clipboard tool found" error when
  `DISPLAY` is set but no clipboard tool is installed.
- Built-in help text (`printUsage`) and the package doc comment in `src/kp.go`
  now match the README: the case-insensitive structural path clarification, the
  `attr` `" (protected)"` marker, the `help` line, and the
  `--auth-method=`/`--key-file=` equals forms.

## [1.1.0] - 2026-09-12

### Added

- Master-password authentication: `KEEPASS_AUTH_METHOD` / `--auth-method`
  (`password`, `keyfile`, or `both`) and `--key-file`, with environment
  variables winning over flags. The default remains key-file only, so
  existing databases keep working unchanged.
- `KEEPASS_MASTER_PASSWORD` / `--master-password` for password-protected
  databases. `--master-password` takes no inline value: it reads one line
  from stdin on a non-TTY or prompts without echo on a TTY, so the secret
  never appears in `ps` output or shell history.
- `kp block` and `kp unblock`: a cooperative access block backed by a
  `<db>.blocked` sentinel. While the sentinel exists, every database command
  except `unblock` refuses to open the database. Neither command modifies the
  `.kdbx` file.
- `kp version` (also `--version` / `-v`): prints the running version. The
  value defaults to `dev` and can be stamped at build time with
  `-ldflags "-X main.version=<value>"`.
- CI workflow (`.github/workflows/ci.yml`) runs `gofmt -l`, `go vet ./...`, and
  `go build ./...` from `src/` on every push and pull request, using the Go
  version pinned in `src/go.mod`.
- Release workflow (`.github/workflows/release.yml`) builds `kp` for linux and
  darwin on amd64 and arm64 when a `v*` tag is pushed. Builds use
  `CGO_ENABLED=0` and stamp the tag into the binary with
  `-ldflags "-X main.version=<tag>"`, producing deterministic
  `kp_<version>_<os>_<arch>` artifacts that are published as a GitHub Release.
- macOS (`darwin`) build support: platform-specific termios helpers in
  `src/termios_linux.go` and `src/termios_darwin.go`, selected by build tags,
  implement the terminal ioctl calls so the shared code in `src/kp.go` stays
  platform-neutral.
- `TODO.md` documents the portability gaps: Windows remains unsupported
  (`flock` locking, the termios password prompt, and the clipboard helpers),
  and macOS builds depend on the termios split and ship unsigned/unnotarized.

### Changed

- All stdin reads (master password and entry data) now share a single
  buffered reader, so reading the master password before entry data cannot
  drop buffered bytes. Commands that read entry data from stdin (`add -p`,
  `set -p`, `setattr -stdin`) cannot also read the master password from the
  same piped stream; use `KEEPASS_MASTER_PASSWORD` in that case.
- Database commands now receive the resolved credentials instead of a key-file
  path, centralizing credential construction for all auth methods.
- README and built-in usage text document the new auth flags, the
  `block`/`unblock` commands, the `version` command, and the new environment
  variable.
- The terminal ioctl logic in `src/kp.go` now calls `getTermios`/`setTermios`
  instead of inlining `TCGETS`/`TCSETS`. Behavior on Linux is unchanged; the
  darwin implementations use `TIOCGETA`/`TIOCSETA`.

## [1.0.0] - 2026-09-12

### Added

- Master-password authentication: `KEEPASS_AUTH_METHOD` / `--auth-method`
  (`password`, `keyfile`, or `both`) and `--key-file`, with environment
  variables winning over flags. The default remains key-file only, so
  existing databases keep working unchanged.
- `KEEPASS_MASTER_PASSWORD` / `--master-password` for password-protected
  databases. `--master-password` takes no inline value: it reads one line
  from stdin on a non-TTY or prompts without echo on a TTY, so the secret
  never appears in `ps` output or shell history.
- `kp block` and `kp unblock`: a cooperative access block backed by a
  `<db>.blocked` sentinel. While the sentinel exists, every database command
  except `unblock` refuses to open the database. Neither command modifies the
  `.kdbx` file.
- `kp version` (also `--version` / `-v`): prints the running version. The
  value defaults to `dev` and can be stamped at build time with
  `-ldflags "-X main.version=<value>"`.

### Changed

- All stdin reads (master password and entry data) now share a single
  buffered reader, so reading the master password before entry data cannot
  drop buffered bytes. Commands that read entry data from stdin (`add -p`,
  `set -p`, `setattr -stdin`) cannot also read the master password from the
  same piped stream; use `KEEPASS_MASTER_PASSWORD` in that case.
- Database commands now receive the resolved credentials instead of a key-file
  path, centralizing credential construction for all auth methods.
- README and built-in usage text document the new auth flags, the
  `block`/`unblock` commands, the `version` command, and the new environment
  variable.
