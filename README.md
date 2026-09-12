# kp (Go) — KeePass client

Go reimplementation of the `keepass.sh` script. Instead of invoking the
`keepassxc-cli` binary via `exec`, it uses the [gokeepasslib](https://github.com/tobischo/gokeepasslib)
library to read and write the `.kdbx` file directly from the Go binary itself.

## Build

```bash
go build -o kp .
```

Requires Go >= 1.26.5, as declared in `go.mod`. The `gokeepasslib/v3`
dependency is pinned to `v3.5.1`.

## Install

Copy the binary to any directory included in your `$PATH`, for example:

```bash
install -m755 kp ~/go/bin/kp
```

## Environment variables

| Variable           | Default                                              |
| ------------------ | ----------------------------------------------------- |
| `KEEPASS_KEY_FILE` | `$HOME/.ssh/secrets.key`                              |
| `KEEPASS_DB_FILE`  | `$HOME/drive/secrets.kdbx` |

Authentication is done solely via a **key file** (no master password),
just like the original script (`--no-password -k "$KEEPASS_KEY_FILE"`).

## Usage

```bash
kp user <path/entry>                   # print (or copy) the username
kp pass <path/entry>                   # print (or copy) the password
kp show <path/entry>                   # show title, username, password, URL and notes
kp ls   [path]                         # list groups and entries (alphabetical order)
kp find <text>                         # search entries whose title or path contains the text
kp attr <path/entry>                   # list all attributes
kp attr <path/entry> -a <attribute>    # print (or copy) a specific attribute
kp setattr <path/entry> <key> <value>  # create or update an attribute (-stdin, -p)
kp add  <path/entry> -u <username> -p  # create an entry; the password is read from stdin
kp set  <path/entry> -p                # update the password; read from stdin
kp rm   <path/entry>                   # delete an entry
kp pass <path/entry> --no-clipboard    # print to stdout even if a graphical environment is present
```

`--no-clipboard` (accepted at any position on the command line) forces `user`,
`pass`, and `attr -a` to print the value to standard output instead of copying
it to the clipboard. Only those commands recognize it.

For `setattr`, `-stdin` and `-p` are recognized in any order; the value is the
first token that is not a flag.

`path/entry` supports nested groups via `/`, for example:

```bash
kp pass work/gmail
```

A path with explicit groups must match that exact group path. A bare title
(`kp pass gmail`, no `/`) is searched for by title across the entire database
(case-insensitive, first match). Explicit paths do not fall back to a
different group, so a missing `work/gmail` never resolves to `personal/gmail`.

### Examples

Get the password:

```bash
kp pass work/gmail
```

Get a custom attribute:

```bash
kp attr work/gmail -a api_key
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

## Clipboard

Commands that return a value (`user`, `pass`, and `attr -a`) behave
the same as the original script:

* If a graphical environment exists (`DISPLAY` or `WAYLAND_DISPLAY`), they copy the value
  to the clipboard using `pbcopy`, `xclip`, `xsel`, or `wl-copy` (whichever is
  available first).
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
  `find` (`search`), `attr` (`attrs`), `setattr`, `add`, `set`, and `rm`
  (`del`/`delete`); there is no generic passthrough to `keepassxc-cli`.
