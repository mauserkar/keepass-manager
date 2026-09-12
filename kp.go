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
//	kp setattr <entry/path> <key> -stdin                (value read from stdin)
//	kp setattr <entry/path> <key> <value> -p            (also protected)
//	kp add     <entry/path> -u <username> -p            (password read from stdin)
//	kp set     <entry/path> -p                          (updates the password; read from stdin)
//	kp rm      <entry/path>                             (deletes an entry)
//
// For user, pass, and attr -a, the value is copied to the clipboard if a graphical
// environment is available; add --no-clipboard (in any position) to force it to
// be printed to stdout instead.
//
// "entry/path" supports nested groups separated by "/", e.g.:
//
//	kp pass work/gmail
//
// Environment variables
//
//	KEEPASS_KEY_FILE    -> $HOME/.ssh/secrets.key
//	KEEPASS_DB_FILE     -> $HOME/drive/secrets.kdbx
//
// PATH installation: upon execution, if ~/go/bin/kp does not exist,
// a symlink to the current binary is created and ~/.local/bin is added to the PATH in
package main

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"

	"github.com/tobischo/gokeepasslib/v3"
	w "github.com/tobischo/gokeepasslib/v3/wrappers"
)

// noClipboard prevents clipboard copying and makes user/pass/attr -a
// print to stdout, even when a graphical environment is available.
var noClipboard bool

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

	keyFile := envOr("KEEPASS_KEY_FILE", filepath.Join(home, ".ssh", "secrets.key"))
	dbFile := envOr("KEEPASS_DB_FILE", filepath.Join(home, "drive", "secrets.kdbx"))

	args := os.Args[1:]

	// --no-clipboard forces output to stdout instead of copying to the
	// clipboard. It is accepted in any position and removed from the args.
	clean := make([]string, 0, len(args))
	for _, a := range args {
		switch a {
		case "--no-clipboard":
			noClipboard = true
		default:
			clean = append(clean, a)
		}
	}
	args = clean

	if len(args) == 0 {
		printUsage()
		os.Exit(1)
	}

	cmd := args[0]
	rest := args[1:]

	switch cmd {
	case "user":
		return cmdShowField(dbFile, keyFile, rest, "UserName")
	case "pass":
		return cmdShowField(dbFile, keyFile, rest, "Password")
	case "show":
		return cmdShow(dbFile, keyFile, rest)
	case "ls", "list":
		return cmdList(dbFile, keyFile, rest)
	case "find", "search":
		return cmdFind(dbFile, keyFile, rest)
	case "add":
		return cmdAdd(dbFile, keyFile, rest)
	case "set":
		return cmdSet(dbFile, keyFile, rest)
	case "rm", "del", "delete":
		return cmdRm(dbFile, keyFile, rest)
	case "attr", "attrs":
		return cmdAttr(dbFile, keyFile, rest)
	case "setattr":
		return cmdSetAttr(dbFile, keyFile, rest)
	case "-h", "--help", "help":
		printUsage()
		return nil
	default:
		printUsage()
		return fmt.Errorf("unknown command: %s", cmd)
	}
}

func printUsage() {
	fmt.Println("Usage, extra arg: --no-clipboard, env vars: KEEPASS_KEY_FILE, KEEPASS_DB_FILE")
	fmt.Println("  kp user <entry/path>")
	fmt.Println("  kp pass <entry/path>")
	fmt.Println("  kp show <entry/path>")
	fmt.Println("  kp ls [path]")
	fmt.Println("  kp find <text>                                              (searches entries whose title or path contains the text)")
	fmt.Println("  kp attr <entry/path>                                        (lists all attributes)")
	fmt.Println("  kp attr <entry/path> -a <key>                               (prints/copies an attribute)")
	fmt.Println("  kp setattr <entry/path> <key> <value>                       (creates or updates an attribute)")
	fmt.Println("  kp setattr <entry/path> <key> -stdin                        (value read from stdin)")
	fmt.Println("  kp setattr <entry/path> <key> <value> -p                    (also protected)")
	fmt.Println("  kp add <entry/path> -u <username> -p                        (password from stdin)")
	fmt.Println("  kp set <entry/path> -p                                      (updates the password; read from stdin)")
	fmt.Println("  kp rm <entry/path>                                          (deletes an entry)")
	fmt.Println()
}

