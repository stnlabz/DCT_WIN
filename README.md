# DCT_WIN — The STN-LABZ Developers Compression Tool for Windows

**[STN-LABZ](https://www.stn-labz.com)**


![Language](https://img.shields.io/badge/Language-Go-blue)
![Platform](https://img.shields.io/badge/Platform-Windows-0078D4)
![Status](https://img.shields.io/badge/Status-Bench%20Testing-orange)
![License](https://img.shields.io/badge/License-TBD-lightgrey)
![Organization](https://img.shields.io/badge/Organization-STN--LABZ-darkgreen)

**DCT_WIN** is the Windows implementation of the STN-LABZ Developers Compression Tool.

It packages a project for distribution, generates verification data for release artifacts, and produces a predictable publish-ready output structure.

> **Engineering systems worthy of trust when trust matters most.**

---

## Purpose

DCT_WIN exists to provide STN-LABZ developers with a repeatable Windows-native release packaging workflow.

The project is derived from the original DCT design while deliberately treating Windows as its own implementation boundary rather than forcing platform-specific behavior into the existing DCT codebase.

The design goal is simple:

**Build once. Package cleanly. Verify everything. Trust nothing blindly.**

---

## Design Goals

DCT_WIN is being developed to provide:

- deterministic and repeatable release packaging;
- Windows-native path and filesystem handling;
- ZIP, TAR, and compressed archive generation;
- cryptographic artifact verification;
- release manifest generation;
- clear failure reporting;
- no external compression or hashing executables required for normal packaging;
- optional artifact signing where configured and supported;
- no dependency on external services for normal packaging operations.

Where practical, archive generation and hashing will be implemented directly in Go rather than delegated to platform utilities.

---

## Artifact Formats

DCT_WIN currently supports:

- `.zip`
- `.tar.gz`
- `.tar.bz2`

ZIP, TAR, GZIP, and BZIP2 generation are handled in Go. DCT_WIN does not require Windows-native compression executables for these formats.

`.tar.bz2` output is currently enabled with the `-bz2` option.

---

## Verification

DCT_WIN will generate cryptographic verification data for release artifacts.

Current implementation:

- MD5 for legacy compatibility where required;
- SHA-1 for legacy compatibility where required;
- SHA-256 as the primary artifact integrity hash.

Hash generation is performed directly in Go and does not require external hashing utilities.

Legacy hashes do not replace SHA-256.

Artifact signing is treated separately from hashing. Signing support may be enabled when an approved signing mechanism is available, but the base packaging workflow will not depend on a signing tool merely being present on the host.

---

## Output Structure

The intended publish structure is:

```text
publish/
└── <project>/
    ├── <project>.zip
    ├── <project>.tar.gz
    ├── <project>.tar.bz2
    ├── release.manifest
    └── hash/
        ├── zip/
        ├── gzip/
        ├── bz2/
        ├── sha1/
        └── sha256/
```

Signature files may be added beside artifacts when signing is enabled.

---

## Platform

DCT_WIN targets Microsoft Windows.

The implementation will favor native Go functionality and Windows-compatible behavior over assumptions inherited from Unix-like environments.

The project does not require compatibility with the Linux DCT implementation at the source-code level. Behavioral compatibility may be retained where it remains useful and technically justified.

---

## Build

DCT_WIN is written in Go.

Typical development build:

```powershell
go build -o dct_win.exe .
```

See [INSTALL.md](INSTALL.md) for environment and installation requirements.

---

## Usage

The initial command-line model follows DCT:

```powershell
.\dct_win.exe -src C:\path\to\project
```

Expected options and defaults are documented in [CONFIGURATION.md](CONFIGURATION.md).

The command interface may change while DCT_WIN remains in development.

To include BZIP2 output:

```powershell
.\dct_win.exe -src C:\path\to\project -bz2
```

---

## Bench Test Status

Initial Windows bench testing completed successfully on August 15, 2026.

Validated behavior:

- ZIP artifact generation — **PASS**
- TAR.GZ artifact generation — **PASS**
- MD5 generation — **PASS**
- SHA-1 generation — **PASS**
- SHA-256 generation — **PASS**
- release manifest generation — **PASS**
- source handling — **PASS**
- pure-Go TAR.BZ2 generation using `-bz2` — **PASS**
- TAR.BZ2 hash generation — **PASS**
- normal packaging without external compression/hash executables — **PASS**

Observed BZIP2 bench artifact:

```text
9b1e502370b230caf4cc097e7a9e78b1  digit.tar.bz2
```

The value above is the MD5 generated during the successful BZIP2 bench run and is recorded as test evidence, not as a fixed expected hash for future builds.

Optional GPG signing remains separate from the core packaging path.

---

## Project Principles

DCT_WIN follows STN-LABZ engineering principles:

- **Determinism ≠ Probably.**
- Trust is demonstrated through predictable behavior, validation, and evidence.
- Failure will be explicit rather than silently ignored.
- Release artifacts will be verifiable.
- Dependencies will be deliberate and documented.
- Platform constraints will be treated as engineering boundaries, not hidden assumptions.

---

## Repository Documentation

- [ARCHITECTURE.md](ARCHITECTURE.md) — system structure and design boundaries
- [INSTALL.md](INSTALL.md) — build and installation requirements
- [CONFIGURATION.md](CONFIGURATION.md) — command-line behavior and configuration
- [POLICY.md](POLICY.md) — project engineering and release policy
- [ROADMAP.md](ROADMAP.md) — planned development stages
- [SECURITY.md](SECURITY.md) — vulnerability reporting and security expectations
- [CONTRIBUTING.md](CONTRIBUTING.md) — contribution requirements
- [CHANGELOG.md](CHANGELOG.md) — project history
- [LICENSE](LICENSE) — licensing status

---

## Status

**Bench Testing**

DCT_WIN has completed its initial Windows packaging bench test but is not yet qualified for production release packaging.

Behavior documented as planned or targeted remains subject to implementation, testing, and qualification.

---

## Organization

DCT_WIN is an STN-LABZ project.

**STN-LABZ**  
*Engineering systems worthy of trust when trust matters most.*
