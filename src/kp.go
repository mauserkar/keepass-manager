// kp - KeePass client in Go
// gokeepasslib to read and write directly to the .kdbx database
// instead of invoking the "keepassxc-cli" binary.
//
// Usage:
//
//	kp user    <entry/path>
//	kp pass    <entry/path>
//	kp show    <entry/path>
//	kp ls      [path]
//	kp find    <text>                                   (searches entries by text in the listing)
//	kp attr    <entry/path>                             (lists all attributes)
//	kp attr    <entry/path> -a <key>                    (prints/copies an attribute)
//	kp setattr <entry/path> <key> <value>               (creates or updates an attribute)
//	kp setattr <entry/path> <key> -file <path>          (file content stored base64-encoded, single line)
//	kp setattr <entry/path> <key> <value> -p            (also protected)
//	kp user|pass <entry/path> --decode                  (value decoded from base64)
//	kp attr <entry/path> -a <key> --decode              (attribute decoded from base64)
//	kp add     <entry/path> -u <username> -p            (password read from stdin)
//	kp set     <entry/path> -p                          (updates the password; read from stdin)
//	kp rm      <entry/path>                             (deletes an entry)
//	kp version                                          (prints the version; also --version/-v)
//
// Authentication is resolved once per invocation and used by every command.
// The method is KEEPASS_AUTH_METHOD (password | keyfile | both) when set,
// otherwise --auth-method when given, otherwise "keyfile". The key file is
// KEEPASS_KEY_FILE when set, otherwise --key-file when given, otherwise
// $HOME/.ssh/secrets.key. When the method needs a password it is taken from
// KEEPASS_MASTER_PASSWORD when set and non-empty, otherwise from
// --master-password; when neither supplies one the command fails. Environment
// variables win over flags. The auth flags are recognized in any position on
// every command and stripped from the command arguments.
//
// --master-password takes no inline value, so the password is never visible
// via ps or shell history: only the bare form or "--master-password -" is
// valid. It reads one line from stdin when stdin is not a TTY, or prompts
// without echo on a TTY. It is never printed or logged. Commands that read
// entry data from stdin (add -p, set -p) cannot also read the master password
// from piped stdin: that combination fails and the master password must be
// supplied through KEEPASS_MASTER_PASSWORD.
//
// For setattr, -file/--file and -p are recognized in any order; the value is
// the first token that is not a flag. With -file/--file the named file is read
// and its content is stored base64-encoded on a single line, with no
// whitespace, equivalent to `base64 -w 0 <file>`.
//
// For user, pass, and attr -a, the value is copied to the clipboard if a graphical
// environment is available; add --no-clipboard (in any position) to force it to
// be printed to stdout instead. Only those commands recognize --no-clipboard;
// elsewhere it is treated as a normal argument. Adding --decode decodes the
// stored value from base64 before printing or copying it, so a value written
// with setattr -file round-trips to the original file bytes.
//
// "entry/path" supports nested groups separated by "/", e.g.:
//
//	kp pass work/gmail
//
// A path with explicit groups must match that group path in structure: each
// group and the title are matched case-insensitively (EqualFold), with no
// cross-group fallback, so a missing "work/gmail" never resolves to
// "personal/gmail". A bare title (no "/") is searched recursively across the
// database (case-insensitive, first match).
//
// Environment variables
//
//	KEEPASS_AUTH_METHOD      -> keyfile (password | keyfile | both)
//	KEEPASS_KEY_FILE         -> $HOME/.ssh/secrets.key
//	KEEPASS_MASTER_PASSWORD  -> (none; required when the method is password/both)
//	KEEPASS_DB_FILE          -> $HOME/drive/secrets.kdbx
//
// PATH installation: upon execution, if ~/go/bin/kp does not exist,
// a symlink to the current binary is created and ~/.local/bin is added to the PATH in
package main

import (
	"bufio"
	"encoding/base64"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"syscall"
	"unicode"

	"github.com/tobischo/gokeepasslib/v3"
	w "github.com/tobischo/gokeepasslib/v3/wrappers"
)

// version is the build version reported by `kp version`. It defaults to
// "dev" and is overridden at build time with
// -ldflags "-X main.version=<value>".
var version = "dev"

// noClipboard prevents clipboard copying and makes user/pass/attr -a
// print to stdout, even when a graphical environment is available.
var noClipboard bool

// decodeValue makes user/pass/attr -a decode the stored value from base64
// before printing or copying it.
var decodeValue bool

// dbLockFile holds the exclusive lock on the database for the process
// lifetime. It is kept at package level so it stays reachable and Go's
// finalizer cannot close it (releasing the flock) before the command ends.
var dbLockFile *os.File

// stdinReader is the single buffered reader over os.Stdin. Every stdin read
// (master password and entry data) goes through it, so reading a master
// password before entry data cannot drop bytes buffered ahead of the line.
var stdinReader = bufio.NewReader(os.Stdin)

// authConfig holds the credentials resolved once in run() and used by every
// command that opens the database.
type authConfig struct {
	method   string // "keyfile", "password", or "both"
	keyFile  string
	password string
	// passwordSet reports whether password was supplied by the environment or
	// by --master-password. It stays false for the default keyfile method when
	// no password source was given.
	passwordSet bool
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "Error:", err)
		os.Exit(1)
	}
}

