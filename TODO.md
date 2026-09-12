# TODO

## Windows support

Windows is currently unsupported. `kp` relies on Unix-only facilities that
would each need a platform-specific implementation:

- **Database locking** uses `syscall.Flock` (an advisory `flock(2)` on a
  `<db>.lock` sidecar). Windows has no equivalent `flock`; it would need
  `LockFileEx`/`UnlockFileEx` behind a build-tagged wrapper.
- **The no-echo password prompt** reads and writes terminal attributes with
  the termios ioctl requests `TCGETS`/`TCSETS` on Linux and
  `TIOCGETA`/`TIOCSETA` on darwin. Windows consoles use a different API
  (`SetConsoleMode`), so a Windows variant is required.
- **Clipboard output** shells out to `pbcopy`, `xclip`, `xsel`, or `wl-copy`.
  None of these exist on Windows, which would need `clip.exe` or the Win32
  clipboard API.

Until those three are addressed, there are no Windows release binaries.

## macOS

macOS (`darwin`) builds are supported and depend on the build-tagged termios
split: `src/termios_linux.go` (`//go:build linux`, `TCGETS`/`TCSETS`) and
`src/termios_darwin.go` (`//go:build darwin`, `TIOCGETA`/`TIOCSETA`), with the
shared code in `src/kp.go` kept platform-neutral.

macOS release binaries are unsigned and unnotarized, so Gatekeeper may warn on
first run. Code signing/notarization is not currently implemented.
