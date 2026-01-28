---
name: mini-search-db-go
description: Implement or modify MiniSearchDB in Go in this repo (indexing, segments, storage, BM25 scoring, query parsing, filtering, fuzzy search, file formats). Use for any Go changes to packages under pkg/ or when aligning with PRODUCT_REQUIREMENTS_DOCUMENT.md, TECHNICAL_DESIGN_DOCUMENT.md, or FILE_FORMAT_SPECIFICATION.md.
---

# MiniSearchDB Go Skill

## Quick start

- Read `PRODUCT_REQUIREMENTS_DOCUMENT.md` for scope and feature targets.
- Read `TECHNICAL_DESIGN_DOCUMENT.md` for architecture and file layout.
- Read `FILE_FORMAT_SPECIFICATION.md` for binary format rules.
- When changing file formats, update or add tests for round-trip encoding/decoding.

## Project structure (current)

- `pkg/analyze`: tokenization, normalization
- `pkg/postings`: varint + delta encoding
- `pkg/score`: BM25 scoring
- `pkg/filter`: structured filters
- `pkg/query`: query parsing/execution
- `pkg/segment`: immutable segment representation
- `pkg/storage`: manifest and on-disk I/O
- `pkg/index` and `pkg/db`: index orchestration API surface
- `pkg/fuzzy`: trigram fuzzy matching
- `pkg/schema`: schema/config

## Implementation rules

- Follow Go 1.21 and run `gofmt` on changes.
- Keep segments immutable; use separate delete markers if needed.
- Encode all fixed-width integers as little-endian; varints use unsigned LEB128 (`binary.Uvarint`).
- Keep scoring deterministic for the same query + index state.
- Favor small, testable functions; prefer table-driven tests for behavior and property tests for encoding.
- Return errors instead of panicking; include context in error messages.
- Avoid hidden global state; thread configuration through explicit structs.

## When to load extra references

- For invariants and non-negotiables, read `skills/mini-search-db-go/references/invariants.md`.
- For file format details, read `FILE_FORMAT_SPECIFICATION.md` in full.