func run() error {
	home, err := os.UserHomeDir()
	if err != nil {
		return fmt.Errorf("could not determine $HOME: %w", err)
	}

	dbFile := envOr("KEEPASS_DB_FILE", filepath.Join(home, "drive", "secrets.kdbx"))

	args := os.Args[1:]

	if len(args) == 0 {
		printUsage()
		os.Exit(1)
	}

	// Strip the auth flags from any position. Environment variables win over
	// flags, so the flag values below are only fallbacks. A bad value fails
	// here, before any file I/O.
	var (
		flagMethod        string
		flagKeyFile       string
		masterPasswordSet bool
	)
	clean := make([]string, 0, len(args))
	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch {
		case arg == "--auth-method":
			if i+1 >= len(args) {
				return fmt.Errorf("missing value for --auth-method")
			}
			flagMethod = args[i+1]
			i++
		case strings.HasPrefix(arg, "--auth-method="):
			flagMethod = strings.TrimPrefix(arg, "--auth-method=")
		case arg == "--key-file":
			if i+1 >= len(args) {
				return fmt.Errorf("missing value for --key-file")
			}
			flagKeyFile = args[i+1]
			i++
		case strings.HasPrefix(arg, "--key-file="):
			flagKeyFile = strings.TrimPrefix(arg, "--key-file=")
		case arg == "--master-password":
			masterPasswordSet = true
			// The explicit "-" marker is accepted but the following token is
			// never consumed as a password value.
			if i+1 < len(args) && args[i+1] == "-" {
				i++
			}
		case strings.HasPrefix(arg, "--master-password="):
			return fmt.Errorf("--master-password does not take an inline value; use '--master-password' (stdin or prompt)")
		default:
			clean = append(clean, arg)
		}
	}

	if len(clean) == 0 {
		printUsage()
		return fmt.Errorf("missing command")
	}
	cmd := clean[0]
	rest := clean[1:]

	method := envOr("KEEPASS_AUTH_METHOD", flagMethod)
	if method == "" {
		method = "keyfile"
	}
	method = strings.ToLower(method)
	switch method {
	case "password", "keyfile", "both":
	default:
		return fmt.Errorf("invalid auth method %q: valid values are password, keyfile, both", method)
	}

	keyFile := envOr("KEEPASS_KEY_FILE", flagKeyFile)
	if keyFile == "" {
		keyFile = filepath.Join(home, ".ssh", "secrets.key")
	}

	// Entry-data stdin commands cannot also read the master password from the
	// same piped stream. A TTY can serve both (prompt, then entry read).
	needsEntryStdin := false
	switch cmd {
	case "add", "set":
		needsEntryStdin = containsArg(rest, "-p")
	}

	auth := authConfig{method: method, keyFile: keyFile}
	envPassword := os.Getenv("KEEPASS_MASTER_PASSWORD")

	if masterPasswordSet && needsEntryStdin && !isTerminal() && envPassword == "" {
		return fmt.Errorf("cannot read the master password and entry data from the same stdin; set KEEPASS_MASTER_PASSWORD for the master password")
	}

	// Resolve the password before dispatch so it is always read before
	// entry-data stdin.
	needsPassword := method == "password" || method == "both"
	if needsPassword {
		switch {
		case envPassword != "":
			auth.password, auth.passwordSet = envPassword, true
		case masterPasswordSet:
			if isTerminal() {
				auth.password, err = promptPassword("Master password: ")
			} else {
				auth.password, err = readStdinLine()
			}
			if err != nil {
				return fmt.Errorf("could not read master password: %w", err)
			}
			auth.passwordSet = true
		}
	}

	if needsPassword && !auth.passwordSet {
		return fmt.Errorf("auth method %q requires a master password: set KEEPASS_MASTER_PASSWORD or pass --master-password", method)
	}

	switch cmd {
	case "user":
		return cmdShowField(dbFile, auth, rest, "UserName", "user")
	case "pass":
		return cmdShowField(dbFile, auth, rest, "Password", "pass")
	case "show":
		return cmdShow(dbFile, auth, rest)
	case "ls", "list":
		return cmdList(dbFile, auth, rest)
	case "find", "search":
		return cmdFind(dbFile, auth, rest)
	case "add":
		return cmdAdd(dbFile, auth, rest)
	case "set":
		return cmdSet(dbFile, auth, rest)
	case "rm", "del", "delete":
		return cmdRm(dbFile, auth, rest)
	case "attr", "attrs":
		return cmdAttr(dbFile, auth, rest)
	case "setattr":
		return cmdSetAttr(dbFile, auth, rest)
	case "version", "-v", "--version":
		fmt.Println(version)
		return nil
	case "-h", "--help", "help":
		printUsage()
		return nil
	default:
		printUsage()
		return fmt.Errorf("unknown command: %s", cmd)
	}
}

// containsArg reports whether args contains want as an exact token.
func containsArg(args []string, want string) bool {
	for _, arg := range args {
		if arg == want {
			return true
		}
	}
	return false
}

