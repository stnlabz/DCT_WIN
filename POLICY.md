# DCT_WIN Project Policy

## 1. Purpose

This policy defines the operating and engineering expectations for DCT_WIN.

## 2. Mission

DCT_WIN packages Windows-hosted development projects into verifiable release artifacts using predictable, documented behavior.

## 3. Integrity

Release integrity takes priority over reporting a successful run.

DCT_WIN will not report completion when required release operations have failed.

## 4. Deterministic Behavior

**Determinism ≠ Probably.**

Behavior will be defined, testable, and reproducible within the supported environment.

Dependencies will not be treated as available merely because they are commonly installed.

## 5. External Dependencies

External tools will be minimized.

When an external dependency is necessary:

- it will be documented;
- its role will be bounded;
- DCT_WIN will verify its availability before use;
- failure will be explicit;
- dependency discovery will use a defined method.

## 6. Artifact Verification

SHA-256 is the primary artifact integrity hash.

MD5 and SHA-1 may exist for compatibility but will not be represented as modern security-equivalent substitutes for SHA-256.

## 7. Signing

Artifact signing is optional unless a future approved release policy specifically requires it for a defined release class.

Hashing and signing are separate operations.

If signing is disabled, unavailable, or unsuccessful, DCT_WIN will not generate false signature records.

## 8. Manifests

Release manifests will describe the artifacts actually produced.

Manifest records will not claim absent artifacts, hashes, or signatures.

## 9. Source Handling

DCT_WIN will preserve source integrity during packaging.

A source move will not proceed through destructive behavior unless the destination operation has succeeded according to the selected move procedure.

Cross-volume Windows behavior will be explicitly supported or explicitly rejected.

## 10. Logging and Errors

Errors will identify the failed operation with sufficient context for engineering diagnosis.

Secrets, private key material, and sensitive signing inputs will not be written to routine logs.

## 11. Change Control

Material behavior changes will be documented in `CHANGELOG.md`.

Architecture or policy changes will update the corresponding repository documentation.

## 12. Qualification

Development success is not equivalent to qualification.

DCT_WIN will not be represented as a trusted production release tool until its required qualification and negative tests have been completed and recorded.
