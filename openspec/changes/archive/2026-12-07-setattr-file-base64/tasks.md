# Tasks

## 1. File storage and base64 helpers

- [x] 1.1 Add `readFileBase64(path)` using `os.ReadFile` + `base64.StdEncoding.EncodeToString` and a lenient `decodeBase64(value)` helper (strip whitespace, accept padded/unpadded standard base64) in `src/kp.go`; verify `gofmt -l .`, `go vet ./...`, and `go build ./...` pass from `src/`.
- [x] 1.2 Replace the `setattr` `-stdin` branch with `-file`/`--file` parsing, including `-file=<path>`/`--file=<path>`, empty-path rejection, `-file` + positional-value rejection, and file-read error propagation before `openDBLocked`; verify each error case exits non-zero and leaves the database untouched.
- [x] 1.3 Delete `readStdinAll`, the `io` import, and the `setattr` case in `run()`'s `needsEntryStdin`; verify `rg 'stdin|readStdinAll' src/kp.go` no longer references `setattr -stdin` and the build still passes.

## 2. Decoding on read commands

- [x] 2.1 Add a `takeDecode` helper and wire `--decode` into `cmdShowField` (`user`, `pass`) and `cmdAttr -a`, emitting decoded bytes with `os.Stdout.Write` when printing and copying the decoded string when using the clipboard; verify `gofmt`, `go vet`, and `go build` pass.
- [x] 2.2 Reject `--decode` on `attr` without `-a` before opening the database and surface invalid base64 as an error with no output; verify both error paths exit non-zero with the documented messages.

## 3. Documentation

- [x] 3.1 Update the package doc comment and `printUsage()` for `-file`/`--file` and `--decode`; verify `kp help` shows the new options and no longer mentions `-stdin`.
- [x] 3.2 Update `README.md` usage, `--decode` explanation, `setattr` section, and the long-value example; verify every documented command matches the implemented flags.
- [x] 3.3 Add the release entry under `## [2.0.0] - 2026-12-07` in `CHANGELOG.md`, noting the breaking removal of `-stdin` and the new `-file`/`--decode` options, with `VERSION` bumped to 2.0.0; verify the entry is present.

## 4. End-to-end verification

- [x] 4.1 With a temporary key-file database, store a small binary file via `-file` and confirm with `cmp` that `attr -a <key> --decode --no-clipboard` reproduces the original bytes exactly.
- [x] 4.2 Repeat 4.1 with `-p` (protected) and with a 1 MiB file, and confirm the stored value is single-line base64 with no whitespace.
- [x] 4.3 Verify `--file` and both `=` forms behave like `-file`, `--decode` ignores wrapped base64, `attr --decode` without `-a` errors, and `add -p`/`set -p` still store only the first line.
- [x] 4.4 Run `make check` (or `gofmt -l .`, `go vet ./...`, `go build ./...` from `src/`) and confirm all checks pass.

## Workflow follow-up

- Archiving is intentionally not run yet; `openspec archive setattr-file-base64`
  remains pending and is handled separately once the change is committed.
- Verify `openspec/specs/attributes/spec.md` no longer contains `-stdin` requirements
  when the change is archived.