func envOr(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

// ---------------------------------------------------------------------
// Database opening / saving
// ---------------------------------------------------------------------

func openDB(dbFile, keyFile string) (*gokeepasslib.Database, error) {
	credentials, err := gokeepasslib.NewKeyCredentials(keyFile)
	if err != nil {
		return nil, fmt.Errorf("could not read key file %q: %w", keyFile, err)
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

	tmp := dbFile + ".tmp"
	file, err := os.Create(tmp)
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

// resolveEntry first searches by the exact path (groups + title), and if it
// cannot find it, falls back to a recursive title search across the database.
func resolveEntry(root *gokeepasslib.Group, path string) (*gokeepasslib.Entry, error) {
	groupParts, title := splitPath(path)
	if title == "" {
		return nil, fmt.Errorf("empty entry path")
	}

	if len(groupParts) > 0 {
		if group := findGroup(root, groupParts); group != nil {
			if e := findEntryInGroup(group, title); e != nil {
				return e, nil
			}
		}
	}

	if e := findEntryRecursive(root, title); e != nil {
		return e, nil
	}

	return nil, fmt.Errorf("entry not found: %s", path)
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

func cmdShowField(dbFile, keyFile string, args []string, field string) error {
	if len(args) < 1 {
		return fmt.Errorf("usage: kp %s <entry/path>", strings.ToLower(field))
	}
	db, err := openDB(dbFile, keyFile)
	if err != nil {
		return err
	}

	entry, err := resolveEntry(&db.Content.Root.Groups[0], args[0])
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

	return output(value)
}

func cmdShow(dbFile, keyFile string, args []string) error {
	if len(args) < 1 {
		return fmt.Errorf("usage: kp show <entry/path>")
	}
	db, err := openDB(dbFile, keyFile)
	if err != nil {
		return err
	}

	entry, err := resolveEntry(&db.Content.Root.Groups[0], args[0])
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
func cmdAttr(dbFile, keyFile string, args []string) error {
	if len(args) < 1 {
		return fmt.Errorf("usage: kp attr <entry/path> [-a <key>]")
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

	db, err := openDB(dbFile, keyFile)
	if err != nil {
		return err
	}

	entry, err := resolveEntry(&db.Content.Root.Groups[0], path)
	if err != nil {
		return err
	}

	if attrName != "" {
		v := entry.Get(attrName)
		if v == nil {
			return fmt.Errorf("attribute not found: %s", attrName)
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

// cmdSetAttr creates or updates an attribute (field) of an entry.
//
// Usage:
//
//	kp setattr <entry/path> <key> <value> [-p]
//	kp setattr <entry/path> <key> -stdin  [-p]    (value read from stdin)
//
// If the attribute already exists, it is overwritten; otherwise, it is added as a
// new custom field of the entry. With -p, the value is stored
// protected (encrypted in memory/on disk), just like the password.
func cmdSetAttr(dbFile, keyFile string, args []string) error {
	if len(args) < 2 {
		return fmt.Errorf("usage: kp setattr <entry/path> <key> <value|-stdin> [-p]")
	}

	path := args[0]
	attrName := args[1]
	rest := args[2:]

	if attrName == "" {
		return fmt.Errorf("attribute key cannot be empty")
	}

	var value string
	fromStdin := false
	protected := false

	if len(rest) > 0 && rest[0] == "-stdin" {
		fromStdin = true
		rest = rest[1:]
	} else if len(rest) > 0 {
		value = rest[0]
		rest = rest[1:]
	} else {
		return fmt.Errorf("missing value: use <value> or -stdin")
	}

	for _, opt := range rest {
		switch opt {
		case "-p":
			protected = true
		default:
			return fmt.Errorf("unknown option: %s", opt)
		}
	}

	if fromStdin {
		reader := bufio.NewReader(os.Stdin)
		line, _ := reader.ReadString('\n')
		value = strings.TrimRight(line, "\r\n")
	}

	db, err := openDB(dbFile, keyFile)
	if err != nil {
		return err
	}

	entry, err := resolveEntry(&db.Content.Root.Groups[0], path)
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

func cmdList(dbFile, keyFile string, args []string) error {
	db, err := openDB(dbFile, keyFile)
	if err != nil {
		return err
	}

	root := &db.Content.Root.Groups[0]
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
func cmdFind(dbFile, keyFile string, args []string) error {
	if len(args) < 1 {
		return fmt.Errorf("usage: kp find <text>")
	}

	db, err := openDB(dbFile, keyFile)
	if err != nil {
		return err
	}

	query := args[0]
	if query == "" {
		return fmt.Errorf("search text cannot be empty")
	}
	lowerQuery := strings.ToLower(query)

	root := &db.Content.Root.Groups[0]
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

func cmdAdd(dbFile, keyFile string, args []string) error {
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
		reader := bufio.NewReader(os.Stdin)
		line, _ := reader.ReadString('\n')
		password = strings.TrimRight(line, "\r\n")
	}

	db, err := openDB(dbFile, keyFile)
	if err != nil {
		return err
	}

	groupParts, title := splitPath(path)
	if title == "" {
		return fmt.Errorf("empty entry path")
	}

	root := &db.Content.Root.Groups[0]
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
func cmdSet(dbFile, keyFile string, args []string) error {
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

	reader := bufio.NewReader(os.Stdin)
	line, _ := reader.ReadString('\n')
	password := strings.TrimRight(line, "\r\n")

	db, err := openDB(dbFile, keyFile)
	if err != nil {
		return err
	}

	entry, err := resolveEntry(&db.Content.Root.Groups[0], path)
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

// findEntryParent searches for an entry by exact path (groups + title) or, if not
// found, recursively by title across the database; it also returns the
// group containing it so it can be deleted.
func findEntryParent(root *gokeepasslib.Group, path string) (*gokeepasslib.Group, *gokeepasslib.Entry) {
	groupParts, title := splitPath(path)
	if title == "" {
		return nil, nil
	}
	if len(groupParts) > 0 {
		if group := findGroup(root, groupParts); group != nil {
			if e := findEntryInGroup(group, title); e != nil {
				return group, e
			}
		}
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
func cmdRm(dbFile, keyFile string, args []string) error {
	if len(args) < 1 {
		return fmt.Errorf("usage: kp rm <entry/path>")
	}

	path := args[0]
	db, err := openDB(dbFile, keyFile)
	if err != nil {
		return err
	}

	root := &db.Content.Root.Groups[0]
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
