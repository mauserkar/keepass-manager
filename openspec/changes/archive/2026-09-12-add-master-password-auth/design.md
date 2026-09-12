## Context

See `proposal.md` (Why) for motivation. Current state in `src/kp.go`: `run()` reads `KEEPASS_KEY_FILE` and `KEEPASS_DB_FILE`, and `openDB(dbFile, keyFile)` builds credentials exclusively via `gokeepasslib.NewKeyCredentials(keyFile)`. All read commands call `openDB`; all write commands (`add`, `set`, `setattr`, `rm`) call `openDBLocked` (exclusive `flock` on `<db>.lock` sidecar) followed by `saveDB` (atomic `<db>.tmp` + `os.Rename`, original mode preserved). `--no-clipboard` is stripped in any position by `takeNoClipboard`, but only for `user`/`pass`/`attr -a`. `add -p`, `set -p`, and `setattr -stdin` consume entry values from stdin. There are no tests, no CI, and `gokeepasslib/v3 v3.5.1` (already a dependency) supports password credentials — so no new dependency is needed. Specs: `specs/auth/spec.md`, `specs/db-protection/spec.md`.

## Goals / Non-Goals

**Goals:**

- Open all three credential combinations (password-only, key-file-only, both) through one centralized credential-resolution path used by every command.
- Keep the default invocation byte-for-byte behavior-compatible with today (key file only).
- Add a sentinel-based `block`/`unblock` access block that never touches the `.kdbx`.

**Non-Goals:**

- Entry-level password management (existing `add`/`set` entry passwords are untouched).
- Key-file generation/rotation, KDF parameter tuning, or changing the encryption of anything but the database credentials.
- GUI prompts, config files, or persisting the master password anywhere on disk.
- Updating `README.md` / doc comments beyond what implementation naturally requires (docs refresh is expected alongside, not designed here).

## Decisions

### 1. Centralized env-wins resolution in `run()`, flags stripped globally

Resolve `(method, keyFile, password)` once in `run()` before dispatch: strip `--auth-method <value>`, `--key-file <path>`, and `--master-password` (bare or `-` only) from the full argument list in any position — mirroring the `--no-clipboard` convention but globally, since auth applies to every command — then apply env-wins precedence: method `KEEPASS_AUTH_METHOD` > `--auth-method` > `keyfile`; key file `KEEPASS_KEY_FILE` > `--key-file` > `$HOME/.ssh/secrets.key`; password `KEEPASS_MASTER_PASSWORD` > `--master-password` > error (only when the method needs one). Pass the resolved auth down to every command handler instead of `(dbFile, keyFile)`.

- Alternative considered: CLI-over-env (the usual convention). Rejected — the user explicitly confirmed env wins, which also keeps scripted environments deterministic regardless of stray flags.
- Alternative considered: per-command flag parsing like `takeNoClipboard`. Rejected — auth must apply uniformly to all commands including `block`/`unblock`, and a global strip guarantees "any position on every command" with one code path.
- Invalid values (bad method, `--master-password=<value>`) fail before any file I/O, so a typo cannot be mistaken for an authentication failure.

### 2. Value-less `--master-password`: never a CLI value, stdin or TTY prompt only

`--master-password` takes no value: the parser accepts only the bare form or `--master-password -` and never consumes the following token as its value (so `kp pass --master-password work/gmail` still treats `work/gmail` as the entry path). Any `=` form is a usage error. Rationale: a password as an argument value would leak through `ps` output and shell history. When the flag supplies the password, read exactly one line from stdin on non-TTY, or prompt with echo disabled on a TTY. When neither env nor flag supplies a required password, return a "password required" error — there is no implicit prompt, so scripts fail loudly instead of hanging.

- No new dependency for the prompt: implement no-echo read with the standard library (the codebase already imports `syscall` for `flock`), avoiding `golang.org/x/term`.

### 3. Master password resolved before entry-data stdin; piped conflict is an error

`add -p`, `set -p`, and `setattr -stdin` already consume stdin for entry values, and a single stdin stream cannot serve two secrets. Ordering rule: resolve the master password first (env, then `--master-password` stdin/prompt read), and only then let the command read entry data from stdin. On a TTY both can coexist (no-echo master-password prompt, then the normal entry-value read). On non-TTY piped stdin, if the method needs a password from `--master-password` AND the command needs entry data from stdin, fail with a clear conflict error directing the user to put the master password in `KEEPASS_MASTER_PASSWORD`. `block` never reads entry data, so it is unaffected.

- Alternative considered: splitting piped lines (first line = master password, rest = entry value). Rejected — fragile, surprising, and untestable across callers; an explicit error with a documented workaround is safer.

### 4. Credential construction per method in `openDB`

`openDB` builds credentials by method: `keyfile` → existing `NewKeyCredentials(keyFile)` path unchanged; `password` → password credentials from the resolved password; `both` → combined password + key credentials. `openDBLocked` keeps its current shape (lock, then delegate), so write serialization is untouched.

