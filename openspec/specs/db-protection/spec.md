# db-protection

## Purpose

Provides `block` and `unblock` commands implementing a cooperative access block: while a `<db>.blocked` sentinel file exists next to the database, `kp` refuses to open it until `unblock` removes the sentinel.

## Requirements

### Requirement: `block` command creates the access block

`kp block` SHALL resolve auth exactly as other commands (env-wins method, key-file path, and password). If `<db>.blocked` already exists, it SHALL fail with a clear "database is already blocked" error. Otherwise it SHALL open the database with the resolved credentials to verify them; on failure it SHALL fail with an authentication error and NOT create the sentinel. On success it SHALL create `<db>.blocked` with mode 0600 atomically (`O_CREATE|O_EXCL`). It SHALL NOT modify the `.kdbx` file or its credentials, and SHALL NOT read or write entry data.

#### Scenario: Block a healthy database

- **WHEN** the user runs `kp block` with credentials that open the database and no sentinel exists
- **THEN** `<db>.blocked` is created with mode 0600 and the `.kdbx` file is byte-identical to before

#### Scenario: Block is idempotent-safe (already blocked)

- **WHEN** the user runs `kp block` while `<db>.blocked` already exists
- **THEN** the command fails with a "database is already blocked" error and neither the sentinel nor the `.kdbx` is modified

#### Scenario: Block with wrong credentials creates nothing

- **WHEN** the user runs `kp block` with credentials that cannot open the database
- **THEN** the command fails with an authentication error and no sentinel is created

### Requirement: `unblock` command removes the access block

`kp unblock` SHALL resolve auth exactly as other commands. If `<db>.blocked` does not exist, it SHALL fail with a clear "database is not blocked" error. Otherwise it SHALL open the database with the resolved credentials — bypassing the blocked check — to verify them; on failure it SHALL fail with an authentication error and leave the sentinel in place. On success it SHALL remove `<db>.blocked`. It SHALL NOT modify the `.kdbx` file or its credentials, and SHALL NOT read or write entry data.

#### Scenario: Unblock restores access

- **WHEN** the user runs `kp unblock` with credentials that open the database while `<db>.blocked` exists
- **THEN** the sentinel is removed, subsequent commands work again, and the `.kdbx` file is byte-identical to before

#### Scenario: Unblock when not blocked

- **WHEN** the user runs `kp unblock` while `<db>.blocked` does not exist
- **THEN** the command fails with a "database is not blocked" error and the `.kdbx` is not modified

#### Scenario: Unblock with wrong credentials keeps the block

- **WHEN** the user runs `kp unblock` with credentials that cannot open the database
- **THEN** the command fails with an authentication error and `<db>.blocked` remains in place

### Requirement: Blocked databases refuse all commands except `unblock`

Every command that opens the database (`user`, `pass`, `show`, `ls`, `find`, `attr`, `add`, `set`, `setattr`, `rm`, `block`) SHALL first check for `<db>.blocked` and, when present, fail with a clear error stating the database is blocked and directing the user to run `kp unblock`, without opening the database. `unblock` is the only command that bypasses this check.

#### Scenario: Read commands refused while blocked

- **WHEN** `<db>.blocked` exists and the user runs `kp pass work/gmail`, `kp show work/gmail`, `kp ls`, `kp find gmail`, or `kp attr work/gmail`
- **THEN** each command fails with the blocked error and does not open the database

#### Scenario: Write commands refused while blocked

- **WHEN** `<db>.blocked` exists and the user runs `kp add`, `kp set`, `kp setattr`, or `kp rm`
- **THEN** each command fails with the blocked error and the `.kdbx` is not modified

#### Scenario: Unblock bypasses the check

- **WHEN** `<db>.blocked` exists and the user runs `kp unblock` with correct credentials
- **THEN** the command opens the database for credential verification and removes the sentinel

### Requirement: Access block is a cooperative lock

The access block SHALL be enforced only by `kp` itself via the `<db>.blocked` sentinel file. Deleting the sentinel by any other means lifts the block. This limitation SHALL be documented in usage/docs as a non-security boundary.

#### Scenario: Manual sentinel removal lifts the block

- **WHEN** `<db>.blocked` is deleted outside `kp` (e.g. `rm <db>.blocked`)
- **THEN** subsequent `kp` commands open the database normally again

### Requirement: `block` and `unblock` are discoverable via dispatch and usage

The `block` and `unblock` commands SHALL be dispatched by the `run()` command switch and documented in `printUsage()` alongside the existing subcommands, together with the `--auth-method`, `--key-file`, and `--master-password` flags.

#### Scenario: Help lists block, unblock, and auth flags

- **WHEN** the user runs `kp help`, `kp -h`, or `kp --help`
- **THEN** the usage output includes `block` and `unblock` with a one-line description of each, plus the three auth flags

#### Scenario: Unknown command still errors

- **WHEN** the user runs an unrecognized subcommand
- **THEN** usage is printed and the command fails with an unknown-command error (unchanged behavior)
