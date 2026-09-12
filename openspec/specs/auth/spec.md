# auth

## Purpose

Enables `kp` to open KeePass databases protected by a master password, a key file, or both, with environment-wins credential resolution and safe password handling.

## Requirements

### Requirement: Default authentication remains key-file-only

The system SHALL default to key-file-only authentication with the default key-file path when neither env vars nor flags are set, preserving today's behavior for existing key-file-only databases.

#### Scenario: Key-file-only database opens with defaults

- **WHEN** the user runs any `kp` command without setting `KEEPASS_AUTH_METHOD`, `KEEPASS_KEY_FILE`, `--auth-method`, or `--key-file` against a key-file-only database with a valid default key file
- **THEN** the database opens successfully exactly as before this change

#### Scenario: Password-protected database fails under default method

- **WHEN** the user runs any `kp` command with default settings against a password-protected database
- **THEN** the command fails with a clear authentication/decode error and does not modify the database

### Requirement: Auth method and key-file resolution with env-wins precedence

The system SHALL resolve the auth method as `KEEPASS_AUTH_METHOD` > `--auth-method` > default `keyfile`, and the key-file path as `KEEPASS_KEY_FILE` > `--key-file` > default `$HOME/.ssh/secrets.key`. `KEEPASS_AUTH_METHOD` accepts `password`, `keyfile`, and `both` (case-insensitive). The flags `--auth-method <password|keyfile|both>` and `--key-file <path>` SHALL be accepted in any argument position on every command that opens the database and stripped from command arguments. An invalid method value SHALL fail fast with a usage error before attempting to open the database.

#### Scenario: Env var selects password method

- **WHEN** `KEEPASS_AUTH_METHOD=password` is set and `KEEPASS_MASTER_PASSWORD` holds the correct password
- **THEN** all commands open the database using password credentials only

#### Scenario: Env var overrides CLI flag

- **WHEN** `KEEPASS_AUTH_METHOD=keyfile` is set and the invocation includes `--auth-method both`
- **THEN** the database is opened with key-file credentials only (the env var wins)

#### Scenario: Flag applies when env is unset

- **WHEN** `KEEPASS_AUTH_METHOD` is unset and the invocation includes `--auth-method password` with `KEEPASS_MASTER_PASSWORD` holding the correct password
- **THEN** the database is opened with password credentials only

#### Scenario: Flags accepted in any position

- **WHEN** the user places `--auth-method both` or `--key-file /path/to/key` before, among, or after other arguments (e.g. `kp --auth-method both pass work/gmail` or `kp pass work/gmail --auth-method both`)
- **THEN** the flags are recognized and stripped from command arguments in all positions

#### Scenario: Invalid method rejected

- **WHEN** the resolved method is not one of `password`, `keyfile`, or `both`
- **THEN** the command exits with an error describing the valid values and does not open the database

### Requirement: Master password sourcing with env-wins precedence and value-less flag

When the resolved method is `password` or `both`, the system SHALL obtain the master password from `KEEPASS_MASTER_PASSWORD` when set and non-empty; otherwise from `--master-password` when given; otherwise it SHALL fail with a clear error stating that a password is required but none was provided. `--master-password` SHALL NOT accept an inline value: only the bare form or the `--master-password -` form is valid, and any `=` value or consumed value SHALL be rejected with a usage error. When `--master-password` (bare or `-`) is given, the system SHALL read one line from stdin when stdin is not a TTY, or interactively prompt without echo when stdin is a TTY. There SHALL be no implicit prompt when neither source supplies a password. The system SHALL never print or log the password value (including in errors, usage, or debug output).

#### Scenario: Password taken from env var

- **WHEN** the resolved method requires a password and `KEEPASS_MASTER_PASSWORD` is set (even if `--master-password` is also given)
- **THEN** the database is opened using the env var value without reading stdin or prompting

#### Scenario: Flag supplies password from piped stdin

- **WHEN** the resolved method requires a password, `KEEPASS_MASTER_PASSWORD` is unset or empty, `--master-password` is given, and stdin is not a TTY
- **THEN** one line is read from stdin and used as the password

#### Scenario: Flag prompts on a TTY

- **WHEN** the resolved method requires a password, `KEEPASS_MASTER_PASSWORD` is unset or empty, `--master-password` is given, and stdin is a TTY
- **THEN** the user is prompted for the password without echo and the entered value is used

#### Scenario: Clear error when no password source is given

- **WHEN** the resolved method requires a password and neither `KEEPASS_MASTER_PASSWORD` nor `--master-password` supplies one
- **THEN** the command fails with an error stating a password is required and the database is not modified (no prompt is issued)

#### Scenario: Inline password value rejected

- **WHEN** the user passes `--master-password` with an inline value (e.g. `--master-password=secret`)
- **THEN** the command fails with a usage error and does not open the database

#### Scenario: Password never leaks into output

- **WHEN** any password-sourced open, stdin read, prompt, or failure occurs
- **THEN** no stdout, stderr, process listing, or log output contains the password value

### Requirement: Master password resolved before entry-data stdin

The system SHALL resolve the master password (env var or `--master-password` stdin/prompt read) before consuming stdin for entry data in `add -p`, `set -p`, and `setattr -stdin`. Combining `--master-password` via piped (non-TTY) stdin with entry-data stdin in a single invocation is unsupported and SHALL fail with a clear error directing the user to supply the master password via `KEEPASS_MASTER_PASSWORD` instead.

#### Scenario: Env password composes with entry-data stdin

- **WHEN** the user runs `kp add work/acct -u bob -p` with `KEEPASS_AUTH_METHOD=both` and the master password in `KEEPASS_MASTER_PASSWORD`, piping the entry password on stdin
- **THEN** the database opens with the env password and the piped input is consumed solely as the entry password

#### Scenario: Flag-plus-entry stdin conflict fails clearly

- **WHEN** the user runs an entry-data-stdin command (e.g. `kp set work/gmail -p`) with `--master-password` on non-TTY piped stdin and no `KEEPASS_MASTER_PASSWORD`
- **THEN** the command fails with an error stating the two stdin inputs conflict and the database is not modified

### Requirement: All commands honor the resolved credentials

Every command that opens the database (read commands `user`, `pass`, `show`, `ls`, `find`, `attr`, and write commands `add`, `set`, `setattr`, `rm`, plus `block`/`unblock`) SHALL open it with the single resolved method, key-file path, and password for that invocation.

#### Scenario: Read commands use password method

- **WHEN** the user runs `kp pass work/gmail`, `kp show work/gmail`, `kp ls`, `kp find gmail`, or `kp attr work/gmail` with `KEEPASS_AUTH_METHOD=password` and the correct `KEEPASS_MASTER_PASSWORD`
- **THEN** each command opens the password-protected database and behaves as today for its function

#### Scenario: Write commands use combined method

- **WHEN** the user runs `kp add`, `kp set`, `kp setattr`, or `kp rm` with `KEEPASS_AUTH_METHOD=both` and correct password plus key file
- **THEN** the command opens the combined-credential database, applies its change, and saves atomically
