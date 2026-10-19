## Context

See `proposal.md` for motivation and `specs/attributes/spec.md` for the
required behavior.

Current implementation in `src/kp.go`:

- A single package-level `stdinReader = bufio.NewReader(os.Stdin)` is shared by
  every stdin read: the master password (`--master-password`) and entry data.
  Sharing it prevents bytes already buffered by one read from being lost
  before the next.
- `readStdinLine()` reads exactly one line with
  `ReadString('\n')` and strips trailing `CR`/`LF`. It is correct for
  passwords and for `--master-password`.
- `cmdSetAttr` uses `readStdinLine()` for `-stdin`, so only the first line of
  piped input is stored. The returned error is discarded.
- `run()` already rejects `--master-password` on non-TTY stdin combined with
  entry-data stdin when `KEEPASS_MASTER_PASSWORD` is unset, so no two
  consumers compete for a piped stream in the supported cases.
- The project has no test suite; CI runs `gofmt`, `go vet`, and
  `go build` from `src/`.

## Goals / Non-Goals

**Goals:**

- `setattr -stdin` stores the complete stream, preserving internal line
  breaks, so wrapped base64 and other multiline values round-trip.
- Read failures abort the command before the database is locked or saved.
- One predictable normalization rule for the trailing line ending.

**Non-Goals:**

- Changing `add -p` / `set -p` password input (still one line).
- Changing `--master-password` stdin/prompt handling.
- Raising the OS limit on argument length; `-stdin` remains the recommended
  path for long values.
- Adding an automated test suite (none exists in this repo).

## Decisions

### Read all of stdin with `io.ReadAll` on the shared reader

Add `readStdinAll()` that calls `io.ReadAll(stdinReader)` and then normalizes
the trailing line ending. Using the shared `stdinReader` (rather than
`os.Stdin` directly) preserves any bytes already buffered when a master
password was read earlier in the same invocation.

Alternatives considered:

- `bufio.Scanner` with a large buffer: still needs explicit buffer growth and
  makes preserving exact bytes/newlines less direct.
- Reading only in `cmdSetAttr` from `os.Stdin`: would bypass `stdinReader` and
  could lose buffered bytes.

### Strip exactly one trailing line ending

After reading, remove a single trailing `LF`, or a single trailing `CRLF`
(remove the `LF`, then a preceding `CR`). Do not reuse
`strings.TrimRight(s, "\r\n")`, which deletes every trailing CR/LF and would
silently drop intentionally trailing blank lines. A value that does not end
in a newline is stored exactly as read; empty input stores an empty value.

### Propagate read errors

`readStdinAll()` returns `(string, error)` and `cmdSetAttr` returns
`fmt.Errorf("could not read value from stdin: %w", err)` on failure. The read
continues to happen before `openDBLocked`, so a failed read cannot leave a
modified database or stray lock.

### Keep line-based reads for secrets

`readStdinLine` stays unchanged and is still used for the master password and
for `add -p` / `set -p`. Only `setattr -stdin` switches to full-stream mode.

### Document the EOF semantics

Because `-stdin` now reads to EOF, interactive use must terminate input with
`Ctrl-D`. Package doc, `printUsage()`, and `README.md` will state that the
value is read from all of stdin and that multiline content is preserved.

## Risks / Trade-offs

- [Interactive `-stdin` blocks until EOF] → Document the `Ctrl-D`
  requirement; piped/heredoc usage (the reason for this fix) is unaffected.
- [Whole input is held in memory] → Acceptable: attributes are small relative
  to the database, which gokeepasslib already loads entirely, and the previous
  reader also accumulated the full line in memory.
- [One intentional trailing newline is dropped] → This is the conventional
  behavior for `$(...)`-style input and is explicitly specified; additional
  trailing newlines are preserved.
- [No automated regression coverage] → Verify manually with a temporary
  database as described in `tasks.md`; CI still enforces formatting, vet, and
  build.

## Migration Plan

No data-format or CLI-compatibility migration. Rollback is a code revert;
databases written by the fixed version remain valid for older versions.
