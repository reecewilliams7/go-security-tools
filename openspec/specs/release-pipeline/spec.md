# release-pipeline Specification

## Purpose

Defines the checks that run on every change and how a version tag becomes a published release. Implemented in `.github/workflows`, `.goreleaser.yaml` and the `Makefile`.

## Requirements

### Requirement: Continuous integration
Every branch push and pull request SHALL run format, vet, lint, build and race-enabled test checks, in that order, in a job named `build`.

#### Scenario: Unformatted file
- **WHEN** a Go file is not gofmt-clean
- **THEN** CI fails before linting or testing and lists the file

#### Scenario: Reproducing a failure
- **WHEN** a CI step fails
- **THEN** a `make` target runs the same check locally

### Requirement: Stable releases
Pushing a tag `vX.Y.Z` SHALL publish a GitHub release only if the tagged commit is reachable from `main`.

#### Scenario: Tag on a feature branch
- **WHEN** a stable tag points at a commit that is not on `main`
- **THEN** the workflow fails and nothing is published

### Requirement: Pre-releases
Pushing a tag with a suffix, such as `v1.5.0-rc.1`, SHALL publish a GitHub pre-release from any branch.

#### Scenario: Release candidate
- **WHEN** `v1.5.0-rc.1` is pushed from a feature branch
- **THEN** the check that the tag is on `main` is skipped and the release is marked as a pre-release

### Requirement: Release artifacts
A release SHALL contain a separate archive of `gst`, `gst-tui` and `gst-web` for Linux, macOS and Windows on amd64 and arm64, plus `checksums.txt`.

#### Scenario: Archive names
- **WHEN** a release is published
- **THEN** archives are named `<app>_<OS>_<arch>` without a version, with amd64 written as `x64`, as `.zip` on Windows and `.tar.gz` elsewhere

#### Scenario: Build metadata
- **WHEN** a released `gst` runs `gst version`
- **THEN** it reports the tag's version, commit and build date