const usageText = `kp - KeePass command-line client

Usage:
  kp <command> [arguments] [options]

Commands:
  Read
    user <entry>                        Print/copy the username
    pass <entry>                        Print/copy the password
    show <entry>                        Show all entry details
    ls [path]                           List entries and groups
    find <text>                         Search entries whose title or path contains <text>
    attr <entry>                        List all attributes (protected ones are marked "(protected)")
    attr <entry> -a <key>               Print/copy a single attribute

  Write
    add <entry> -u <username> -p        Create an entry (password read from stdin)
    set <entry> -p                      Update the password (read from stdin)
    setattr <entry> <key> <value>       Create or update an attribute
    setattr <entry> <key> -file <path>  Store the file content base64-encoded (single line)
    setattr <entry> <key> <value> -p    Same as above, but mark the attribute as protected
    rm <entry>                          Delete an entry

  Other
    version                             Print the version (also --version, -v)
    help                                Print this help (also --help, -h)

Options:
  --no-clipboard                        Print to stdout instead of copying (applies to user, pass and attr -a)
  --decode                              Decode the stored value from base64 (applies to user, pass and attr -a)
  --auth-method <method>                Authentication method: password | keyfile | both (default: keyfile)
  --key-file <path>                     Path to the key file (default: $HOME/.ssh/secrets.key)
  --master-password                     Read the master password from stdin, or prompt for it

Environment variables:
  KEEPASS_DB_FILE                       Path to the database file (default: $HOME/drive/secrets.kdbx)
  KEEPASS_AUTH_METHOD                   Same as --auth-method
  KEEPASS_KEY_FILE                      Same as --key-file
  KEEPASS_MASTER_PASSWORD               Master password

Notes:
  <entry> is the entry path inside the database, e.g. "Internet/GitHub".
  Within write commands, -p means "password from stdin" (or "protected" for setattr).
  -file/--file stores the file content as single-line base64 (like base64 -w 0);
  --decode on user/pass/attr -a returns the decoded original bytes.

Examples:
  kp ls Internet
  kp pass Internet/GitHub --no-clipboard
  kp add Internet/GitHub -u myuser -p
  kp setattr Internet/GitHub token ghp_xxx -p
  echo "secret" | kp set Internet/GitHub -p
  kp setattr Internet/GitHub ssh_key -file ~/.ssh/id_ed25519
  kp attr Internet/GitHub -a ssh_key --decode --no-clipboard
`

func printUsage() {
	fmt.Print(usageText)
}

func envOr(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

// takeNoClipboard removes --no-clipboard from args (in any position) and sets
// noClipboard. Only the commands that can copy to the clipboard call it, so
// other commands do not silently swallow the token.
func takeNoClipboard(args []string) []string {
	clean := make([]string, 0, len(args))
	for _, a := range args {
		if a == "--no-clipboard" {
			noClipboard = true
			continue
		}
		clean = append(clean, a)
	}
	return clean
}

// takeDecode removes --decode from args (in any position) and sets
// decodeValue. Only the commands that print or copy a single value call it.
func takeDecode(args []string) []string {
	clean := make([]string, 0, len(args))
	for _, a := range args {
		if a == "--decode" {
			decodeValue = true
			continue
		}
		clean = append(clean, a)
	}
	return clean
}

// isTerminal reports whether standard input is a terminal. The ioctl request
// itself is platform-specific and lives in the build-tagged termios files.
func isTerminal() bool {
	var termios syscall.Termios
	return getTermios(os.Stdin.Fd(), &termios) == nil
}

// readStdinLine reads one line from the shared stdin reader, trimming the
// trailing newline. A final line without a newline (EOF) is returned as-is.
func readStdinLine() (string, error) {
	line, err := stdinReader.ReadString('\n')
	if err != nil && line == "" {
		return "", err
	}
	return strings.TrimRight(line, "\r\n"), nil
}

// readFileBase64 reads the named file and returns its content encoded as
// standard base64 on a single line, with no added whitespace or line breaks
// (equivalent to `base64 -w 0 <file>`).
func readFileBase64(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", fmt.Errorf("could not read file %q: %w", path, err)
	}
	return base64.StdEncoding.EncodeToString(data), nil
}

// decodeBase64 decodes a base64 value, ignoring any whitespace so wrapped
// output (for example `base64` at the default 76 columns) is accepted. Both
// padded and unpadded standard encodings are supported; decoding is strict, so
// non-canonical trailing bits are rejected.
func decodeBase64(value string) ([]byte, error) {
	compact := strings.Map(func(r rune) rune {
		if unicode.IsSpace(r) {
			return -1
		}
		return r
	}, value)
	if compact == "" {
		return []byte{}, nil
	}
	if data, err := base64.StdEncoding.Strict().DecodeString(compact); err == nil {
		return data, nil
	}
	if data, err := base64.RawStdEncoding.Strict().DecodeString(compact); err == nil {
		return data, nil
	}
	return nil, fmt.Errorf("value is not valid base64")
}

// promptPassword prints prompt on stderr and reads one line with echo disabled.
func promptPassword(prompt string) (string, error) {
	fmt.Fprint(os.Stderr, prompt)
	fd := os.Stdin.Fd()

	var oldState syscall.Termios
	if err := getTermios(fd, &oldState); err != nil {
		return "", fmt.Errorf("could not read terminal state: %v", err)
	}
	newState := oldState
	newState.Lflag &^= syscall.ECHO
	if err := setTermios(fd, &newState); err != nil {
		return "", fmt.Errorf("could not disable terminal echo: %v", err)
	}
	defer func() {
		setTermios(fd, &oldState)
		fmt.Fprintln(os.Stderr)
	}()

	line, err := readStdinLine()
	if err != nil && line == "" {
		return "", err
	}
	return line, nil
}

