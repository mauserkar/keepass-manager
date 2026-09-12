## 1. Version interface

- [x] 1.1 Add a package-level `var version = "dev"` to `src/kp.go` and a `version`/`-v`/`--version` case to the `run()` dispatch that prints the version to stdout and returns nil before auth resolution and DB access
- [x] 1.2 Add `version` and the `--version`/`-v` flags to `printUsage()` and to the package doc comment, and verify `kp help` lists them (version: discoverability)

## 2. Verification and docs

- [x] 2.1 From `src/` with `/usr/local/go/bin/go`, run `go build -o kp .`, `go vet ./...`, and `gofmt -l .` (clean), then verify `kp version`, `kp --version`, and `kp -v` each print `dev` and exit 0 with no DB/credentials configured (version: reporting interface)
- [x] 2.2 Verify build-time injection: `go build -ldflags "-X main.version=1.2.3" -o kp .` and confirm `kp version` prints `1.2.3` (version: reporting interface)
- [x] 2.3 Add a short version/build note to root `README.md` and verify the documented commands and flags match the implementation
