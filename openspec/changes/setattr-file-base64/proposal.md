## Why

Passing secrets as command-line arguments is limited by the operating system's
argument-size and breaks on values such as SSH private keys, while the current
`setattr -stdin` path consumes standard input and is awkward to use from
scripts that already have a file. Storing file content as single-line base64 is
the common solution (`base64 -w 0`), but doing it manually is error-prone and
retrieval then requires an external decoder. `kp` should handle both directions
itself.

## What Changes

- **BREAKING**: remove `setattr ... -stdin` and add `setattr ... -file <path>`
  and `--file <path>` (plus the `-file=<path>`/`--file=<path>` forms). The named
  file is read and its content is stored as standard base64 on a single line
  with no whitespace, equivalent to `base64 -w 0`.
- Reject an empty file path and combining `-file` with a positional value;
  propagate file read errors without saving the database.
- Add `--decode` (accepted in any position) to `user`, `pass`, and `attr -a
  <key>` so the stored base64 value is decoded before printing or copying.
  Decoded bytes are emitted unchanged (no added newline) to support binary
  round-trips; whitespace inside the base64 is ignored and both padded and
  unpadded standard base64 are accepted.
- Update the package documentation, `kp help`, and `README.md`.
- Password input for `add -p` and `set -p` remains single-line and unchanged.

## Capabilities

### New Capabilities

<!-- None: the change modifies an existing capability only. -->

### Modified Capabilities

- `attributes`: replaces the `setattr -stdin` requirement with a `setattr
  -file/--file` base64 requirement and adds a `--decode` requirement for the
  single-value read commands.
- `auth`: narrows the master-password-before-entry-data-stdin requirement so it
  covers only `add -p` and `set -p`, since `setattr` no longer reads stdin.

## Impact

- Code: `src/kp.go` (`cmdSetAttr` argument parsing and file reading, new
  base64 helpers, `cmdShowField`/`cmdAttr` decode path, `run()` stdin-conflict
  detection, usage text, package doc).
- Docs: `README.md`, `CHANGELOG.md`.
- CLI: `-stdin` is removed; `-file`/`--file` and `--decode` are new. No change
  to the `.kdbx` format, authentication, or dependencies.
