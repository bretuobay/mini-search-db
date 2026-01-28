Love this idea. Writing a **real PRD** is exactly what turns a “fun side project” into something you can actually reuse _and_ re-implement in other languages.

Below is a **language-agnostic Product Requirements Specification** for a **single-node embedded search database**, intentionally scoped so it’s:

- realistic to build solo
- educational (core DB + IR concepts)
- genuinely usable at ~10k–100k docs

---

# Product Requirements Specification (PRS)

## Product Name

**MiniSearchDB** (working name)

## Purpose & Goals

MiniSearchDB is a **lightweight, embedded text search database** designed for small to medium datasets. It prioritizes:

- simplicity
- predictable behavior
- good relevance (not “magic” relevance)
- minimal operational overhead

The system should be suitable for:

- marketplace search
- internal tools
- learning database + information retrieval internals
- embedding directly into an application or running as a small service

---

## Non-Goals (Explicitly Out of Scope)

The system will **not** aim to:

- be distributed or clustered
- provide built-in authentication or user management
- compete with Elasticsearch feature parity
- support many languages or complex linguistic analyzers
- provide real-time indexing guarantees across processes

---

## Target Users

- Solo developers
- Startup engineers
- Learners implementing DB/search systems in multiple languages
- Applications with ≤ 100k documents per index

---

## Supported Use Cases

- Full-text search over titles, descriptions, tags
- Ranked search with relevance scoring
- Typo-tolerant / fuzzy matching
- Filtering on structured fields (e.g. category, price range)
- Simple “similar items” queries

---

## High-Level Architecture

The system consists of **three logical layers**:

```
┌────────────────────────┐
│  API / Integration     │  (Library or HTTP)
├────────────────────────┤
│  Search Engine Core    │  (Index + Query + Rank)
├────────────────────────┤
│  Storage Engine        │  (Persistence, segments)
└────────────────────────┘
```

Authentication, authorization, and user identity are **external concerns**.

---

## Core Concepts & Data Model

### Document

A document represents one searchable entity.

**Required fields**

- `doc_id` (string or uint64)
- `text_fields` (map<string, string>)
  Example: `{ "title": "...", "description": "..." }`

**Optional fields**

- `numeric_fields` (map<string, number>)
- `keyword_fields` (map<string, string>)
- `stored_fields` (opaque JSON or key-value)

---

### Index

An index is:

- single-node
- stored on local disk
- append-only with immutable segments

Each index maintains:

- document count
- average document length
- segment metadata

---

## Functional Requirements

### FR-1: Indexing

- The system MUST allow adding documents by `doc_id`.
- The system MUST support updating documents (logical delete + reinsert).
- The system MUST support deleting documents by `doc_id`.
- Indexing MAY be asynchronous but MUST be durable once acknowledged.

---

### FR-2: Tokenization & Analysis

- Text MUST be normalized:
  - lowercased
  - punctuation removed

- Tokenization MUST split on non-alphabetic characters.
- Stopwords MAY be configurable.
- Stemming is OPTIONAL (English-only if implemented).

---

### FR-3: Inverted Index

- The engine MUST maintain an inverted index:
  - term → postings list

- Postings MUST store:
  - document ID
  - term frequency

- Document length MUST be tracked.

---

### FR-4: Ranking

- The default ranking algorithm MUST be **BM25**.
- Field-level boosts MUST be supported (e.g. title > description).
- Scores MUST be deterministic for the same query + index state.

---

### FR-5: Query Types

The engine MUST support:

- keyword queries (`"bike helmet"`)
- multi-term queries with AND semantics by default
- phrase queries (optional but recommended)
- top-K retrieval

---

### FR-6: Fuzzy / Similarity Matching

The system MUST support **one** of the following (implementation choice):

**Option A: Trigram-based fuzzy search**

- Build trigram index over terms
- Allow approximate matching for misspellings

**Option B: Near-duplicate similarity**

- Compute SimHash or MinHash per document
- Allow “find similar documents”

(Trigram fuzzy search is recommended for marketplaces.)

---

### FR-7: Filtering

- Queries MUST support filtering on structured fields:
  - keyword equality (`category = "shoes"`)
  - numeric ranges (`price >= 50 AND price <= 200`)

- Filters MUST NOT affect relevance scoring (post-filtering).

---

### FR-8: Storage & Persistence

- Documents MUST be written to disk.
- Index data MUST survive process restarts.
- Storage SHOULD be append-only.
- The system MUST load index metadata on startup.

---

### FR-9: Segments & Compaction

- Index data MUST be written in immutable segments.
- New segments MUST be created when in-memory buffers reach a threshold.
- The system SHOULD support segment merging/compaction.
- Deletes MUST be handled via tombstones.

---

### FR-10: Concurrency Model

- The system MUST support:
  - multiple concurrent readers
  - a single writer (at minimum)

- Reads MUST NOT block on indexing.
- Consistency model: **read-your-writes is NOT required**.

---

## API Requirements (Language-Agnostic)

### Index API

```text
OpenIndex(path)
CloseIndex()

AddDocument(doc)
DeleteDocument(doc_id)
Commit()
```

---

### Search API

```text
Search(
  query_string,
  filters,
  options
) → SearchResults
```

**SearchResults**

- list of `(doc_id, score)`
- optional stored fields

---

### Similarity API (Optional)

```text
FindSimilar(doc_id, k)
```

---

## Non-Functional Requirements

### Performance

- Indexing: optimized for batch inserts
- Query latency target: < 50ms for 10k docs
- Memory usage: bounded, predictable

---

### Reliability

- No index corruption on crash after acknowledged writes
- Graceful startup with partial segments
- Explicit error states

---

### Portability

- Core design MUST be implementable in:
  - Go
  - Rust
  - Java
  - Python (slower but valid)

No reliance on language-specific magic.

---

### Observability (Minimal)

- Basic metrics:
  - document count
  - segment count
  - last commit timestamp

- Optional logging hooks

---

## Security Model

- No built-in authentication
- No network exposure by default
- Intended to run in trusted environments
- Authorization handled by the caller

---

## Acceptance Criteria (MVP)

The system is considered complete when:

- 10k documents can be indexed and searched
- BM25 ranking works with field boosts
- Fuzzy or similarity matching is functional
- Index survives restart
- API is stable and documented

---

## Future Extensions (Explicitly Deferred)

- Vector search / embeddings
- Distributed indexing
- Multi-language analyzers
- Learning-to-rank
- Built-in auth / RBAC

---
