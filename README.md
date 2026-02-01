# ToolForge

A local-first tool-factory that generates macOS terminal UI (TUI) tools as **single native executables**.

## Layout

- `toolforge/` → generator CLI (run from terminal)
- `tools/<name>/` → generated tools
  - `dist/<name>` → the runnable executable

## Quickstart

```bash
cd toolforge
go build -o bin/toolforge .
./bin/toolforge ideas
./bin/toolforge new mac-hardening-check
./bin/toolforge build mac-hardening-check
../tools/mac-hardening-check/dist/mac-hardening-check
```

## Guardrails

This repo is oriented toward **defensive / authorized** security checks.
No exploit payloads, no credential theft, no bypasses.
