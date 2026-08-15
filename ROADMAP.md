# DCT_WIN Roadmap

## Status

**Initial Development**

This roadmap describes the current intended development sequence. It is not a promise of release dates.

## Phase 0 — Repository Foundation

- [x] Define DCT_WIN identity
- [x] Establish project documentation baseline
- [ ] Create initial Windows repository
- [ ] Add Go module and source baseline
- [ ] Establish repository attributes and ignore rules

## Phase 1 — Windows Baseline

- [ ] Build current DCT lineage on Windows
- [ ] Identify Unix-specific external dependencies
- [ ] Define Windows path behavior
- [ ] Define source movement semantics
- [ ] Define publish-directory behavior

## Phase 2 — Native Packaging

- [ ] Implement ZIP generation in Go
- [ ] Implement TAR generation in Go
- [ ] Implement GZIP generation in Go
- [ ] Decide BZIP2 implementation
- [ ] Remove unnecessary archive executables

## Phase 3 — Native Verification

- [ ] Implement MD5 compatibility hashing
- [ ] Implement SHA-1 compatibility hashing
- [ ] Implement SHA-256 primary hashing
- [ ] Generate stable hash records
- [ ] Remove unnecessary hashing executables

## Phase 4 — Manifest

- [ ] Generate stable artifact manifest
- [ ] Sort artifact records deterministically
- [ ] Record exact artifact hashes
- [ ] Record signature state accurately
- [ ] Add version metadata

## Phase 5 — Signing

- [ ] Define whether signing remains part of DCT_WIN
- [ ] Select approved Windows signing method if retained
- [ ] Make signing explicitly configurable
- [ ] Verify failure behavior
- [ ] Prevent false signature declarations

## Phase 6 — Windows Hardening

- [ ] Test paths containing spaces
- [ ] Test Unicode filenames
- [ ] Test long paths within supported Windows configuration
- [ ] Test cross-volume source movement
- [ ] Test destination collisions
- [ ] Test locked files
- [ ] Test interrupted packaging
- [ ] Test cleanup after failure

## Phase 7 — Qualification

- [ ] Define mandatory qualification suite
- [ ] Include intentional negative validation tests
- [ ] Validate artifacts independently
- [ ] Validate manifest accuracy
- [ ] Validate failure reporting
- [ ] Record qualification evidence

## Phase 8 — Release

- [ ] Assign first qualified version
- [ ] Produce release artifacts
- [ ] Publish checksums
- [ ] Update documentation
- [ ] Mark production status only after qualification