// ---------------------------------------------------------------------
// Database opening / saving
// ---------------------------------------------------------------------

// lockDB takes an exclusive advisory lock on a stable sidecar file next to
// the database, so concurrent kp writers cannot interleave open->save cycles.
// A sidecar is used instead of the database itself because saveDB replaces the
// database via rename, and a lock on the old inode would not protect the new
// one. The descriptor is stored in the package-level dbLockFile so Go's
// finalizer cannot close it (and drop the lock) while the command is still
// running; the OS releases the lock on process exit. Unix-only, like the
// clipboard helpers below. Writers must call openDBLocked.
func lockDB(dbFile string) error {
	lockFile, err := os.OpenFile(dbFile+".lock", os.O_RDWR|os.O_CREATE, 0600)
	if err != nil {
		return fmt.Errorf("could not open lock file for %q: %w", dbFile, err)
	}
	if err := syscall.Flock(int(lockFile.Fd()), syscall.LOCK_EX); err != nil {
		lockFile.Close()
		return fmt.Errorf("could not lock database %q: %w", dbFile, err)
	}
	dbLockFile = lockFile
	return nil
}

// openDBLocked serializes writers by taking the database lock before reading,
// then opens the database. Use it for any command that calls saveDB.
func openDBLocked(dbFile string, auth authConfig) (*gokeepasslib.Database, error) {
	if err := lockDB(dbFile); err != nil {
		return nil, err
	}
	return openDB(dbFile, auth)
}

// buildCredentials constructs the credentials for the resolved auth method.
func buildCredentials(auth authConfig) (*gokeepasslib.DBCredentials, error) {
	switch auth.method {
	case "keyfile":
		credentials, err := gokeepasslib.NewKeyCredentials(auth.keyFile)
		if err != nil {
			return nil, fmt.Errorf("could not read key file %q: %w", auth.keyFile, err)
		}
		return credentials, nil
	case "password":
		return gokeepasslib.NewPasswordCredentials(auth.password), nil
	case "both":
		credentials, err := gokeepasslib.NewPasswordAndKeyCredentials(auth.password, auth.keyFile)
		if err != nil {
			return nil, fmt.Errorf("could not read key file %q: %w", auth.keyFile, err)
		}
		return credentials, nil
	default:
		return nil, fmt.Errorf("invalid auth method %q", auth.method)
	}
}

// openDB reads the database without locking. Safe for readers because saveDB
// swaps the file atomically via rename, so readers only ever see a complete
// old or new database.
func openDB(dbFile string, auth authConfig) (*gokeepasslib.Database, error) {
	credentials, err := buildCredentials(auth)
	if err != nil {
		return nil, err
	}

	file, err := os.Open(dbFile)
	if err != nil {
		return nil, fmt.Errorf("could not open database %q: %w", dbFile, err)
	}
	defer file.Close()

	db := gokeepasslib.NewDatabase()
	db.Credentials = credentials
	if err := gokeepasslib.NewDecoder(file).Decode(db); err != nil {
		return nil, fmt.Errorf("could not decode %q: %w", dbFile, err)
	}
	if err := db.UnlockProtectedEntries(); err != nil {
		return nil, fmt.Errorf("could not unlock protected entries: %w", err)
	}
	return db, nil
}

func saveDB(db *gokeepasslib.Database, dbFile string) error {
	if err := db.LockProtectedEntries(); err != nil {
		return fmt.Errorf("could not lock protected entries: %w", err)
	}

	// Preserve the original permissions; a secrets database is normally 0600,
	// and os.Create would widen it to 0644 (0666 &^ umask).
	mode := os.FileMode(0600)
	if info, err := os.Stat(dbFile); err == nil {
		mode = info.Mode().Perm()
	}

	tmp := dbFile + ".tmp"
	file, err := os.OpenFile(tmp, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, mode)
	if err != nil {
		return fmt.Errorf("could not create temporary file: %w", err)
	}

	encoder := gokeepasslib.NewEncoder(file)
	if err := encoder.Encode(db); err != nil {
		file.Close()
		os.Remove(tmp)
		return fmt.Errorf("could not encode database: %w", err)
	}
	if err := file.Close(); err != nil {
		os.Remove(tmp)
		return err
	}
	// A pre-existing temp file keeps its own mode, so enforce the intended one.
	if err := os.Chmod(tmp, mode); err != nil {
		os.Remove(tmp)
		return fmt.Errorf("could not set permissions on temporary file: %w", err)
	}
	if err := os.Rename(tmp, dbFile); err != nil {
		return fmt.Errorf("could not replace %q: %w", dbFile, err)
	}
	return nil
}

// ---------------------------------------------------------------------
// Group / entry navigation
// ---------------------------------------------------------------------

// splitPath separates "group/subgroup/title" into (["group","subgroup"], "title").
func splitPath(path string) ([]string, string) {
	parts := strings.Split(strings.Trim(path, "/"), "/")
	if len(parts) == 0 {
		return nil, ""
	}
	return parts[:len(parts)-1], parts[len(parts)-1]
}