- Alternative considered: trying credential combinations automatically until one decodes. Rejected — silent fallback masks misconfiguration (e.g. wrong method appearing to "work") and doubles failure modes; explicit selection is predictable and testable.

### 5. `block` / `unblock` as a sentinel-file access block (no credential change)

Assumption (explicit): the mechanism is a sentinel file `<db>.blocked` next to the database (same directory as `KEEPASS_DB_FILE`). `block` and `unblock` authenticate with the database's already-configured credentials and never modify the `.kdbx` or its credentials — the open is purely credential verification, so no `<db>.lock` locking and no `saveDB` atomic-save path are involved.

- `block`: resolve auth → if the sentinel exists, fail "already blocked" → open (lock-free read) to verify credentials, failing with an auth error and creating nothing → create the sentinel with mode 0600 via `O_CREATE|O_EXCL` so a concurrent `block` cannot silently overwrite.
- `unblock`: resolve auth → if the sentinel is absent, fail "not blocked" → open bypassing the blocked check to verify credentials, failing with an auth error and leaving the sentinel → remove the sentinel.
- Enforcement: a central `requireUnblocked(dbFile)`-style check runs before opening in every DB-opening command except `unblock` (cleanest placement: in `run()` dispatch or at the top of each handler — one call site covering `user`, `pass`, `show`, `ls`, `find`, `attr`, `add`, `set`, `setattr`, `rm`, and `block`). The check happens before any credential work, so a blocked database fails fast with "database is blocked; run `kp unblock`".

- Alternative considered: changing the `.kdbx` credentials (previous semantics). Rejected — the user confirmed `block`/`unblock` are an access block, not a credential change.
- Alternative considered: holding the `<db>.lock` flock in `block`/`unblock`. Rejected — nothing is written to the database, so there is nothing to serialize; `O_EXCL` covers the only race (double `block`).

## Risks / Trade-offs

- [Risk] Stale sentinel blocks legitimate access (e.g. forgotten `block`, crashed script) → Mitigation: `unblock` with valid credentials always clears it; document manual `rm <db>.blocked` as the escape hatch (consistent with the cooperative nature).
- [Risk] Concurrent double `block` (two processes) → Mitigation: `O_CREATE|O_EXCL` makes the second fail with "already blocked"; no partial state.
- [Risk] Sentinel tied to the DB path: renaming `KEEPASS_DB_FILE` orphans the old sentinel → Mitigation: derive the sentinel path from the resolved DB path every invocation; document that moving the database requires re-blocking.
- [Risk] Cooperative lock is not a security boundary (any filesystem writer can delete the sentinel) → Mitigation: spec-mandated documentation; the threat model stays "prevent accidental/cooperative access", never access control.
- [Risk] `unblock` bypass could be copy-pasted into other commands → Mitigation: single bypass point (only the `unblock` handler skips the check); code review verifies no other path skips it.
- [Risk] `KEEPASS_MASTER_PASSWORD` leaks via process environment / shell history → Mitigation: never log or echo it (spec-mandated); `--master-password` takes no inline value by design; document piped stdin / TTY prompt as the preferred interactive paths; no persistence.
- [Risk] Env-wins surprises users expecting the CLI flag to take effect → Mitigation: document the precedence chains in usage and README; the invalid-value check still applies to flags so typos surface.
- [Risk] Changing `openDB`/`openDBLocked` signatures touches every command handler → Mitigation: mechanical, compiler-checked refactor (`go build`, `go vet`); behavior of the `keyfile` path is deliberately unchanged.
- [Risk] Auth flags colliding with entry/attribute values (e.g. an attribute literally named `--auth-method`) → Mitigation: same accepted trade-off as the existing global `--no-clipboard` handling; document that the tokens are reserved.
- [Risk] `--master-password` + entry-stdin conflict breaks a previously imaginable one-pipe flow → Mitigation: explicit error naming `KEEPASS_MASTER_PASSWORD` as the workaround; no previously working flow regresses since password auth is new.

## Migration Plan

No migration. Key-file-only setups work unchanged with no env/flag changes. Adoption is opt-in: set `KEEPASS_AUTH_METHOD` / `--auth-method`, `KEEPASS_KEY_FILE` / `--key-file`, and `KEEPASS_MASTER_PASSWORD` / `--master-password`, then optionally `kp block` to cooperatively block access. Rollback of a block is `kp unblock` (or deleting `<db>.blocked`); the `.kdbx` format and credentials are never altered by `block`/`unblock`.

## Open Questions

None. The confirmed decisions (default `keyfile`; env > flag > default/error precedence; value-less `--master-password` with stdin/TTY handling and no implicit prompt; password-before-entry stdin ordering with explicit piped-conflict error; sentinel-file access block with credential verification, idempotent errors, `unblock`-only bypass, and cooperative-lock limitation) are recorded in the specs and require no further deferral.
