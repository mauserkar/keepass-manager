# release-pipeline

## Purpose

Automated verification and distribution of the `kp` CLI: CI checks every push and pull request, and tag pushes publish version-stamped multi-platform binaries through GitHub Releases.

## Requirements

### Requirement: Continuous integration verification

On every push and pull_request, the CI workflow SHALL set up Go using the version declared in `src/go.mod` (via `actions/setup-go` with `go-version-file: src/go.mod`) and then, from `src/`, run `gofmt -l .` (failing when output is non-empty), `go vet ./...`, and `go build ./...`. The workflow SHALL NOT include a test step because no test suite exists.

#### Scenario: Push triggers verification

- **WHEN** a commit is pushed to any branch or a pull request is opened/updated
- **THEN** the CI workflow runs the Go setup plus the `gofmt`, `go vet`, and `go build` steps from `src/`

#### Scenario: Formatting failure blocks CI

- **WHEN** `gofmt -l .` run from `src/` prints any file name
- **THEN** the CI workflow fails

#### Scenario: Vet or build failure blocks CI

- **WHEN** `go vet ./...` or `go build ./...` run from `src/` exits non-zero
- **THEN** the CI workflow fails

### Requirement: Tag-triggered multi-platform release

On tag pushes matching `v*`, the release workflow SHALL build the `kp` CLI for the full matrix of `linux` and `darwin` operating systems by `amd64` and `arm64` architectures (4 combinations) with `CGO_ENABLED=0`, stamping the version with `-ldflags "-X main.version=<tag>"`, and SHALL publish the resulting binaries to the GitHub Release for that tag. Each binary artifact SHALL use a deterministic name including version, OS, and architecture (e.g. `kp_<version>_<os>_<arch>`). The workflow SHALL use only standard/official actions and SHALL authenticate with the implicit `GITHUB_TOKEN`; no other secrets SHALL be required or committed.

#### Scenario: Version tag publishes four binaries

- **WHEN** a tag matching `v*` (e.g. `v1.2.3`) is pushed
- **THEN** the release workflow builds all 4 OS/arch combinations and attaches the 4 deterministically named binaries to the GitHub Release for that tag

#### Scenario: Released binary reports the tag version

- **WHEN** a published binary is run with `kp version`
- **THEN** it prints the tag value (e.g. `v1.2.3`) instead of the default `dev`

#### Scenario: Non-tag push does not release

- **WHEN** a commit is pushed without a `v*` tag
- **THEN** the release workflow does not run and no GitHub Release is created or modified

### Requirement: Release needs no runtime network access

Published binaries SHALL NOT require network access at runtime to implement the release capability itself; downloading the binary is the only network activity and happens outside `kp`.

#### Scenario: Released binary runs offline

- **WHEN** a published binary is run on a machine without network access
- **THEN** all `kp` subcommands behave exactly as a locally built binary does
