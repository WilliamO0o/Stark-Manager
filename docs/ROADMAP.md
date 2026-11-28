# Stark Manager Roadmap

This roadmap is a proposal based on the code, tests, documentation, and K36 results reviewed on 2026-11-27. Milestone contents may change as hardware testing reveals gaps.

## Current baseline — v0.4.2

### Implemented and validated

- Linux diagnostics for system, memory, battery, block devices, partitions, mounts, bind mounts, and EmulationStation catalog.
- Read-only ROM library inventory with per-system filtering, family grouping, selected ROM/media/save classification, ZIP/7z inspection, Ports inventory, progress reporting, and local JSON cache.
- Cache queries work without mounted cards. K36 tests validated GB and SNES inventories on two mounted cards.
- Local backup roots can be selected and compared read-only. Fixture tests cover SHA-256 equality for standalone ROMs and supported ZIP and 7z members, as well as possible title matches and partial results.
- Automated tests pass; static Linux AMD64 and ARM64 builds have been produced.

### Partial or not yet available

- ROM format rules cover a subset of systems. Some archive formats and system-specific files remain unknown.
- The inventory currently reports TF1/TF2 as unknown. A Btrfs subvolume fixture covers an inconclusive association; linking Btrfs mounts to their backing partitions still needs evidence and additional fixtures.
- Full read-only comparison against both user backups remains to be validated.
- No controller-driven handheld interface, installer, file transfer, bind management, or crash recovery workflow exists yet.

## Proposed milestones

### v0.4.0 — Read and compare local backups

1. Add an explicit library root option for arbitrary local backup folders.
2. Compare two library inventories and report exclusive, shared, and conflicting files.
3. Distinguish byte-identical files from likely same-title ROMs. Hash raw files and supported archive members without extracting to disk.
4. Add fixtures modeled on K36 and R36S backups, including read errors, renamed duplicates, distinct revisions, saves, multidisc sets, and ports.
5. Improve storage fixtures for Btrfs and document confidence levels for volume identity.

Acceptance: compare two temporary fixture trees and report expected matches, exclusive files, and conflicts. Then run read-only against the two user backups and confirm source files remain unchanged.

### v0.5.0 — First handheld interface

1. Add a launcher for EmulationStation Tools.
2. Build a controller-navigable UI for storage and cached library summaries.
3. Show scan progress and update system summaries as each scan finishes.
4. Add a demo mode backed by fixtures for PC development.

Acceptance: launch on K36, navigate with built-in controls, inspect cached summaries, trigger a read-only scan, and return to EmulationStation.

### v0.6.0 — Card identity and profiles

1. Define separate identities for physical card, partition, filesystem, and backup source.
2. Record evidence and confidence for CID, filesystem UUID, PARTUUID, and Stark marker.
3. Add a local registry and optional portable metadata file with no executable instructions.
4. Detect cloned or duplicated identifiers and require explicit resolution.

Acceptance: fixtures cover formatting, cloning, missing CID, duplicate marker, and card movement between slots. Ambiguous identity remains explicitly uncertain.

### v0.7.0 — Safe operation previews

1. Build operation plans for copy, organize, and future bind actions.
2. Check free space, path conflicts, multidisc groups, and PortMaster launcher/data relationships.
3. Show a reviewable dry run before any write feature is introduced.

Acceptance: fixture plans include exact affected paths and expected outcomes while leaving source and destination trees unchanged.

### v0.8.0 — Verified file operations

1. Add copy with SHA-256 verification and temporary destination files.
2. Record operation state and recover or roll back interrupted work.
3. Prevent conflicting simultaneous operations.

Acceptance: injected failures and interruption fixtures never report an incomplete copy as successful and preserve the source.

### v0.9.0 — Reversible bind and installation lifecycle

1. Add bind profiles and boot restoration only after the operation journal is proven.
2. Detect missing cards, changed identity, occupied mount targets, and stale binds.
3. Add reversible install, update, and uninstall flows for the handheld app.

Acceptance: simulated boot scenarios with absent, replaced, and duplicated cards recover only the selected profile. Uninstall removes Stark-owned components while preserving user data.

### v1.0.0 — Stable daily-use release

1. Complete supported-system documentation and recovery instructions.
2. Validate Linux PC and K36 flows, upgrade, rollback, and uninstall.
3. Publish a release with checksums and clear platform support.

Acceptance: a new user can install, inspect, compare, preview, execute supported operations, and recover from a simulated interruption using the documentation.

## Open decisions and risks

- Define whether “same game” means identical ROM bytes or a likely title match across revisions, translations, and patches.
- Keep filesystem UUID, PARTUUID, physical CID, and Stark marker as distinct evidence. None alone survives every format or cloning scenario.
- Decide which systems and archive types are supported before promising comprehensive detection.
- Benchmark handheld scan time and memory use before enabling automatic scans at startup.
- Keep read-only inventory, cache, and compare commands independent from future write operations.
- Confirm reference project license and review relevant files before considering code reuse. The reference repository lists GPL-3.0.

## Suggested GitHub structure

Create one GitHub Milestone per proposed version. Track each numbered item as an Issue and label it `feature`, `testing`, `docs`, or `safety`. Keep milestone scope adjustable until its acceptance criteria pass. Do not treat the version number as final until the release is ready.
