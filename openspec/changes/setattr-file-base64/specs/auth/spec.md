## MODIFIED Requirements

### Requirement: Master password resolved before entry-data stdin

The system SHALL resolve the master password (env var or `--master-password` stdin/prompt read) before consuming stdin for entry data in `add -p` and `set -p`. Combining `--master-password` via piped (non-TTY) stdin with entry-data stdin in a single invocation is unsupported and SHALL fail with a clear error directing the user to supply the master password via `KEEPASS_MASTER_PASSWORD` instead.

#### Scenario: Env password composes with entry-data stdin

- **WHEN** the user runs `kp add work/acct -u bob -p` with `KEEPASS_AUTH_METHOD=both` and the master password in `KEEPASS_MASTER_PASSWORD`, piping the entry password on stdin
- **THEN** the database opens with the env password and the piped input is consumed solely as the entry password

#### Scenario: Flag-plus-entry stdin conflict fails clearly

- **WHEN** the user runs an entry-data-stdin command (e.g. `kp set work/gmail -p`) with `--master-password` on non-TTY piped stdin and no `KEEPASS_MASTER_PASSWORD`
- **THEN** the command fails with an error stating the two stdin inputs conflict and the database is not modified