func findGroup(root *gokeepasslib.Group, parts []string) *gokeepasslib.Group {
	current := root
	for _, part := range parts {
		idx := -1
		for i := range current.Groups {
			if strings.EqualFold(current.Groups[i].Name, part) {
				idx = i
				break
			}
		}
		if idx == -1 {
			return nil
		}
		current = &current.Groups[idx]
	}
	return current
}

func findOrCreateGroup(root *gokeepasslib.Group, parts []string) *gokeepasslib.Group {
	current := root
	for _, part := range parts {
		idx := -1
		for i := range current.Groups {
			if strings.EqualFold(current.Groups[i].Name, part) {
				idx = i
				break
			}
		}
		if idx == -1 {
			newGroup := gokeepasslib.NewGroup()
			newGroup.Name = part
			current.Groups = append(current.Groups, newGroup)
			idx = len(current.Groups) - 1
		}
		current = &current.Groups[idx]
	}
	return current
}

func findEntryInGroup(group *gokeepasslib.Group, title string) *gokeepasslib.Entry {
	for i := range group.Entries {
		if strings.EqualFold(group.Entries[i].GetTitle(), title) {
			return &group.Entries[i]
		}
	}
	return nil
}

func findEntryRecursive(group *gokeepasslib.Group, title string) *gokeepasslib.Entry {
	if e := findEntryInGroup(group, title); e != nil {
		return e
	}
	for i := range group.Groups {
		if e := findEntryRecursive(&group.Groups[i], title); e != nil {
			return e
		}
	}
	return nil
}

// resolveEntry resolves an entry by path. A path with explicit group parts
// ("group/subgroup/title") must match that exact group path; a bare title
// ("gmail") is searched recursively across the database (case-insensitive,
// first match). There is no cross-group fallback for explicit paths, so a
// missing work/gmail never resolves to personal/gmail.
func resolveEntry(root *gokeepasslib.Group, path string) (*gokeepasslib.Entry, error) {
	groupParts, title := splitPath(path)
	if title == "" {
		return nil, fmt.Errorf("empty entry path")
	}

	if len(groupParts) > 0 {
		group := findGroup(root, groupParts)
		if group == nil {
			return nil, fmt.Errorf("entry not found: %s", path)
		}
		if e := findEntryInGroup(group, title); e != nil {
			return e, nil
		}
		return nil, fmt.Errorf("entry not found: %s", path)
	}

	if e := findEntryRecursive(root, title); e != nil {
		return e, nil
	}

	return nil, fmt.Errorf("entry not found: %s", path)
}

// rootGroup returns the database's root group, or an error when the database
// has no groups at all.
func rootGroup(db *gokeepasslib.Database) (*gokeepasslib.Group, error) {
	if len(db.Content.Root.Groups) == 0 {
		return nil, fmt.Errorf("database has no root group")
	}
	return &db.Content.Root.Groups[0], nil
}

func fieldValue(entry *gokeepasslib.Entry, key string) string {
	v := entry.Get(key)
	if v == nil {
		return ""
	}
	return v.Value.Content
}

// ---------------------------------------------------------------------
// Commands
// ---------------------------------------------------------------------

func cmdShowField(dbFile string, auth authConfig, args []string, field, cmd string) error {
	args = takeDecode(takeNoClipboard(args))
	if len(args) < 1 {
		return fmt.Errorf("usage: kp %s <entry/path> [--decode]", cmd)
	}
	db, err := openDB(dbFile, auth)
	if err != nil {
		return err
	}

	root, err := rootGroup(db)
	if err != nil {
		return err
	}

	entry, err := resolveEntry(root, args[0])
	if err != nil {
		return err
	}

	var value string
	switch field {
	case "Password":
		value = entry.GetPassword()
	case "UserName":
		value = fieldValue(entry, "UserName")
	default:
		value = fieldValue(entry, field)
	}

	if decodeValue {
		return outputDecoded(value)
	}
	return output(value)
}

func cmdShow(dbFile string, auth authConfig, args []string) error {
	if len(args) < 1 {
		return fmt.Errorf("usage: kp show <entry/path>")
	}
	db, err := openDB(dbFile, auth)
	if err != nil {
		return err
	}

	root, err := rootGroup(db)
	if err != nil {
		return err
	}

	entry, err := resolveEntry(root, args[0])
	if err != nil {
		return err
	}

	fmt.Printf("Title:    %s\n", entry.GetTitle())
	fmt.Printf("UserName: %s\n", fieldValue(entry, "UserName"))
	fmt.Printf("Password: %s\n", entry.GetPassword())
	fmt.Printf("URL:      %s\n", fieldValue(entry, "URL"))
	fmt.Printf("Notes:    %s\n", fieldValue(entry, "Notes"))
	return nil
}

