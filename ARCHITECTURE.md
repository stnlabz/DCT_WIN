# DCT_WIN Architecture

## 1. Purpose

This document defines the initial architecture for DCT_WIN, the STN-LABZ Developers Compression Tool for Windows.

DCT_WIN is a local release-packaging utility. Its mission is to accept a project directory, produce defined distribution artifacts, calculate verification hashes, generate a release manifest, and publish those results into a predictable output structure.

## 2. Architectural Boundary

DCT_WIN targets Windows.

The implementation will not require source-level compatibility with the Linux DCT project. Compatibility will be evaluated at the behavior and artifact level where useful.

Platform-specific behavior will be explicit.

## 3. Implementation Language

DCT_WIN is implemented in Go.

Go was retained because the project is primarily concerned with:

- filesystem traversal;
- archive generation;
- hashing;
- manifest generation;
- controlled process execution where unavoidable;
- portable and testable release tooling.

## 4. Proposed Processing Pipeline

```text
Input Project
     |
     v
Validate Input
     |
     v
Stage / Read Source
     |
     v
Create Artifacts
     |
     v
Generate Hashes
     |
     v
Optional Signing
     |
     v
Generate Manifest
     |
     v
Publish Output
     |
     v
Report Result
```

Each stage will fail explicitly when a required operation cannot be completed.

## 5. Native-Go Preference

Where practical, DCT_WIN will use Go libraries instead of external executables.

Initial preferred native implementations:

- ZIP creation;
- TAR creation;
- GZIP compression;
- MD5 hashing where legacy compatibility is required;
- SHA-1 hashing where legacy compatibility is required;
- SHA-256 hashing;
- filesystem copy and move operations;
- release manifest generation.

BZIP2 output requires an explicit implementation decision because the Go standard library does not provide a bzip2 writer.

Signing remains an optional subsystem until an approved Windows signing mechanism is selected.

## 6. Filesystem Handling

DCT_WIN will account for Windows filesystem behavior, including:

- drive letters;
- backslash and normalized paths;
- cross-volume source movement;
- rename failures across filesystems or volumes;
- file locking;
- destination collisions;
- Unicode-capable path handling through Go and the Windows runtime.

A failed `rename` operation will not be assumed to mean that a move is impossible. A controlled copy-and-delete fallback may be used where policy permits.

## 7. Artifact Integrity

SHA-256 is the primary integrity algorithm.

MD5 and SHA-1 may be generated only for legacy compatibility and will not be treated as equivalent security controls.

Hash generation will operate on the final artifact bytes intended for publication.

## 8. Signing Boundary

Signing is distinct from integrity hashing.

DCT_WIN will not require a signing utility merely to package and hash a project.

When signing is enabled:

1. the signing mechanism will be explicitly configured;
2. failure to sign an artifact will be reported;
3. the manifest will accurately state whether a signature exists;
4. DCT_WIN will not claim that an unsigned artifact was signed.

## 9. Manifest

The release manifest will describe the artifacts actually produced.

At minimum it should identify:

- project name;
- release version;
- build timestamp;
- artifact filename;
- SHA-256 hash;
- signature state where applicable.

Manifest output will be deterministic in structure. Artifact ordering will be stable.

## 10. External Dependencies

External dependencies will be minimized.

Any external executable that remains required will be:

- documented;
- versionable;
- explicitly located;
- validated before use;
- treated as a controlled dependency rather than assumed to exist in `%PATH%`.

## 11. Failure Model

DCT_WIN will prefer hard, visible failure over incomplete publication.

A packaging operation must not report success when required artifacts, hashes, or manifest data are missing.

Partial output from a failed run will be identifiable and must not be silently represented as a completed release.

## 12. Qualification

DCT_WIN will undergo project qualification before being treated as a trusted release-production tool.

Qualification requirements will be defined as implementation stabilizes.
