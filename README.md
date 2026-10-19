# kp (Go) — KeePass client

Instead of invoking the
`keepassxc-cli` binary via `exec`, it uses the [gokeepasslib](https://github.com/tobischo/gokeepasslib)
library to read and write the `.kdbx` file directly from the Go binary itself.

## Build

The module (`module kp`) lives in `src/`, so build from that directory:

```bash
cd src
go build -o kp .
```

Requires Go >= 1.26.5, as declared in `src/go.mod`. The `gokeepasslib/v3`
dependency is pinned to `v3.5.1`.

To stamp a release version into the binary, override the `version` variable
at link time (a plain build reports `dev`), also from `src/`:

```bash
cd src
go build -ldflags "-X main.version=1.2.3" -o kp .
```

## Install

Copy the binary to any directory included in your `$PATH`, for example:

```bash
install -m755 kp ~/go/bin/kp
```

## Environment variables

| Variable                  | Default                    |
| ------------------------- | -------------------------- |
| `KEEPASS_DB_FILE`         | `$HOME/drive/secrets.kdbx` |
| `KEEPASS_AUTH_METHOD`     | `keyfile`                  |
| `KEEPASS_KEY_FILE`        | `$HOME/.ssh/secrets.key`   |
| `KEEPASS_MASTER_PASSWORD` | (none)                     |

`KEEPASS_AUTH_METHOD` selects the credentials presented when opening the
database:

* `keyfile` — key file only (the default, matching the original script's
  `--no-password -k "$KEEPASS_KEY_FILE"`).
* `password` — master password only.
* `both` — master password plus key file.

When the resolved method needs a password (`password` or `both`), it is taken
from `KEEPASS_MASTER_PASSWORD` when set and non-empty; otherwise from
`--master-password`. If neither supplies one, the command fails with a clear
error and no prompt is issued.

Environment variables always win over the equivalent CLI flag:

* Method: `KEEPASS_AUTH_METHOD` > `--auth-method` > default `keyfile`.
* Key file: `KEEPASS_KEY_FILE` > `--key-file` > default `$HOME/.ssh/secrets.key`.
* Password: `KEEPASS_MASTER_PASSWORD` > `--master-password` > error.

## Usage

```bash
kp user <path/entry>                   # print (or copy) the username
kp pass <path/entry>                   # print (or copy) the password
kp show <path/entry>                   # show title, username, password, URL and notes
kp ls   [path]                         # list groups and entries (alphabetical order)
kp find <text>                         # search entries whose title or path contains the text
kp attr <path/entry>                   # list all attributes
kp attr <path/entry> -a <attribute>    # print (or copy) a specific attribute
kp setattr <path/entry> <key> <value>  # create/update an attribute (-stdin reads all of stdin, -p protects)
kp add  <path/entry> -u <username> -p  # create an entry; the password is read from stdin
kp set  <path/entry> -p                # update the password; read from stdin
kp rm   <path/entry>                   # delete an entry
kp block                               # block access to the database (cooperative lock)
kp unblock                             # restore access to the database
kp version                             # print the version (also --version / -v)
kp pass <path/entry> --no-clipboard    # print to stdout even if a graphical environment is present
```

`--no-clipboard` (accepted at any position on the command line) forces `user`,
`pass`, and `attr -a` to print the value to standard output instead of copying
it to the clipboard. Only those commands recognize it: other commands do not
(`add`/`set` fail with `unknown option`; `show`/`ls`/`find`/`rm`/`block`/
`unblock` silently ignore extra trailing arguments; `setattr` treats unknown
tokens as a value or option per its own parsing).

The auth flags are recognized in any position on every command and are stripped
from the command arguments:

* `--auth-method <password|keyfile|both>` sets the credential method (overridden
  by `KEEPASS_AUTH_METHOD`). The `--auth-method=<value>` form is also accepted.
* `--key-file <path>` sets the key-file path (overridden by `KEEPASS_KEY_FILE`).
  The `--key-file=<path>` form is also accepted.
* `--master-password` supplies the master password. It takes no inline value:
  the bare form (or `--master-password -`) reads one line from standard input
  when it is not a terminal, or prompts without echo when it is. This keeps the
  password out of `ps` output and shell history; `--master-password=secret` is
  rejected.

Because `--master-password` reads from standard input, it cannot be combined
with `add -p`, `set -p`, or `setattr -stdin` on piped (non-TTY) stdin, where the
same stream is used for entry data. Supply the master password through
`KEEPASS_MASTER_PASSWORD` instead; the piped input is then consumed solely as
the entry value.

For `setattr`, `-stdin` and `-p` are recognized in any order; the value is the
first token that is not a flag. With `-stdin`, `kp` reads all of standard input
until EOF and stores the complete content, preserving internal newlines (for
example base64 output wrapped at 76 columns). At most one trailing `LF` or
`CRLF` is removed. Interactive input must be terminated with `Ctrl-D`. Use
`-stdin` for long values: command-line arguments are limited by the operating
system's argument-size limit.

With `kp attr` and no `-a`, all attribute names are listed; protected fields
(such as the password) are marked with ` (protected)`.

`path/entry` supports nested groups via `/`, for example:

```bash
kp pass work/gmail
```

A path with explicit groups must match that group path in structure: each
group and the title are matched case-insensitively, but there is no
cross-group fallback, so a missing `work/gmail` never resolves to
`personal/gmail`. A bare title (`kp pass gmail`, no `/`) is searched for by
title across the entire database (case-insensitive, first match).

### Database protection

`kp block` and `kp unblock` implement a cooperative access block. While the
sentinel file `<db>.blocked` exists next to the database, every command that
opens the database fails with `database is blocked: run 'kp unblock' to restore
access`; `unblock` is the only command that bypasses the check.

Both commands first verify the currently configured credentials with a
read-only, lock-free open, and never modify the `.kdbx` file or its credentials:

* `kp block` fails if the database is already blocked, verifies the credentials,
  then creates `<db>.blocked` with mode `0600`.
* `kp unblock` fails if the database is not blocked, verifies the credentials,
  then removes `<db>.blocked`.

This is a cooperative lock, not a security boundary: it is enforced only by
`kp` itself, and deleting `<db>.blocked` by any other means (for example
`rm <db>.blocked`) lifts the block. The sentinel is derived from the resolved
`KEEPASS_DB_FILE` path, so moving the database requires re-blocking it.

### Examples

Get the password:

```bash
kp pass work/gmail
```

Get a custom attribute:

```bash
kp attr work/gmail -a api_key
```

Store a long multiline attribute, for example wrapped base64 output:

```bash
base64 secret.bin | kp setattr work/gmail blob -stdin
```

Create a new entry:

```bash
kp add work/new-account -u my.username -p <<< "my-password"
```

Search for an entry by text (case-insensitive):

```bash
kp find gmail
```

Delete an entry:

```bash
kp rm work/gmail
```

Block access to the database:

```bash
kp block
```

Restore access:

```bash
kp unblock
```

## Clipboard

Commands that return a value (`user`, `pass`, and `attr -a`) behave
the same as the original script:

* If a graphical environment exists (`DISPLAY` or `WAYLAND_DISPLAY`), they copy the value
  to the clipboard using `pbcopy`, `xclip`, `xsel`, or `wl-copy` (whichever is
  available first). If none of those tools is installed, the command fails with
  `no clipboard tool found` rather than falling back to stdout.
* If no graphical environment exists (for example, over SSH or from `cron`),
  they print the value to standard output.
* The `--no-clipboard` argument forces stdout behavior even
  when a graphical environment is present (useful for pipes or redirections).

## Differences from the original bash script

* It does not depend on `keepassxc-cli`; access to the `.kdbx` database is done
  directly via `gokeepasslib`.
* `add` creates groups automatically when they don't exist and saves the database
  atomically using a temporary file and `rename`, preserving the original file
  permissions. Write commands hold an exclusive lock (on a `<db>.lock` sidecar)
  so concurrent writers cannot clobber each other.
* Includes the `attr` command to list attributes or retrieve custom
  fields, and `setattr` to create or update them.
* Only implements the subcommands `user`, `pass`, `show`, `ls` (`list`),
  `find` (`search`), `attr` (`attrs`), `setattr`, `add`, `set`, `rm`
  (`del`/`delete`), `block`/`unblock`, and `version` (`--version`/`-v`), plus
  `help` (`-h`/`--help`); there is no generic passthrough to `keepassxc-cli`.
* Adds master-password authentication: the credentials presented when opening
  the database can be the key file, the master password, or both, selected
  with `KEEPASS_AUTH_METHOD`/`--auth-method`. The original script always opened
  the database with the key file only.
* `kp block`/`kp unblock` implement a cooperative access block via a
  `<db>.blocked` sentinel file: while it exists, `kp` refuses to open the
  database. The `.kdbx` file and its credentials are never modified, and the
  block is not a security boundary (anyone who can delete the sentinel can
  lift it).
