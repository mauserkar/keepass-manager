## MODIFIED Requirements

### Requirement: Existing attribute behavior is preserved

Values supplied directly as a command-line argument SHALL continue to be
stored as-is, and `kp attr <entry/path> -a <key>` SHALL return the stored
value unchanged. Reading passwords with `add -p` and `set -p` SHALL remain
single-line reads.

#### Scenario: Direct value argument still works

- **WHEN** the user runs `kp setattr work/account api_token <value>` with a single shell-quoted argument
- **THEN** the attribute is created or updated with exactly that value

#### Scenario: Retrieval returns the stored content

- **WHEN** the user runs `kp attr work/account -a api_token --no-clipboard` for a stored value
- **THEN** standard output contains the stored content unchanged, followed by the CLI's normal terminating newline

#### Scenario: Password stdin reads stay single-line

- **WHEN** the user runs `kp add work/account -u bob -p` or `kp set work/account -p` with input containing multiple lines
- **THEN** the password remains the first line, as before this change

## ADDED Requirements

### Requirement: `setattr -file` stores file content as single-line base64

When `kp setattr <entry/path> <key> -file <path>` (or `--file <path>`) is used,
the system SHALL read the named file and store its complete content as standard
base64 on a single line with no whitespace, equivalent to `base64 -w 0`. The
system SHALL reject an empty file path and SHALL reject combining `-file` with a
positional value. It SHALL propagate file read errors and SHALL NOT save a
partial or empty value.

#### Scenario: Binary file is stored as single-line base64

- **WHEN** the user runs `kp setattr work/account ssh_key -file ~/.ssh/id_ed25519`
- **THEN** the stored attribute is the standard base64 encoding of the file, contains no whitespace or line breaks, and is byte-identical to the output of `base64 -w 0 ~/.ssh/id_ed25519`

#### Scenario: Long file is not truncated

- **WHEN** the user stores a file larger than a typical line buffer (for example 1 MiB) with `-file`
- **THEN** the stored attribute encodes the entire file with no truncation

#### Scenario: Protected file value

- **WHEN** the user runs `kp setattr work/account ssh_key -file key.pem -p`
- **THEN** the base64 value is stored protected and retrieves identically to the unprotected case

#### Scenario: Empty file stores an empty value

- **WHEN** the user runs `-file` with a zero-byte file
- **THEN** an attribute with an empty value is created or updated

#### Scenario: File flag validation

- **WHEN** the user passes `-file` without a path, or combines `-file <path>` with a positional value
- **THEN** the command fails with a clear error and the database is not modified

#### Scenario: Removed `-stdin` form is rejected

- **WHEN** the user runs `kp setattr work/account api_token -stdin`
- **THEN** the command fails with a clear error pointing at `-file`, standard input is not consumed, and the database is not modified

#### Scenario: Both flag spellings are accepted

- **WHEN** the user runs `-file <path>`, `--file <path>`, `-file=<path>`, or `--file=<path>`
- **THEN** the file is read and stored as single-line base64 in every form

### Requirement: file read failures abort the write

If reading the file named by `-file`/`--file` fails, the system SHALL report an
error and SHALL NOT save any change to the database. A partial value SHALL NOT
be stored.

#### Scenario: Missing file leaves the database unchanged

- **WHEN** the user passes a path that cannot be read
- **THEN** the command exits with an error describing the failure and the database is not modified

### Requirement: `--decode` returns the original base64-encoded bytes

The system SHALL accept `--decode` in any position on `kp user`, `kp pass`, and
`kp attr -a <key>`. It SHALL decode the stored value from standard base64
before printing or copying it, ignoring whitespace and accepting padded or
unpadded input. Decoded bytes SHALL be emitted unchanged, without an added
newline. An invalid base64 value SHALL produce an error instead of output.
On `kp attr` without `-a`, `--decode` SHALL be rejected.

#### Scenario: File round-trip is byte-identical

- **WHEN** a file is stored with `kp setattr work/account ssh_key -file key.pem` and later retrieved with `kp attr work/account -a ssh_key --decode --no-clipboard > out`
- **THEN** `out` is byte-identical to `key.pem`

#### Scenario: Decoding wrapped base64

- **WHEN** the stored value contains base64 wrapped with newlines or spaces
- **THEN** `--decode` ignores that whitespace and returns the correct decoded bytes

#### Scenario: Decoding the password

- **WHEN** the password was stored as base64 and the user runs `kp pass work/account --decode --no-clipboard`
- **THEN** the decoded bytes are written to standard output without an added newline

#### Scenario: Invalid base64 is reported

- **WHEN** the stored value is not valid base64 and `--decode` is requested
- **THEN** the command exits with an error and prints no value

#### Scenario: `--decode` without an attribute key

- **WHEN** the user runs `kp attr work/account --decode` without `-a`
- **THEN** the command fails with an error explaining that `--decode` requires `-a <key>`

## REMOVED Requirements

### Requirement: `setattr -stdin` reads the complete standard input

**Reason**: Replaced by `setattr -file`/`--file`, which stores file content as
single-line base64 and does not consume standard input.

**Migration**: Run `kp setattr <entry> <key> -file <path>` instead of piping
into `-stdin`; use `kp attr <entry> -a <key> --decode` (or
`kp pass <entry> --decode`) to recover the original bytes.

### Requirement: stdin read failures abort the write

**Reason**: `setattr` no longer reads entry data from standard input, so there
is no stdin read to fail. File read failures are covered by the replacement
requirement.

**Migration**: No action needed; file read failures are reported by the new
`-file` behavior and still abort without saving.
