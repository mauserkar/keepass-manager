## 1. Auth resolution and credential plumbing

- [x] 1.1 Add env-wins auth resolution in `run()` (method `KEEPASS_AUTH_METHOD` > `--auth-method` > `keyfile`; key file `KEEPASS_KEY_FILE` > `--key-file` > default; flags stripped in any position; invalid values error before I/O) and verify `kp --auth-method bogus ls` fails with a valid-values error without opening the DB
- [x] 1.2 Add password sourcing helper (env `KEEPASS_MASTER_PASSWORD` > `--master-password` > clear error; flag accepts no inline value — bare or `-` reads one stdin line on non-TTY or no-echo prompts on TTY; no implicit prompt; never prints/logs the value) and verify a required-but-unsupplied password fails with a "password required" error on both TTY and non-TTY
- [x] 1.3 Extend `openDB`/`openDBLocked` to build `keyfile` / `password` / `both` credentials from the resolved auth and verify `go build` plus `go vet ./...` pass from `src/` with `/usr/local/go/bin/go`
- [x] 1.4 Thread the resolved auth through all existing commands (`user`, `pass`, `show`, `ls`, `find`, `attr`, `add`, `set`, `setattr`, `rm`) and verify a key-file-only DB still opens with defaults unchanged (auth: default key-file-only)
- [x] 1.5 Implement password-before-entry stdin ordering with explicit piped-conflict error (`--master-password` via non-TTY stdin + `add -p`/`set -p`/`setattr -stdin` fails directing to `KEEPASS_MASTER_PASSWORD`) and verify the env-composed case consumes piped input solely as the entry value (auth: stdin ordering)

## 2. Password and combined open paths

- [x] 2.1 Verify password-only open: create a password-protected test DB and confirm reads succeed with `KEEPASS_AUTH_METHOD=password` plus `KEEPASS_MASTER_PASSWORD`, and with `--auth-method password` + `--master-password` piped stdin when env is unset (auth: method resolution, password sourcing)
- [x] 2.2 Verify env-wins precedence: confirm `KEEPASS_AUTH_METHOD=keyfile` beats `--auth-method both`, `KEEPASS_KEY_FILE` beats `--key-file`, and `KEEPASS_MASTER_PASSWORD` beats `--master-password` (auth: method resolution, password sourcing)
- [x] 2.3 Verify secret hygiene: run password opens, stdin reads, prompts, failures, and `ps`-visible command lines (`--master-password` takes no value) while capturing stdout/stderr and confirm the password value never appears (auth: secret hygiene)

## 3. `block` / `unblock` access block

- [x] 3.1 Implement `kp block` (resolve auth as usual; fail "already blocked" if `<db>.blocked` exists; verify credentials via lock-free open; create sentinel mode 0600 with `O_CREATE|O_EXCL`; never touch the `.kdbx`), dispatch it in `run()`, and verify the sentinel appears while the `.kdbx` stays byte-identical (db-protection: block)
- [x] 3.2 Implement `kp unblock` (resolve auth as usual; fail "not blocked" if no sentinel; verify credentials via open bypassing the blocked check; remove the sentinel; never touch the `.kdbx`), dispatch it in `run()`, and verify access is restored while the `.kdbx` stays byte-identical (db-protection: unblock)
- [x] 3.3 Verify failure safety: double `block` fails "already blocked", `unblock`-when-clear fails "not blocked", and both commands with wrong credentials fail with auth errors leaving sentinel and `.kdbx` unchanged (db-protection: block, unblock)
- [x] 3.4 Document `block`/`unblock` and the `--auth-method`, `--key-file`, `--master-password` flags in `printUsage()` and the `src/kp.go` doc comment, and verify `kp help` lists them (db-protection: discoverability)
- [x] 3.5 Add the central `<db>.blocked` check to the database open path for every command except `unblock` and verify each subcommand (`user`, `pass`, `show`, `ls`, `find`, `attr`, `add`, `set`, `setattr`, `rm`, `block`) fails with the "blocked; run `kp unblock`" error while the sentinel exists, and that `unblock` still works (db-protection: blocked refusal)

## 4. Verification and docs

- [x] 4.1 Run full verification from `src/` with `/usr/local/go/bin/go` (`go build -o kp .`, `go vet ./...`, `gofmt -l .` clean) and verify the built binary exercises `ls`/`show`/`block`/`blocked-refusal`/`unblock` end-to-end against scratch test databases
- [x] 4.2 Update root `README.md` (env-var table, precedence chains, usage, `--master-password` stdin limitation, cooperative-lock nature of the access block) to match the new behavior and verify the documented commands, env vars, and flags correspond to the implemented ones