// cmdAttr lists all attributes (fields) of an entry, including
// custom ones, or prints/copies the value of a specific one with -a <key>.
// Equivalent to `keepassxc-cli attr <entry>` / `attr <entry> -a <key>`.
func cmdAttr(dbFile string, auth authConfig, args []string) error {
	args = takeDecode(takeNoClipboard(args))
	if len(args) < 1 {
		return fmt.Errorf("usage: kp attr <entry/path> [-a <key>] [--decode]")
	}

	path := args[0]
	var attrName string
	rest := args[1:]
	for i := 0; i < len(rest); i++ {
		switch rest[i] {
		case "-a":
			if i+1 >= len(rest) {
				return fmt.Errorf("missing value for -a")
			}
			attrName = rest[i+1]
			i++
		default:
			return fmt.Errorf("unknown option: %s", rest[i])
		}
	}

	if decodeValue && attrName == "" {
		return fmt.Errorf("--decode requires -a <key>")
	}

	db, err := openDB(dbFile, auth)
	if err != nil {
		return err
	}

	root, err := rootGroup(db)
	if err != nil {
		return err
	}

	entry, err := resolveEntry(root, path)
	if err != nil {
		return err
	}

	if attrName != "" {
		v := entry.Get(attrName)
		if v == nil {
			return fmt.Errorf("attribute not found: %s", attrName)
		}
		if decodeValue {
			return outputDecoded(v.Value.Content)
		}
		return output(v.Value.Content)
	}

	// Without -a: list the names of all attributes (like
	// `keepassxc-cli attr` without additional arguments).
	for _, v := range entry.Values {
		protected := ""
		if v.Value.Protected.Bool {
			protected = " (protected)"
		}
		fmt.Printf("%s%s\n", v.Key, protected)
	}
	return nil
}

// isSetAttrFlag reports whether arg is a flag recognized by cmdSetAttr. It is
// used so -file does not silently consume a following flag as its path.
func isSetAttrFlag(arg string) bool {
	switch arg {
	case "-p", "-file", "--file", "-stdin":
		return true
	}
	return strings.HasPrefix(arg, "-file=") || strings.HasPrefix(arg, "--file=")
}

// cmdSetAttr creates or updates an attribute (field) of an entry.
//
// Usage:
//
//	kp setattr <entry/path> <key> <value> [-p]
//	kp setattr <entry/path> <key> -file <path> [-p]   (file content stored base64-encoded)
//	kp setattr <entry/path> <key> --file <path> [-p]  (same as -file)
//
// With -file/--file the named file is read and its content is stored as
// single-line standard base64 with no whitespace, equivalent to calling
// `base64 -w 0` on the file first. Use --decode on the read commands to get
// the original bytes back.
//
// If the attribute already exists, it is overwritten; otherwise, it is added as a
// new custom field of the entry. With -p, the value is stored
// protected (encrypted in memory/on disk), just like the password.
func cmdSetAttr(dbFile string, auth authConfig, args []string) error {
	if len(args) < 2 {
		return fmt.Errorf("usage: kp setattr <entry/path> <key> <value|-file <path>> [-p]")
	}

	path := args[0]
	attrName := args[1]
	rest := args[2:]

	if attrName == "" {
		return fmt.Errorf("attribute key cannot be empty")
	}

	var value string
	filePath := ""
	fromFile := false
	protected := false
	haveValue := false

	for i := 0; i < len(rest); i++ {
		opt := rest[i]
		switch {
		case opt == "-p":
			protected = true
		case opt == "-stdin":
			return fmt.Errorf("-stdin was removed; use -file <path>")
		case opt == "-file" || opt == "--file":
			if fromFile {
				return fmt.Errorf("duplicate %s option", opt)
			}
			if i+1 >= len(rest) || isSetAttrFlag(rest[i+1]) {
				return fmt.Errorf("missing value for %s", opt)
			}
			filePath = rest[i+1]
			fromFile = true
			i++
		case strings.HasPrefix(opt, "-file="):
			if fromFile {
				return fmt.Errorf("duplicate -file option")
			}
			filePath = strings.TrimPrefix(opt, "-file=")
			fromFile = true
		case strings.HasPrefix(opt, "--file="):
			if fromFile {
				return fmt.Errorf("duplicate --file option")
			}
			filePath = strings.TrimPrefix(opt, "--file=")
			fromFile = true
		case !haveValue && !fromFile:
			value = opt
			haveValue = true
		default:
			if fromFile {
				return fmt.Errorf("cannot use -file together with a value")
			}
			return fmt.Errorf("unexpected argument")
		}
	}

	if fromFile && haveValue {
		return fmt.Errorf("cannot use -file together with a value")
	}
	if fromFile && filePath == "" {
		return fmt.Errorf("file path cannot be empty")
	}
	if !haveValue && !fromFile {
		return fmt.Errorf("missing value: use <value> or -file <path>")
	}

	if fromFile {
		encoded, err := readFileBase64(filePath)
		if err != nil {
			return err
		}
		value = encoded
	}

	db, err := openDBLocked(dbFile, auth)
	if err != nil {
		return err
	}

	root, err := rootGroup(db)
	if err != nil {
		return err
	}

	entry, err := resolveEntry(root, path)
	if err != nil {
		return err
	}

	newVal := gokeepasslib.ValueData{
		Key:   attrName,
		Value: gokeepasslib.V{Content: value},
	}
	if protected {
		newVal.Value.Protected = w.NewBoolWrapper(true)
	}

	found := false
	for i := range entry.Values {
		if entry.Values[i].Key == attrName {
			entry.Values[i] = newVal
			found = true
			break
		}
	}
	if !found {
		entry.Values = append(entry.Values, newVal)
	}

	if err := saveDB(db, dbFile); err != nil {
		return err
	}

	action := "created"
	if found {
		action = "updated"
	}
	fmt.Printf("Attribute %q %s in %s\n", attrName, action, path)
	return nil
}

