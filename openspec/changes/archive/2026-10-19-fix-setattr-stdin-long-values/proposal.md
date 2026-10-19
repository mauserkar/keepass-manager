## Why

`kp setattr <entry/path> <key> -stdin` stores only the first line of standard
input because it calls the single-line password reader (`readStdinLine`).
Long values are commonly produced by `base64`, whose default output wraps at
76 columns, so piping a base64 value into `-stdin` silently truncates it to
the first line and the stored attribute is corrupt/incomplete. The same
truncation affects any long value that contains line breaks.

## What Changes

- Make `setattr -stdin` read the complete standard input instead of one line:
  internal newlines are preserved and only one trailing line ending (LF or
  CRLF) is removed.
- Propagate stdin read errors instead of silently storing a partial/empty
  value.
- Keep `add -p` and `set -p` password reads single-line: passwords are not
  affected by this change.
- Document that `-stdin` is the supported path for long/multiline values,
  since passing very long values as a command-line argument is bounded by the
  operating system's argument-size limit.

## Capabilities

### New Capabilities

- `attributes`: reading and writing entry attributes/fields, including
  `kp attr` retrieval and `kp setattr` creation/update, with `-stdin` reading
  the full input stream.

### Modified Capabilities

<!-- None: no existing capability's requirements change. -->

## Impact

- Code: `src/kp.go` (`cmdSetAttr`, new full-stdin helper; shared
  `stdinReader` is reused so buffered bytes are not lost).
- Docs: package doc comment, `printUsage()`, `README.md`, `CHANGELOG.md`.
- No changes to the `.kdbx` format, CLI flags, auth behavior, password stdin
  handling, or dependencies.
