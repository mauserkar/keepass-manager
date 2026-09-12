## 1. Portability split (platform-support: darwin compiles)

- [x] 1.1 Create `src/termios_linux.go` with `//go:build linux` holding the Linux ioctl helpers (`TCGETS`/`TCSETS`) and verify `go build ./...` from `src/` still succeeds on Linux.
- [x] 1.2 Create `src/termios_darwin.go` with `//go:build darwin` holding the darwin equivalents (`TIOCGETA`/`TIOCSETA`) and verify `GOOS=darwin GOARCH=amd64 CGO_ENABLED=0 go build ./...` and `GOOS=darwin GOARCH=arm64 CGO_ENABLED=0 go build ./...` from `src/` both succeed.
- [x] 1.3 Remove the Linux-only ioctl code from `src/kp.go` so it is platform-neutral with unchanged `isTerminal()`/`promptPassword()` behavior, and verify `gofmt -l .` (empty), `go vet ./...`, and `go build ./...` from `src/` all pass.

## 2. CI workflow (release-pipeline: CI verification)

- [x] 2.1 Create `.github/workflows/ci.yml` running on push and pull_request with `actions/setup-go` using `go-version-file: src/go.mod`, and verify the YAML triggers and setup step match the spec.
- [x] 2.2 Add `gofmt -l .` (fail on output), `go vet ./...`, and `go build ./...` steps with `working-directory: src/` and no test step, and verify each command mirrors the spec exactly.

## 3. Release workflow (release-pipeline: tag release + version stamping)

- [x] 3.1 Create `.github/workflows/release.yml` triggered on `v*` tags with a 4-combination matrix (`linux`/`darwin` × `amd64`/`arm64`), `CGO_ENABLED=0`, and `-ldflags "-X main.version=${{ github.ref_name }}"`, and verify the trigger, matrix, and ldflags in the YAML.
- [x] 3.2 Wire publishing of deterministically named assets (`kp_<version>_<os>_<arch>`) to the tag's GitHub Release using only official actions and the implicit `GITHUB_TOKEN`, and verify no other secrets are referenced and asset names include version, OS, and arch.
- [x] 3.3 Verify a locally built version-stamped binary (`go build -ldflags "-X main.version=v9.9.9-test"`) prints `v9.9.9-test` via `kp version` without database access.

## 4. TODO file (platform-support: portability gap)

- [x] 4.1 Create repo-root `TODO.md` stating Windows is unsupported (`syscall.Flock` locking, termios no-echo prompt, clipboard helpers) and that macOS depends on the termios split, and verify all four points are present in the file.

## 5. Final verification

- [x] 5.1 Run the full local gate from `src/` (`gofmt -l .` empty, `go vet ./...`, `go build ./...`, plus all four `GOOS`/`GOARCH` cross-builds with `CGO_ENABLED=0`) and verify everything passes with no committed secrets and no runtime network requirement.