func cmdList(dbFile string, auth authConfig, args []string) error {
	db, err := openDB(dbFile, auth)
	if err != nil {
		return err
	}

	root, err := rootGroup(db)
	if err != nil {
		return err
	}
	target := root
	if len(args) > 0 && args[0] != "" {
		parts := strings.Split(strings.Trim(args[0], "/"), "/")
		target = findGroup(root, parts)
		if target == nil {
			return fmt.Errorf("group not found: %s", args[0])
		}
	}

	printGroup(target, "")
	return nil
}

func printGroup(group *gokeepasslib.Group, prefix string) {
	subgroups := make([]*gokeepasslib.Group, 0, len(group.Groups))
	for i := range group.Groups {
		subgroups = append(subgroups, &group.Groups[i])
	}
	entries := make([]*gokeepasslib.Entry, 0, len(group.Entries))
	for i := range group.Entries {
		entries = append(entries, &group.Entries[i])
	}

	sort.Slice(subgroups, func(i, j int) bool {
		return lessNameFold(subgroups[i].Name, subgroups[j].Name)
	})
	sort.Slice(entries, func(i, j int) bool {
		return lessNameFold(entries[i].GetTitle(), entries[j].GetTitle())
	})

	for _, g := range subgroups {
		fmt.Printf("%s%s/\n", prefix, g.Name)
		printGroup(g, prefix+g.Name+"/")
	}
	for _, e := range entries {
		fmt.Printf("%s%s\n", prefix, e.GetTitle())
	}
}

// lessNameFold compares two names case-insensitively; if their lowercase
// versions match, it breaks ties with a normal comparison.
func lessNameFold(a, b string) bool {
	la, lb := strings.ToLower(a), strings.ToLower(b)
	if la == lb {
		return a < b
	}
	return la < lb
}

// cmdFind searches the entire database for entries whose title or full path
// (groups + title, as shown by `kp ls`) contains <text>. The
// comparison is case-insensitive. It displays the full path of
// each match.
func cmdFind(dbFile string, auth authConfig, args []string) error {
	if len(args) < 1 {
		return fmt.Errorf("usage: kp find <text>")
	}

	db, err := openDB(dbFile, auth)
	if err != nil {
		return err
	}

	query := args[0]
	if query == "" {
		return fmt.Errorf("search text cannot be empty")
	}
	lowerQuery := strings.ToLower(query)

	root, err := rootGroup(db)
	if err != nil {
		return err
	}
	var matches []string
	collectMatchingPaths(root, "", lowerQuery, &matches)
	if len(matches) == 0 {
		return fmt.Errorf("no matches for %q", query)
	}

	for _, m := range matches {
		fmt.Println(m)
	}
	return nil
}

// collectMatchingPaths accumulates in out the full path of entries whose
// path (groups + title) contains text (already lowercased).
func collectMatchingPaths(group *gokeepasslib.Group, prefix, text string, out *[]string) {
	for i := range group.Groups {
		g := &group.Groups[i]
		collectMatchingPaths(g, prefix+g.Name+"/", text, out)
	}
	for i := range group.Entries {
		path := prefix + group.Entries[i].GetTitle()
		if strings.Contains(strings.ToLower(path), text) {
			*out = append(*out, path)
		}
	}
}

func cmdAdd(dbFile string, auth authConfig, args []string) error {
	if len(args) < 1 {
		return fmt.Errorf("usage: kp add <entry/path> -u <username> -p")
	}

	path := args[0]
	var username string
	readPassword := false

	rest := args[1:]
	for i := 0; i < len(rest); i++ {
		switch rest[i] {
		case "-u":
			if i+1 >= len(rest) {
				return fmt.Errorf("missing value for -u")
			}
			username = rest[i+1]
			i++
		case "-p":
			readPassword = true
		default:
			return fmt.Errorf("unknown option: %s", rest[i])
		}
	}

	var password string
	if readPassword {
		password, _ = readStdinLine()
	}

	db, err := openDBLocked(dbFile, auth)
	if err != nil {
		return err
	}

	groupParts, title := splitPath(path)
	if title == "" {
		return fmt.Errorf("empty entry path")
	}

	root, err := rootGroup(db)
	if err != nil {
		return err
	}
	group := findOrCreateGroup(root, groupParts)

	if e := findEntryInGroup(group, title); e != nil {
		return fmt.Errorf("an entry named %q already exists in that group", title)
	}

	entry := gokeepasslib.NewEntry()
	entry.Values = append(entry.Values, mkValue("Title", title))
	entry.Values = append(entry.Values, mkValue("UserName", username))
	entry.Values = append(entry.Values, mkProtectedValue("Password", password))
	group.Entries = append(group.Entries, entry)

	if err := saveDB(db, dbFile); err != nil {
		return err
	}

	fmt.Printf("Entry added: %s\n", path)
	return nil
}

