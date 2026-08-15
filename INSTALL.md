# DCT_WIN Installation

## Status

DCT_WIN is currently in initial development. Installation requirements may change before the first qualified release.

## Requirements

### Development

- Microsoft Windows 10 or later
- Go toolchain compatible with the version declared by `go.mod`
- Git, if building from a repository clone

### Runtime

The target runtime is a Windows system capable of executing the compiled DCT_WIN binary.

The long-term goal is to avoid requiring Unix-style packaging and hashing tools in the host `%PATH%`.

Additional runtime dependencies will be documented if retained by the implementation.

## Build from Source

From the repository root:

```powershell
go build -o dct_win.exe .
```

## Verify the Build

```powershell
.\dct_win.exe -h
```

The command should print the available command-line options without modifying a project.

## Installation Location

DCT_WIN may be run directly from its build directory or copied into an approved tools directory.

Example:

```text
C:\STN-LABZ\tools\dct_win\
```

If DCT_WIN later requires bundled helper tools, those tools will be stored in a controlled subdirectory such as:

```text
dct_win\
├── dct_win.exe
└── bin\
```

DCT_WIN will resolve bundled dependencies explicitly rather than depending on arbitrary executable resolution from `%PATH%`.

## Upgrade

Until a formal release process is established, replace the development binary only from an approved source build.

Do not assume configuration or output compatibility between development revisions.

## Uninstall

If DCT_WIN is installed as a standalone directory, remove that directory after preserving any required logs, manifests, or release artifacts.

DCT_WIN does not require a system service.
