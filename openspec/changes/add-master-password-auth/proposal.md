## Why

`kp` authenticates to the KeePass database with a key file only, so any `.kdbx` protected by a master password (alone or combined with a key file) cannot be opened. Supporting password-based credentials removes this limitation and enables password-protected databases.

## What Changes

- Open password-protected, key-file-protected, and combined (password + key file) databases using `gokeepasslib` password/key credentials.
- Add `KEEPASS_MASTER_PASSWORD` env var plus a `--master-password` CLI flag as the two sources for the master password. Precedence is env > flag > error: when the resolved method is `password` or `both` and neither source supplies a password, fail with a clear error (no implicit prompt). `--master-password` MUST NOT accept an inline value (never visible via `ps`/shell history); bare or with `-` it reads the password from stdin (non-TTY) or prompts on a TTY without echo.
- Add `KEEPASS_AUTH_METHOD` env var (`password` | `keyfile` | `both`, default `keyfile`) plus a `--auth-method <password|keyfile|both>` CLI flag, and a `--key-file <path>` CLI flag overriding the key-file path. All three flags are accepted in any argument position (mirroring `--no-clipboard`). Environment variables WIN over CLI flags for every setting: method `KEEPASS_AUTH_METHOD` > `--auth-method` > default `keyfile`; key file `KEEPASS_KEY_FILE` > `--key-file` > default `$HOME/.ssh/secrets.key`; password `KEEPASS_MASTER_PASSWORD` > `--master-password` > error. All commands use the resolved credentials to open the DB.
- Resolve the master password before stdin is consumed for entry data (`add -p`, `set -p`, `setattr -stdin`); combining `--master-password` via piped stdin with entry-data stdin in one invocation is unsupported (use the env var for one of them).
- Add `kp block`: verify the currently configured credentials by opening the DB, then create a `<db>.blocked` sentinel file (mode 0600, `O_CREATE|O_EXCL`) that makes every other command refuse to open the database until unblocked. Fails if already blocked or if credentials are wrong. Never modifies the `.kdbx` or its credentials.
- Add `kp unblock`: verify the currently configured credentials (bypassing the blocked check), then remove the `<db>.blocked` sentinel. Fails if not blocked or if credentials are wrong. Never modifies the `.kdbx` or its credentials.
- While `<db>.blocked` exists, every DB-opening command except `unblock` (`user`, `pass`, `show`, `ls`, `find`, `attr`, `add`, `set`, `setattr`, `rm`, `block`) fails with a "database is blocked; run `kp unblock`" error.
- Preserve backward compatibility: key-file-only databases keep working unchanged when neither env nor flag is set.

## Capabilities

### New Capabilities

- `auth`: master-password authentication, env-wins auth/key-file/password resolution, value-less `--master-password` stdin/TTY handling, stdin ordering vs entry data, and secret hygiene.
- `db-protection`: sentinel-based `block` / `unblock` access block (cooperative lock refusing database access while `<db>.blocked` exists).

### Modified Capabilities

None — `openspec/specs/` is empty, so there are no existing capabilities to modify.

## Impact

- Code: `src/kp.go` only — `run()` (env/flag parsing with env-wins precedence, `switch` dispatch, `printUsage()`), credential construction in `openDB`/`openDBLocked`, a central `<db>.blocked` check on the DB-open path (bypassed only by `unblock`), and two new lightweight command handlers (`block`, `unblock`); no dependency changes (`gokeepasslib/v3 v3.5.1` already supports password credentials).
- Behavior: default (no env/flag) is key-file-only, identical to today; opt-in password/both modes change which credentials are presented at open time; `block`/`unblock` never touch the `.kdbx`.
- Docs: root `README.md` usage/env-var sections and `src/kp.go` doc comment need updating at implementation time (out of scope for this change's artifacts), including the precedence chains, the `--master-password` stdin limitation, and the cooperative-lock nature of the access block.
- Security: master passwords must never appear as CLI values nor be printed or logged; the access block is a cooperative lock — anyone with filesystem write access to the DB directory can delete `<db>.blocked`, so it must be documented as a limitation, not a security boundary.
