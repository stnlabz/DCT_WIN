# DCT_WIN Configuration

## 1. Scope

DCT_WIN is intended to operate primarily through explicit command-line arguments.

Configuration behavior documented here describes the initial target interface and may change during development.

## 2. Core Options

### `-src`

Project source directory.

Example:

```powershell
.\dct_win.exe -src C:\Projects\example
```

This option is required.

### `-name`

Overrides the project name.

If omitted, DCT_WIN may derive the project name from the source directory basename.

### `-out`

Publish root.

Target default:

```text
publish
```

### `-projects`

Project-storage root used when source relocation is enabled.

Target default:

```text
projects
```

### `-keep`

Keeps the source project in its current location after packaging.

Source relocation behavior must account for Windows cross-volume moves.

### `-version`

Sets the release version written into the release manifest.

Development default:

```text
dev
```

## 3. Signing

Signing is not a mandatory base requirement for DCT_WIN.

If a signing feature is enabled in a future revision, configuration will identify:

- whether signing is enabled;
- the approved signing mechanism;
- required key or identity selection;
- output signature format;
- failure behavior.

The manifest must reflect the actual signing state.

## 4. External Tools

DCT_WIN will minimize external tool requirements.

If external tools remain necessary, the preferred lookup order will be deliberately defined rather than relying on accidental `%PATH%` contents.

A future bundled-tool layout may use:

```text
bin\
```

next to the DCT_WIN executable.

## 5. Paths

Relative paths will be resolved from a documented working directory or from the DCT_WIN executable location, depending on the purpose of the path.

Ambiguous path behavior will be avoided.

## 6. Output Collision

DCT_WIN must not silently overwrite unrelated release output.

Collision behavior will be explicit and testable.

## 7. Configuration Principle

Configuration must describe actual behavior.

DCT_WIN will not claim a feature is active merely because a dependency is installed.
