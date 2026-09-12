# version

## Purpose

Report the version of the running `kp` binary so users and scripts can
identify the build, both interactively and from automation.

## Requirements

### Requirement: Version reporting interface

`kp` SHALL expose the running version through the subcommand `kp version`
and the flags `kp --version` and `kp -v`. All three SHALL print the version
string to stdout and exit 0, without opening the database or requiring any
authentication. The version value SHALL be a package-level variable that
defaults to `dev` and SHALL be overridable at build time via
`-ldflags "-X main.version=<value>"`.

#### Scenario: Version subcommand prints the version

- **WHEN** the user runs `kp version`
- **THEN** the version string is printed to stdout and the exit status is 0

#### Scenario: Long and short flags print the version

- **WHEN** the user runs `kp --version` or `kp -v`
- **THEN** the same version string is printed to stdout and the exit status is 0

#### Scenario: Version works without database access

- **WHEN** `kp version` is run with no database file, no key file, and no
  master password configured
- **THEN** it still prints the version and exits 0, because it never opens
  the database

#### Scenario: Build-time injection overrides the default

- **WHEN** `kp` is built with `-ldflags "-X main.version=1.2.3"` and the
  resulting binary is run with `kp version`
- **THEN** it prints `1.2.3` instead of `dev`

### Requirement: Version is discoverable via usage

The `version` command SHALL be listed in `printUsage()` together with the
other subcommands, and the `--version`/`-v` flags SHALL be mentioned there.

#### Scenario: Help lists version

- **WHEN** the user runs `kp help`, `kp -h`, or `kp --help`
- **THEN** the usage output includes `version` with a one-line description
  and mentions `--version`/`-v`
