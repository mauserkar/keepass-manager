# Design

## Context

See `proposal.md` for motivation. The current `src/kp.go` already has a shared
`bufio.Reader` over stdin, single-line readers for passwords, and a `setattr`
parser that accepts one positional value plus flags (`-p`, formerly `-stdin`).
Read commands (`user`, `pass`, `attr -a`) share a single output path that either
prints to stdout or copies to the clipboard. CI runs only `gofmt`, `go vet`, and
`go build`; there is no test suite.

## Goals / Non-Goals

**Goals:**

- Store a file's bytes as standard single-line base64 without spawning
  `base64`, so `kp` works without external tools.
- Make the inverse operation available on every single-value read command with
  a predictable, byte-exact result suitable for binary files.
- Keep the write path atomic and error-safe: never save when the file cannot be
  read.

**Non-Goals:**

- Changing `add -p`/`set -p` password input or `--master-password` handling.
- Keeping `-stdin` as an alias: the change is an explicit replacement.
- Adding encryption beyond KeePass's existing protected-field mechanism.
- Adding tests to the repository; verification stays manual and CI-driven.

## Decisions

### Encode with `encoding/base64.StdEncoding` from `os.ReadFile`

`setattr -file` reads the whole file (the database is already loaded fully in
memory) and uses `base64.StdEncoding.EncodeToString`, which emits padded
standard base64 with no line breaks — exactly the `base64 -w 0` result.
Alternatives: piping through `exec.Command("base64", "-w", "0")` adds a process,
a runtime dependency, and cross-platform `-w` differences; a streaming encoder
would complicate storing a single attribute value.

### Decode leniently, emit exactly

`--decode` strips all Unicode whitespace first, then tries standard padded
base64 and falls back to unpadded (`RawStdEncoding`). This accepts values
written by `-file` as well as base64 produced by default `base64` wrapping.
Decoded bytes are written with `os.Stdout.Write`, not `fmt.Println`, so binary
files round-trip and no trailing newline is invented. Clipboard output still
receives the decoded string when a graphical environment is available; only
`--no-clipboard` guarantees stdout.

### Keep flag parsing local to each command

`--file`/`-file` is parsed by `cmdSetAttr` and `--decode` by
`takeDecode` in `cmdShowField`/`cmdAttr`, mirroring the existing
`--no-clipboard` pattern. This keeps the tokens scoped: `add`/`set` still reject
unknown options instead of silently accepting read-only flags. `--decode` on
`attr` without `-a` is rejected before opening the database.

### Remove the stdin path entirely

`readStdinAll`, the `io` import, and the `setattr` branch of the
`needsEntryStdin` check in `run()` are deleted. Nothing else reads entry data
from stdin except `add -p`/`set -p`, so the master-password/stdin conflict check
becomes simpler rather than acquiring a new exception. This narrowing is
reflected in the `auth` capability delta alongside the `attributes` delta.

## Risks / Trade-offs

- [Breaking CLI change: scripts using `-stdin` stop working] → Document the
  replacement in README/CHANGELOG and return a clear unknown-option error; the
  release notes mark it as breaking.
- [Base64 inflates stored size by ~33%] → Acceptable for KeePass fields;
  the alternative (binary in XML) is not supported by the format.
- [A value starting with `-file=` cannot be stored positionally] → Same
  pre-existing limitation as any flag-looking value; users can pass such values
  via a file instead.
- [`--decode` on non-base64 data fails] → Intentional; it must not print a
  misleading value. The error names the invalid base64 condition.
- [No automated regression tests] → Verify manually with a temporary database
  and `cmp`, as listed in `tasks.md`.

## Migration Plan

Release as a breaking CLI change. No database migration: values written by
`-file` are ordinary KeePass fields and remain readable by older `kp` versions
(as base64 text). Rollback is a code revert; data written with `-file` is not
reversible automatically unless `--decode` is used first.
