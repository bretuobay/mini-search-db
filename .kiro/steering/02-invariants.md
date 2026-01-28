# MiniSearchDB steering: invariants

- Segments are immutable; only delete markers can change after write.
- Fixed-width integers are little-endian; varints are unsigned LEB128.
- `dict.bin` terms are lexicographically sorted; postings lists are strictly increasing docIDs with delta encoding.
- Filters are post-scoring and do not influence relevance.
- BM25 scoring is deterministic for a given index state.
