# ToolForge · project guide

A Go command-line generator for terminal interfaces, with a macOS hardening-check example.

**For:** Developers who want small local tools they can inspect and build.<br>
**Current stage:** CLI prototype · portable generation and build checked locally<br>
**Reviewed:** 8 September 2026, from repository files and available GitHub workflow records. This is a source review, not a fresh application test or production certification.

## Start with the evidence

- [toolforge/cmd](../toolforge/cmd)
- [toolforge/internal/scaffold](../toolforge/internal/scaffold)
- [tools/mac-hardening-check](../tools/mac-hardening-check)
- [toolforge/go.mod](../toolforge/go.mod)

## A useful first demo

From a clean checkout, generate a differently named tool into a temporary directory, build it and open its terminal interface. Show all files that the generator creates.

## Next release checklist

These are proposed acceptance gates. An unchecked item does not imply its implementation is absent; it means fresh release evidence is still needed.

- [x] Remove machine-specific output directories and reject path-like build targets; locally checked on 8 September 2026.
- [x] Add workspace resolution tests and a CI generation/build check.
- [ ] Record a supported macOS version matrix and verify the generated interface there.
- [ ] Create a tagged release with a reproducible build recipe, checksums and a short terminal recording.

## What to measure

Successful generate-and-build runs across the supported environment matrix; record elapsed time and binary size.

Publish the dataset or evaluation method, date range, sample size and limitations with each result. Code size, feature counts and agent counts do not measure product usefulness.

## What a finished showcase contains

Portable quick start, terminal recording and a tagged release that matches the source.

Keep one dated release record containing the commit, setup steps, required services, checks run, known limitations and rollback instructions. Add screenshots from that version using fictional or consented data; identify demo fixtures clearly.

## Three ways to evaluate this project

| Visitor | Start here | Evidence to look for |
| --- | --- | --- |
| Potential client | The demo scenario above | A repeatable workflow and a measurable outcome |
| Engineering team | Linked source and tests | Design decisions, failure handling and reproducibility |
| Product user or collaborator | README setup and release notes | A supported journey, current limitations and feedback route |

[Repository overview](../README.md) · [Issues](https://github.com/BalaShankar9/toolforge/issues) · [More projects](https://github.com/BalaShankar9)
