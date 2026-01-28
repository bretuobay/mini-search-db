# MiniSearchDB invariants

## Data and file format

- Segments are immutable once written; only delete markers may change.
- `manifest.json` updates are atomic (write temp + fsync + rename).
- Fixed-width integers are little-endian; varints are unsigned LEB128.
- `dict.bin` terms are sorted lexicographically and point into `postings.bin`.
- `postings.bin` lists are strictly increasing docIDs, delta-encoded.
- `docstats.bin` preserves a stable docID order for ordinals.

## Query + scoring

- Default semantics are AND across terms.
- Filters are applied after scoring and do not affect score.
- BM25 scoring is deterministic; no randomization or non-deterministic ties.

## API + behavior

- Updates are logical delete + reinsert.
- Indexing is append-only; compaction/merge can rewrite to new segments.
- Do not introduce distributed/clustered behavior.

