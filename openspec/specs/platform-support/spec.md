# platform-support

## Purpose

Makes the `kp` CLI buildable on macOS (darwin) alongside Linux by isolating platform-specific terminal handling, and records the remaining Windows portability gap in a repo-root TODO file.

## Requirements

### Requirement: Darwin builds compile with identical behavior

The `kp` CLI SHALL compile for `darwin` (`amd64` and `arm64`) in addition to `linux`. Platform-specific terminal ioctl handling for the no-echo password prompt SHALL live in build-tagged source files (Linux using `TCGETS`/`TCSETS`, darwin using the `TIOCGETA`/`TIOCSETA` equivalents) while the shared source stays platform-neutral. Observable behavior on Linux SHALL NOT change, and the password prompt SHALL behave identically on darwin (prompt without echo on a TTY, single-line stdin read otherwise).

#### Scenario: Darwin cross-compile succeeds

- **WHEN** the project is built with `GOOS=darwin GOARCH=amd64` (or `arm64`) and `CGO_ENABLED=0` from `src/`
- **THEN** the build succeeds without compile errors

#### Scenario: Linux build behavior is unchanged

- **WHEN** the project is built for `linux` and the password prompt path is exercised
- **THEN** TTY detection, no-echo prompting, and stdin fallback behave exactly as before the split

### Requirement: Portability gap documented in TODO file

A `TODO.md` file at the repository root SHALL document the remaining portability gap: Windows is unsupported (covering `syscall.Flock`-based database locking, the termios-based no-echo password prompt, and the `pbcopy`/`xclip`/`xsel`/`wl-copy` clipboard helpers), and macOS support depends on the build-tagged termios split.

#### Scenario: TODO file states the Windows gap

- **WHEN** a reader opens `TODO.md` at the repo root
- **THEN** it states that Windows is unsupported and names the flock, termios prompt, and clipboard-helper gaps, plus the macOS termios-split dependency
