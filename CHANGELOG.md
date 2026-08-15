# Changelog

All notable DCT_WIN changes will be recorded in this file.

The project is currently in initial development.

## [Unreleased]

### Added

- Defined DCT_WIN as the STN-LABZ Developers Compression Tool for Windows.
- Established initial repository documentation baseline.
- Defined Windows-native implementation direction.
- Defined native-Go preference for packaging and hashing.
- Defined SHA-256 as the primary integrity hash.
- Defined signing as a separate, optional capability pending implementation decision.
- Established initial architecture, policy, installation, configuration, security, contribution, and roadmap documentation.

### Changed

- DCT_WIN is treated as a distinct Windows implementation rather than a source-level cross-platform modification of the existing DCT project.

### Security

- Release manifests are required to describe only artifacts and signatures actually produced.
- External tool dependencies are treated as explicit trust boundaries.
