## Why

The `kp` CLI has no automated build verification and no distribution mechanism: every binary is built by hand on Linux, and the code does not compile on macOS because the no-echo password prompt uses Linux-only `syscall.TCGETS`/`TCSETS`. A GitHub Actions CI/CD pipeline plus the minimal portability split unblocks trusted multi-platform releases.

## What Changes

- Add a CI workflow (`.github/workflows/ci.yml`) that runs on push and pull_request: set up Go from `src/go.mod`, then from `src/` run `gofmt -l .` (fail on output), `go vet ./...`, and `go build ./...`.
- Add a release workflow (`.github/workflows/release.yml`) triggered on tags matching `v*`: build `linux`/`darwin` × `amd64`/`arm64` with `CGO_ENABLED=0`, stamp `-ldflags "-X main.version=<tag>"`, and publish the binaries to the GitHub Release for that tag under deterministic names (e.g. `kp_<version>_<os>_<arch>`).
- Split Linux-only termios code out of `src/kp.go` into build-tagged files (e.g. `termios_linux.go` with `//go:build linux`, `termios_darwin.go` with `//go:build darwin`) so darwin builds compile; `kp.go` stays platform-neutral. `syscall.Flock` needs no split (exists on both).
- Add a repo-root `TODO.md` documenting the remaining portability gap (Windows unsupported).
- No runtime behavior change on Linux; no new subcommands or flags.

## Capabilities

### New Capabilities

- `release-pipeline`: CI verification and tag-triggered multi-platform release publishing of `kp` binaries via GitHub Actions and GitHub Releases.
- `platform-support`: platform-specific build support for `kp` (build-tagged termios split so darwin compiles; documented Windows gap via `TODO.md`).

### Modified Capabilities

- None. Existing `auth` and `db-protection` requirements are unchanged; the in-flight `version` capability (change `add-version-flag`) is reused as-is for version stamping but not modified.

## Impact

- New files: `.github/workflows/ci.yml`, `.github/workflows/release.yml`, `src/termios_linux.go`, `src/termios_darwin.go`, `TODO.md` (repo root). Modified: `src/kp.go` (move platform-specific helpers out, keep behavior).
- Systems: GitHub Actions runners (ubuntu/macos for CI; release matrix builds); GitHub Releases as the publish target using the implicit `GITHUB_TOKEN`.
- Dependencies: `actions/setup-go` reading the Go version from `src/go.mod` (Go 1.26.5, `gokeepasslib/v3 v3.5.1`); only standard/official actions.
- No network access required at runtime; no secrets committed.
