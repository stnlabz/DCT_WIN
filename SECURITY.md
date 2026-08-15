# DCT_WIN Security Policy

## Supported Versions

DCT_WIN is currently in initial development and does not yet have a qualified supported release.

| Version | Supported |
|---|---|
| Development branch | Development only |
| Qualified release | Not yet available |

## Reporting a Security Issue

Do not publish a suspected vulnerability, signing-key exposure, artifact-integrity failure, or release-manifest falsification as a public exploit demonstration before maintainers have had an opportunity to review it.

Use the repository's approved private security-reporting mechanism when available.

A useful report includes:

- affected revision or version;
- operating system version;
- exact DCT_WIN command;
- expected behavior;
- observed behavior;
- artifact or manifest evidence;
- reproduction steps;
- whether source data was modified or lost.

Do not include private signing keys, passwords, access tokens, or other secrets in a report.

## Security Boundaries

DCT_WIN is a packaging utility. It must treat project source and release artifacts as integrity-sensitive data.

Security-relevant boundaries include:

- source input;
- archive generation;
- hash generation;
- optional signing;
- release manifest generation;
- source relocation;
- output publication;
- external executable invocation.

## Artifact Integrity

SHA-256 is the primary integrity mechanism.

Legacy MD5 and SHA-1 output may be produced for compatibility but does not replace SHA-256.

## Signing

Signing, when enabled, must fail visibly if an expected signature cannot be produced.

DCT_WIN must never report a signature that does not exist.

Private signing material must remain outside normal logs and manifests.

## Dependency Security

External executable dependencies increase the trust boundary.

DCT_WIN will minimize them and will use defined dependency resolution rather than assuming an arbitrary executable with the expected filename is trustworthy.

## Failure Handling

A security-sensitive failure must not be converted into apparent success.

Incomplete release output must be distinguishable from qualified release output.
