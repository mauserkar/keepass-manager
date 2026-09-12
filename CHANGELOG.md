# Changelog

All notable changes to this project are documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [1.1.0] - 2026-09-12

### Added

- Master-password authentication: `KEEPASS_AUTH_METHOD` / `--auth-method`
  (`password`, `keyfile`, or `both`) and `--key-file`, with environment
  variables winning over flags. The default remains key-file only, so
  existing databases keep working unchanged.
- `KEEPASS_MASTER_PASSWORD` / `--master-password` for password-protected
  databases. `--master-password` takes no inline value: it reads one line
  from stdin on a non-TTY or prompts without echo on a TTY, so the secret
  never appears in `ps` output or shell history.
- `kp block` and `kp unblock`: a cooperative access block backed by a
  `<db>.blocked` sentinel. While the sentinel exists, every database command
  except `unblock` refuses to open the database. Neither command modifies the
  `.kdbx` file.
- `kp version` (also `--version` / `-v`): prints the running version. The
  value defaults to `dev` and can be stamped at build time with
  `-ldflags "-X main.version=<value>"`.

### Changed

- All stdin reads (master password and entry data) now share a single
  buffered reader, so reading the master password before entry data cannot
  drop buffered bytes. Commands that read entry data from stdin (`add -p`,
  `set -p`, `setattr -stdin`) cannot also read the master password from the
  same piped stream; use `KEEPASS_MASTER_PASSWORD` in that case.
- Database commands now receive the resolved credentials instead of a key-file
  path, centralizing credential construction for all auth methods.
- README and built-in usage text document the new auth flags, the
  `block`/`unblock` commands, the `version` command, and the new environment
  variable.

## [1.0.0] - 2026-09-12

### Added

- Master-password authentication: `KEEPASS_AUTH_METHOD` / `--auth-method`
  (`password`, `keyfile`, or `both`) and `--key-file`, with environment
  variables winning over flags. The default remains key-file only, so
  existing databases keep working unchanged.
- `KEEPASS_MASTER_PASSWORD` / `--master-password` for password-protected
  databases. `--master-password` takes no inline value: it reads one line
  from stdin on a non-TTY or prompts without echo on a TTY, so the secret
  never appears in `ps` output or shell history.
- `kp block` and `kp unblock`: a cooperative access block backed by a
  `<db>.blocked` sentinel. While the sentinel exists, every database command
  except `unblock` refuses to open the database. Neither command modifies the
  `.kdbx` file.
- `kp version` (also `--version` / `-v`): prints the running version. The
  value defaults to `dev` and can be stamped at build time with
  `-ldflags "-X main.version=<value>"`.

### Changed

- All stdin reads (master password and entry data) now share a single
  buffered reader, so reading the master password before entry data cannot
  drop buffered bytes. Commands that read entry data from stdin (`add -p`,
  `set -p`, `setattr -stdin`) cannot also read the master password from the
  same piped stream; use `KEEPASS_MASTER_PASSWORD` in that case.
- Database commands now receive the resolved credentials instead of a key-file
  path, centralizing credential construction for all auth methods.
- README and built-in usage text document the new auth flags, the
  `block`/`unblock` commands, the `version` command, and the new environment
  variable.
