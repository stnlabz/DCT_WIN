# Contributing to DCT_WIN

## Project Status

DCT_WIN is an STN-LABZ project in initial development.

Contributions must preserve the project's Windows boundary, deterministic behavior, and release-integrity requirements.

## Before Making a Change

Review:

- `README.md`
- `ARCHITECTURE.md`
- `POLICY.md`
- `SECURITY.md`

For a new module or major capability, follow the applicable STN-LABZ change-control process before implementation.

Routine bug fixes and maintenance changes should remain narrowly scoped.

## Engineering Requirements

Contributions should:

- use clear, idiomatic Go;
- avoid unnecessary external executable dependencies;
- preserve explicit error handling;
- avoid silent fallback that changes release semantics;
- preserve source data on failure;
- keep manifest data truthful;
- include tests for new behavior where practical;
- include at least one negative-path test when introducing a new integrity-sensitive boundary.

## Windows Requirement

Changes must be evaluated on Windows.

Code that works only because Unix utilities are installed is not considered Windows-native behavior.

## Documentation

Update documentation when behavior changes.

Use `will` for normative project requirements.

Do not introduce undocumented configuration or dependencies.

## Commits

Keep commits focused.

A commit should explain what changed and why.

Do not mix unrelated cleanup with behavior changes when that would make review or regression analysis harder.

## Pull Requests

A pull request should include:

- purpose;
- affected behavior;
- tests performed;
- known limitations;
- documentation changes;
- any new dependency.

## Security

Do not submit secrets, signing keys, credentials, private tokens, or production-sensitive data.

Potential vulnerabilities should follow `SECURITY.md`.
