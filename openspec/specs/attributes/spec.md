# attributes

## Purpose

Defines how `kp` reads and writes entry attributes (KeePass fields), so long or multiline values such as base64-encoded secrets can be stored and retrieved without truncation.

## Requirements

### Requirement: `setattr -stdin` reads the complete standard input

When `kp setattr <entry/path> <key> -stdin` is used, the system SHALL read
standard input until end-of-file and use the entire content as the attribute
value. It SHALL preserve all bytes, including internal newlines and carriage
returns, so multiline values (for example base64 output wrapped at 76 columns)
are stored in full. The system SHALL remove at most one trailing line ending
(a single `LF` or `CRLF`) and SHALL otherwise leave the content unchanged.
An empty standard input SHALL produce an empty attribute value.

#### Scenario: Multiline base64 value is stored completely

- **WHEN** the user pipes wrapped base64 output (multiple 76-column lines) into `kp setattr work/account api_token -stdin`
- **THEN** the stored attribute contains every input line, with internal newlines preserved, and retrieving it returns the complete original content (plus the CLI's normal terminating newline)

#### Scenario: Long single-line value is not truncated

- **WHEN** the user pipes a single-line value larger than a typical line buffer (for example 1 MiB) into `kp setattr work/account api_token -stdin`
- **THEN** the stored attribute contains the entire value with no truncation

#### Scenario: One trailing line ending is removed

- **WHEN** piped input ends with exactly one `LF` or one `CRLF` line ending
- **THEN** that single trailing line ending is not part of the stored value, while internal newlines and any additional trailing newlines are preserved

#### Scenario: Protected multiline attribute

- **WHEN** the user pipes a multiline value into `kp setattr work/account api_token -stdin -p`
- **THEN** the value is stored protected and retrieves identically to the unprotected case

#### Scenario: Empty input stores an empty value

- **WHEN** the user pipes empty standard input into `kp setattr work/account api_token -stdin`
- **THEN** an attribute with an empty value is created or updated

### Requirement: stdin read failures abort the write

If reading standard input fails before end-of-file, the system SHALL report
an error and SHALL NOT save any change to the database. A partially read
value SHALL NOT be stored.

#### Scenario: Read error leaves the database unchanged

- **WHEN** reading the piped value fails partway through
- **THEN** the command exits with an error describing the read failure and the database is not modified

### Requirement: Existing attribute behavior is preserved

Values supplied directly as a command-line argument SHALL continue to be
stored as-is, and `kp attr <entry/path> -a <key>` SHALL return the stored
value unchanged. Reading passwords with `add -p` and `set -p` SHALL remain
single-line reads; this capability's full-stdin behavior applies only to
`setattr -stdin`.

#### Scenario: Direct value argument still works

- **WHEN** the user runs `kp setattr work/account api_token <value>` with a single shell-quoted argument
- **THEN** the attribute is created or updated with exactly that value

#### Scenario: Retrieval returns the stored content

- **WHEN** the user runs `kp attr work/account -a api_token --no-clipboard` for a stored multiline value
- **THEN** standard output contains the stored content unchanged, followed by the CLI's normal terminating newline

#### Scenario: Password stdin reads stay single-line

- **WHEN** the user runs `kp add work/account -u bob -p` or `kp set work/account -p` with input containing multiple lines
- **THEN** the password remains the first line, as before this change
