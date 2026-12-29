# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/).

## [v0.18.14] - 2026-12-29

### Changed
- Bundle KAI Scheduler v0.18.13

## [v0.18.13] - 2026-12-27

### Changed
- Bundle KAI Scheduler v0.18.12

## [v0.18.12] - 2026-12-20

### Changed
- Bundle KAI Scheduler v0.18.11

## [v0.18.11] - 2026-12-13

### Changed
- Bundle KAI Scheduler v0.18.10

## [v0.18.10] - 2026-11-26

### Changed
- Keep SchedulingShard fields and args a node pool doesn't set instead of overwriting them

## [v0.18.9] - 2026-11-25

### Changed
- Bundle KAI Scheduler v0.18.9

## [v0.18.8] - 2026-11-12

### Changed
- Bundle KAI Scheduler v0.18.8

## [v0.18.7] - 2026-11-04

### Changed
- Bundle KAI Scheduler v0.18.7

## [v0.18.6] - 2026-10-18

### Changed
- Bundle KAI Scheduler v0.18.6

## [v0.18.5] - 2026-10-14

### Added
- Helm chart OCI tags without v prefix, enabling semver ranges like ~0.18.0

### Changed
- KAI Scheduler is bundled by version range ~0.18.0, so patch releases pick up its newest patch

## [v0.18.4] - 2026-10-12

### Changed
- Bundle KAI Scheduler v0.18.4
- Bundle KAI Scheduler v0.18.5

### Fixed
- Update go.mongodb.org/mongo-driver/v2 to v2.9.1 to fix CVE-2026-88031

## [v0.18.3] - 2026-10-06

### Changed
- Bundle KAI Scheduler v0.18.3

### Fixed
- Adopt a pre-existing Service on upgrade, fixing pod-group-assigner stuck without certificates on OpenShift

## [v0.18.2] - 2026-10-01

### Changed
- Bundle KAI Scheduler v0.18.2

## [v0.18.1] - 2026-09-29

### Changed
- Bundle KAI Scheduler v0.18.1, which fixes known CVEs in go-openapi/swag, golang.org/x/crypto and golang.org/x/mod

### Fixed
- Keep a placed PodGroup on its node pool after KAI Scheduler clears its scheduling conditions

## [v0.18.0] - 2026-09-28

### Added
- Publish development images and chart on merges to main

### Changed
- Service images are now built on scratch instead of distroless
- Helm hook Jobs run a Go binary on scratch instead of an Alpine image with kubectl
- Helm hook Jobs honour global.fipsMode at run time, like the services
- global.fipsMode covers the bundled scheduler, must be a string, and adds tlsmlkem=0 when "only"
- Bundle KAI Scheduler v0.18.0, now also the minimum supported version

### Fixed
- The operator takes ownership of an object that already exists instead of failing the reconcile

## [v0.0.3] - 2026-09-20

### Added
- Bind a project namespace's own service account from a project RoleBinding

## [v0.0.2] - 2026-09-20

### Added
- Attach images.yaml listing every release image with its per-platform digest to each GitHub Release

## [v0.0.1] - 2026-09-16
