![ToolForge — Small tools. Native binaries. Local control.](.github/showcase/banner.svg)

**[Project guide](docs/SHOWCASE.md)** · [Source](https://github.com/BalaShankar9/toolforge) · [Issues](https://github.com/BalaShankar9/toolforge/issues) · [Bala's work](https://github.com/BalaShankar9)

> **Current stage:** CLI prototype · portable generation and build checked locally. [See the evidence and next release checklist](docs/SHOWCASE.md).

# ToolForge

A local-first tool-factory that generates macOS terminal UI (TUI) tools as **single native executables**.

## Layout

- `toolforge/` → generator CLI (run from terminal)
- `tools/<name>/` → generated tools
  - `dist/<name>` → the runnable executable

## Quickstart

Use the Go version declared in [toolforge/go.mod](toolforge/go.mod). Run this example from a fresh checkout; choose a new tool name if the generated folder already exists.

```bash
cd toolforge
go build -o bin/toolforge .
./bin/toolforge ideas
./bin/toolforge new my-first-tool
./bin/toolforge build my-first-tool
../tools/my-first-tool/dist/my-first-tool
```

## Guardrails

This repo is oriented toward **defensive / authorized** security checks.
No exploit payloads, no credential theft, no bypasses.

## Workspace selection

The commands detect an enclosing ToolForge checkout or use the current directory. Pass `--root /path/to/workspace` to generate and build elsewhere. The `publish --repo` option remains available and overrides `--root`.

## Verification

From `toolforge/`, run `go test ./...` and `go vet ./...`. The GitHub workflow also generates and builds a sample tool in a temporary workspace. The generated interface includes macOS-specific checks; building it elsewhere does not validate those checks.