// cmdSet updates the password of an existing entry. It follows the same
// pattern as cmdAdd: -p indicates that the new password is read from stdin.
func cmdSet(dbFile string, auth authConfig, args []string) error {
	if len(args) < 1 {
		return fmt.Errorf("usage: kp set <entry/path> -p")
	}

	path := args[0]
	readPassword := false

	rest := args[1:]
	for i := 0; i < len(rest); i++ {
		switch rest[i] {
		case "-p":
			readPassword = true
		default:
			return fmt.Errorf("unknown option: %s", rest[i])
		}
	}

	if !readPassword {
		return fmt.Errorf("missing -p (the new password is read from stdin)")
	}

	password, _ := readStdinLine()

	db, err := openDBLocked(dbFile, auth)
	if err != nil {
		return err
	}

	root, err := rootGroup(db)
	if err != nil {
		return err
	}

	entry, err := resolveEntry(root, path)
	if err != nil {
		return err
	}

	newVal := mkProtectedValue("Password", password)

	found := false
	for i := range entry.Values {
		if entry.Values[i].Key == "Password" {
			entry.Values[i] = newVal
			found = true
			break
		}
	}
	if !found {
		entry.Values = append(entry.Values, newVal)
	}

	if err := saveDB(db, dbFile); err != nil {
		return err
	}

	fmt.Printf("Password updated: %s\n", path)
	return nil
}

// findEntryParent returns the group containing the entry identified by path,
// along with the entry itself. Like resolveEntry, an explicit group path must
// match exactly (no cross-group fallback), while a bare title is searched
// recursively across the database.
func findEntryParent(root *gokeepasslib.Group, path string) (*gokeepasslib.Group, *gokeepasslib.Entry) {
	groupParts, title := splitPath(path)
	if title == "" {
		return nil, nil
	}
	if len(groupParts) > 0 {
		group := findGroup(root, groupParts)
		if group == nil {
			return nil, nil
		}
		return group, findEntryInGroup(group, title)
	}
	return findEntryParentRecursive(root, title)
}

func findEntryParentRecursive(group *gokeepasslib.Group, title string) (*gokeepasslib.Group, *gokeepasslib.Entry) {
	if e := findEntryInGroup(group, title); e != nil {
		return group, e
	}
	for i := range group.Groups {
		if g, e := findEntryParentRecursive(&group.Groups[i], title); e != nil {
			return g, e
		}
	}
	return nil, nil
}

// cmdRm deletes an entry from the database and saves the changes.
func cmdRm(dbFile string, auth authConfig, args []string) error {
	if len(args) < 1 {
		return fmt.Errorf("usage: kp rm <entry/path>")
	}

	path := args[0]
	db, err := openDBLocked(dbFile, auth)
	if err != nil {
		return err
	}

	root, err := rootGroup(db)
	if err != nil {
		return err
	}
	group, entry := findEntryParent(root, path)
	if entry == nil {
		return fmt.Errorf("entry not found: %s", path)
	}

	removed := false
	for i := range group.Entries {
		if &group.Entries[i] == entry {
			group.Entries = append(group.Entries[:i], group.Entries[i+1:]...)
			removed = true
			break
		}
	}
	if !removed {
		return fmt.Errorf("entry not found: %s", path)
	}

	if err := saveDB(db, dbFile); err != nil {
		return err
	}

	fmt.Printf("Entry deleted: %s\n", path)
	return nil
}

func mkValue(key, value string) gokeepasslib.ValueData {
	return gokeepasslib.ValueData{Key: key, Value: gokeepasslib.V{Content: value}}
}

func mkProtectedValue(key, value string) gokeepasslib.ValueData {
	return gokeepasslib.ValueData{
		Key:   key,
		Value: gokeepasslib.V{Content: value, Protected: w.NewBoolWrapper(true)},
	}
}

// ---------------------------------------------------------------------
// Output: clipboard if a graphical environment is available, otherwise stdout
// ---------------------------------------------------------------------

func hasDisplay() bool {
	return os.Getenv("DISPLAY") != "" || os.Getenv("WAYLAND_DISPLAY") != ""
}

func output(value string) error {
	if noClipboard || !hasDisplay() {
		fmt.Println(value)
		return nil
	}
	return copyToClipboard(value)
}

// outputDecoded decodes a base64 value and writes the original bytes: raw to
// stdout (no added newline, so binary content round-trips), or to the
// clipboard when one is available.
func outputDecoded(encoded string) error {
	data, err := decodeBase64(encoded)
	if err != nil {
		return err
	}
	if noClipboard || !hasDisplay() {
		_, err := os.Stdout.Write(data)
		return err
	}
	return copyToClipboard(string(data))
}

func copyToClipboard(value string) error {
	tools := []struct {
		name string
		args []string
	}{
		{"pbcopy", nil},
		{"xclip", []string{"-selection", "clipboard"}},
		{"xsel", []string{"--clipboard", "--input"}},
		{"wl-copy", nil},
	}

	for _, t := range tools {
		path, err := exec.LookPath(t.name)
		if err != nil {
			continue
		}
		cmd := exec.Command(path, t.args...)
		cmd.Stdin = strings.NewReader(value)
		if err := cmd.Run(); err != nil {
			return fmt.Errorf("failed to copy with %s: %w", t.name, err)
		}
		fmt.Println("Copied to clipboard")
		return nil
	}

	return fmt.Errorf("no clipboard tool found (install pbcopy, xclip, xsel, or wl-clipboard)")
}
