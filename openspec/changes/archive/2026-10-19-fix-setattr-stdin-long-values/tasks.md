## 1. Implementation

- [x] 1.1 Add a `readStdinAll() (string, error)` helper in `src/kp.go` that reads to EOF from the shared `stdinReader` with `io.ReadAll`, then removes at most one trailing line ending (one `LF`, or one `LF` preceded by `CR`); verify with `gofmt -l .` and `go build ./...` from `src/`.
- [x] 1.2 Replace the `readStdinLine()` call in `cmdSetAttr`'s `fromStdin` branch with `readStdinAll()` and return `could not read value from stdin: <err>` on failure before `openDBLocked`; verify `go vet ./...` and `go build ./...` pass from `src/`.

## 2. Documentation

- [x] 2.1 Update the package doc comment and `printUsage()` text so `setattr ... -stdin` states that the whole of stdin is read (multiline preserved) and that interactive input ends with `Ctrl-D`; verify both strings appear in `kp help` output.
- [x] 2.2 Update the `setattr` section of `README.md` with the new `-stdin` semantics and a wrapped-base64 example using `base64 file | kp setattr ... -stdin`; verify the rendered instructions match the implemented behavior.
- [x] 2.3 Add a `### Fixed` entry under `## [Unreleased]` in `CHANGELOG.md` describing the multiline/long `setattr -stdin` truncation fix; verify the section and entry are present.

## 3. Regression Verification

- [x] 3.1 Using a temporary key-file database, pipe wrapped base64 (`head -c 4096 /dev/urandom | base64`, default 76-column wrapping) into `kp setattr <entry> token -stdin`, then run `kp attr <entry> -a token --no-clipboard` and confirm with `cmp` that the output equals the input plus one terminating newline.
- [x] 3.2 Repeat 3.1 with `-p` (protected) and with a 1 MiB single-line value, confirming byte-exact round-trips for both.
- [x] 3.3 Verify normalization: input with one trailing `LF` and one with a trailing `CRLF` lose only that line ending; internal blank lines and an extra trailing blank line are preserved; empty stdin stores an empty attribute value.
- [x] 3.4 Verify unchanged behavior: a directly quoted single-argument value is stored as-is, and `add -p` / `set -p` with multiline stdin still store only the first line.
- [x] 3.5 Run `make check` (or `gofmt -l .`, `go vet ./...`, `go build ./...` from `src/`) and confirm all checks pass.
