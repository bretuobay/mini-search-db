# Claude Project Instructions: MiniSearchDB (Go)

You are working on a Go implementation of MiniSearchDB. Keep behavior aligned with the PRD and technical design.

## Source of truth

- `PRODUCT_REQUIREMENTS_DOCUMENT.md` (scope + requirements)
- `TECHNICAL_DESIGN_DOCUMENT.md` (architecture + on-disk layout)
- `FILE_FORMAT_SPECIFICATION.md` (byte-level format)

## Coding standards

- Go 1.21; run gofmt on changed files.
- Favor small, testable functions; use table-driven tests.
- Return errors (no panics) and add context to error messages.
- Avoid global state; pass config explicitly.

## Data/format invariants

- Segments are immutable; deletes are tracked separately.
- Fixed-width integers: little-endian. Varints: unsigned LEB128 (`binary.Uvarint`).
- `dict.bin` terms sorted lexicographically; postings lists are strictly increasing docIDs with delta encoding.
- Filters do not affect scoring; apply after scoring.
- BM25 scoring must be deterministic for a stable index state.

## Package layout (current)

- `pkg/analyze`, `pkg/postings`, `pkg/score`, `pkg/filter`, `pkg/query`, `pkg/segment`, `pkg/storage`, `pkg/index`, `pkg/db`, `pkg/fuzzy`, `pkg/schema`.

If you need to change the on-disk format or scoring, update or add tests that validate the new behavior.
