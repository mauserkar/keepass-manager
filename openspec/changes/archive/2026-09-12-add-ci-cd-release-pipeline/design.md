## Context

See `proposal.md` (Why) for motivation. Current state: the Go module lives in `src/` (module `kp`, Go 1.26.5, `gokeepasslib/v3 v3.5.1`); the entire CLI is the single file `src/kp.go`. There is no CI, no Makefile, and no test suite. `var version = "dev"` is stamped via `-ldflags "-X main.version=<value>"` (see in-flight change `add-version-flag`, reused as-is). The blockers for multi-platform releases are: (1) no automation, and (2) `isTerminal()`/`promptPassword()` in `kp.go` use Linux-only `syscall.TCGETS`/`TCSETS`, so darwin does not compile. `syscall.Flock` exists on both linux and darwin (no split needed); clipboard helpers already shell out to `pbcopy` on macOS. Remote is `git@github.com:mauserkar/keepass-manager.git`, so GitHub Actions + GitHub Releases is the natural target.

## Goals / Non-Goals

**Goals:**

- Verify every push/PR with format, vet, and build checks pinned to the `src/go.mod` toolchain.
- Publish version-stamped `linux`/`darwin` × `amd64`/`arm64` binaries to GitHub Releases on `v*` tags.
- Make darwin compile with zero Linux behavior change via a minimal build-tag split.

**Non-Goals:**

- Windows support (still out; recorded in `TODO.md`).
- Code-signing/notarization of macOS binaries.
- Test suite, linting beyond `gofmt`/`go vet`, Docker/registry deployment.

## Decisions

- **CI workflow (`.github/workflows/ci.yml`, `on: [push, pull_request]`)**: single job on `ubuntu-latest`; `actions/checkout`, then `actions/setup-go` with `go-version-file: src/go.mod` so the toolchain tracks `go.mod` (1.26.5); steps run with `working-directory: src/`: `gofmt -l .` gated to fail on non-empty output, `go vet ./...`, `go build ./...`. Alternative (matrix CI over both OSes) rejected: release matrix already proves darwin compiles; keeping CI on one runner is faster and simpler. No test step — none exists and inventing one would fail.
- **Release workflow (`.github/workflows/release.yml`, `on: push tags `v*`)**: matrix job (`os: [linux, darwin]`, `arch: [amd64, arm64]`, `CGO_ENABLED=0`) building from `src/` with `-ldflags "-X main.version=${{ github.ref_name }}"`; deterministic asset names `kp_<version>_<os>_<arch>`; publish via an official release action (e.g. `softprops/action-gh-release` or `actions/upload-release-asset` + `actions/create-release`) with the implicit `GITHUB_TOKEN`. Alternative (goreleaser) rejected: heavier dependency for 4 static binaries; plain `go build` matrix is transparent and matches the documented link-time stamping. "Deploy" means binary publishing only — no server, registry, or container.
- **Termios split**: move the ioctl constants/helpers behind the build-tag pair `termios_linux.go` (`//go:build linux`, `TCGETS`/`TCSETS`) and `termios_darwin.go` (`//go:build darwin`, `TIOCGETA`/`TIOCSETA`), keeping `isTerminal()`/`promptPassword()` signatures and `kp.go` platform-neutral. Alternative (third-party `golang.org/x/term` or `x/sys`) rejected: adds a dependency for ~20 lines of ioctl code and changes the auth prompt path the `auth` spec pins down; raw-syscall split is the smallest diff that unblocks darwin. `Flock` intentionally untouched (portable across linux/darwin).
- **`TODO.md` (repo root)**: short file stating Windows is unsupported and why (`syscall.Flock` locking, termios no-echo prompt, `pbcopy`/`xclip`/`xsel`/`wl-copy` clipboard helpers), plus that macOS support depends on this change's termios split. Alternative (tracking issue only) rejected: the requirement asks for a repo-root file so the gap is visible to anyone downloading a binary.

## Risks / Trade-offs

- [Risk] macOS binaries are unsigned/unnotarized → Gatekeeper warnings on first run → Mitigation: documented in `TODO.md`/release notes as known limitation; signing is an explicit non-goal.
- [Risk] `actions/setup-go` resolving a different patch version than local `/usr/local/go/bin/go` → Mitigation: version is pinned by `src/go.mod` (`go-version-file`), the single source of truth.
- [Risk] Cross-compiled darwin binary cannot be smoke-tested on a linux-only runner → Mitigation: release matrix builds each pair natively where feasible, or at minimum compile-checks darwin via `GOOS` cross-build; behavior risk is confined to the tiny termios shim.
- [Trade-off] Raw `syscall` ioctl instead of `x/term`: less portable long-term (Windows still excluded) but zero new dependencies and minimal review surface.

## Migration Plan

1. Merge the two workflows + termios split + `TODO.md`; tag `v*` to cut the first release.
2. Rollback: delete the tag/release or revert the workflow files; no data migration involved (no `.kdbx` format change, sentinel/lock behavior untouched).

## Open Questions

- None. Trigger pattern (`v*`), publish target (GitHub Releases + `GITHUB_TOKEN`), 4-combination matrix, and `TODO.md` location (repo root) are confirmed decisions.
