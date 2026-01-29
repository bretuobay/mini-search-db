Below is a **language-agnostic Technical Design Doc** (with concrete file formats + algorithms) and then a **Go-first implementation plan** with clean package boundaries. This is scoped so you can ship something real for 10k–100k docs without turning into Lucene.

---

# Technical Design Document: MiniSearchDB

## 1) Overview

MiniSearchDB is a **single-node embedded search database** supporting:

- document storage (optional)
- inverted index + BM25 ranking (field-boosted)
- structured filters (keyword equality + numeric ranges)
- one “more than word matching” feature: **trigram fuzzy matching** (recommended)

Key design principles:

- **immutable segments** on disk (easy crash-safety + simple readers)
- **single-writer, multi-reader**
- **append-only** persistence with periodic **compaction/merge**
- deterministic scoring

---

## 2) Data Model

### Document

- `docID`: uint64 (recommended; map strings to uint64 in a separate table if needed)
- Text fields: `title`, `description`, `tags` (configurable)
- Structured fields:
  - keyword: `category`, `brand`, `seller_id`, etc.
  - numeric: `price`, `created_at`, etc.

- Stored fields (optional): raw JSON blob or subset for returning results

### Analyzer config (per field)

- tokenizer: lowercase, split on non-letters/digits
- optional stopwords list
- optional stemming (defer)

### Field boosting

Example:

- title boost = 2.5
- description boost = 1.0
- tags boost = 1.5

Boosting is implemented by combining per-field term frequencies into a “weighted tf”.

---

## 3) On-disk Layout

An index directory looks like:

```
index/
  manifest.json
  segments/
    seg_000001/
      meta.json
      dict.bin
      postings.bin
      docstats.bin
      stored.bin        (optional)
      deletes.bitset    (optional, or separate tombstones)
      fields_kv.bin     (keyword field store)
      fields_num.bin    (numeric field store)
      trigrams.bin      (optional fuzzy support)
```

### 3.1 manifest.json

Tracks the active segments and global stats.

**Fields**

- `version`: int
- `segments`: ordered list of segment IDs
- `next_segment_id`: int
- `doc_count_live`: uint64
- `avg_doc_len`: float64 (or store totals and compute)
- `commit_generation`: uint64

Crash safety: update via atomic rename (write `manifest.json.tmp`, fsync, rename).

---

## 4) Segment File Formats

Segments are immutable once written (except optional delete bitset file).

### 4.1 seg/meta.json

- `segment_id`
- `created_at`
- `doc_count_total`
- `doc_count_live` (if deletes tracked)
- `field_configs` (names, boosts)
- `stats`:
  - `total_doc_len` (for BM25 avgdl)
  - optional per-field totals

### 4.2 dict.bin (term dictionary)

Maps term → posting list location.

**Format (simple, fast)**

- Header:
  - magic bytes `"MSDBDICT"`
  - version u32
  - term_count u32

- Body: sorted terms in lexicographic order, with offsets:
  - For each term:
    - term_len u16
    - term_bytes
    - postings_offset u64
    - postings_len u32
    - df u32 (document frequency)
    - optional: max_tf u16, etc.

Because terms are sorted, you can binary-search terms by scanning an offset table (optional) or building an in-memory minimal index on load.

**Implementation option**

- Keep a term → dictEntry map in memory per segment (fine for 10k–100k docs).
- Later optimize with FST/prefix trie.

### 4.3 postings.bin (compressed postings)

For each term we store a postings list of docIDs + term frequencies.

**Posting list encoding**

- docIDs sorted ascending
- store **delta-encoded docIDs** with varints
- store term frequency `tf` as varint
- Layout for a term:
  - postings_count u32
  - repeat postings_count:
    - doc_delta varint
    - tf varint

This is very easy to implement in any language and performs well at your scale.

### 4.4 docstats.bin (doc length + norms)

Needed for BM25.

- Array indexed by **localDocOrdinal** (0..N-1) storing:
  - `docID u64`
  - `doc_len u32` (sum of token counts across indexed fields, possibly weighted)
  - optional per-field lengths if you want stronger scoring later

You’ll need a mapping from local ordinal ↔ docID for iteration. For simplicity:

- store docIDs in docstats.bin in the same order documents were flushed.

### 4.5 deletes.bitset (optional)

If supporting deletes without immediate merge:

- bitset where bit=1 means deleted
- stored separately so it can be updated without rewriting the segment
- must be fsync’d on update

Alternatively: keep tombstones in a global log; load into memory on startup.

### 4.6 fields_kv.bin (keyword filters)

Stores keyword fields per doc for filtering.
Simple approach:

- per docID, store small fixed set of keyword fields:
  - `category_id u32`, `seller_id u64`, etc.
    Or a tiny key-value store:

- docID → list of (fieldID, valueID)

Given you’re building for learning, simplest is:

- define keyword fields at schema time
- store per-doc arrays, or docID → struct with fixed fields

### 4.7 fields_num.bin (numeric filters)

Similar fixed-schema approach is easiest:

- docID → {price float64, created_at int64, …}
  Then filters evaluate by reading this per candidate doc.

### 4.8 stored.bin (optional)

For returning snippets:

- append-only blob store:
  - record: `docID u64`, `len u32`, `bytes`

- You can return stored JSON or selected fields

If you already have a primary DB, you can skip stored fields entirely and just return docIDs.

### 4.9 trigrams.bin (optional; for fuzzy matching)

Goal: map trigram → candidate terms (or termIDs).

**Index time**

- for each unique term in segment dictionary, compute trigrams (padding with `^` and `$`)
- store trigram → list of termIDs

**Format**

- store trigram dictionary similarly to dict.bin:
  - trigram (3 bytes) → offset/len in trigram_postings blob

- trigram_postings:
  - postings_count u32
  - list of termID deltas varint

Then fuzzy query can:

1. generate trigrams for the user token
2. retrieve candidate termIDs across trigrams
3. score candidates by Jaccard overlap (or “shared trigram count”)
4. pick top M candidate terms
5. expand query with those terms (with lower weight)

---

## 5) Algorithms

## 5.1 Indexing Pipeline

### Step A: Analyze document

For each indexed text field:

- normalize (lowercase)
- tokenize
- optional stopword removal
- record:
  - per-term frequency per field: tf(field, term)

Compute:

- `doc_len` = sum token counts across indexed fields (optionally weighted)

### Step B: Build in-memory postings

In-memory structure while building a segment:

- map term → map docID → tf_weighted
  - where `tf_weighted = Σ(tf(field, term) * fieldBoost)`

Also track:

- df per term
- docstats: docID → doc_len

### Step C: Flush to new segment

When thresholds hit (e.g., 10–50MB RAM or N docs):

- sort terms
- for each term:
  - sort docIDs
  - write postings list to postings.bin (delta + varint)
  - write dict entry to dict.bin (offset, length, df)

- write docstats.bin
- write filters stores (fields_kv, fields_num)
- optional: write trigram index
- write meta.json
- atomically update manifest.json

## 5.2 Searching

### Query parsing

Split query string into tokens (same analyzer as indexing).
Default semantics:

- AND between tokens (configurable)
- no phrases in MVP (optional later)

### Candidate collection with inverted index

For each query token:

- look up term in each segment dictionary
- read postings list
- compute BM25 contribution for each docID

Because you’ll likely have small segments and 10k docs, simplest strategy:

- accumulate scores in a hash map: `docID → score`
- apply AND semantics by tracking matched terms count

### BM25 scoring

Use standard BM25:

For term t in doc d:

- `idf(t) = ln(1 + (N - df + 0.5)/(df + 0.5))`
- `score = idf * (tf*(k1+1)) / (tf + k1*(1 - b + b*(dl/avgdl)))`

Where:

- N = total live docs across segments
- df = total doc freq across segments (sum across segments; ensure not double-counting deletions if you have deletes)
- tf = weighted term frequency (field boosts applied at index time)
- dl = doc length
- avgdl = average doc length

**Recommended constants**

- k1 = 1.2
- b = 0.75

### Filters

After you have candidates (or while scoring), apply filters:

- keyword equality: check `fields_kv` store
- numeric ranges: check `fields_num` store

Implementation choice:

- easiest: **post-filter** the scored candidates
- faster later: filter during accumulation for high-selectivity filters

### Top-K selection

Use a min-heap of size K:

- iterate over candidates
- keep top-K by score
  Return docIDs (and stored fields if enabled).

## 5.3 Fuzzy search (Trigram query expansion)

When query token doesn’t match enough documents:

- For each token:
  1. generate trigrams
  2. gather candidate termIDs from trigram index
  3. score candidate terms by trigram overlap (Jaccard or shared count)
  4. keep top M candidate terms (e.g., M=8)
  5. expand the term into an OR clause with reduced weight (e.g., 0.3x)

Practical trigger:

- if exact term yields df=0 or results < threshold, do fuzzy expansion

This gives typo tolerance without implementing edit distance everywhere.

## 5.4 Deletes & Updates

**MVP approach (simple)**

- keep a global tombstone set (docID → deleted bool) persisted in a `tombstones.log`
- on startup, load it into memory
- while scoring, ignore deleted docIDs
- compaction later can drop deleted docs

**Better approach**

- per-segment deletes.bitset updated at delete time
- merged at compaction

## 5.5 Compaction / Merge

Periodically merge smaller segments into a larger one:

- read each segment’s postings
- merge postings per term (like k-way merge)
- write new segment
- create new manifest that replaces old segments
- delete old segments after commit (or keep for safety)

MVP: manual “Merge()” call is fine.

---

# Go-first Implementation Plan (Packages + Milestones)

## Package layout

```
mini-search-db/
  cmd/
    msdbd/                # optional HTTP daemon
  internal/
    api/                  # request/response models if daemon
  pkg/
    db/                   # public entrypoint (OpenIndex, Add, Search)
    schema/               # field definitions, boosts, analyzer config
    analyze/              # tokenizer, normalization, stopwords
    index/                # in-memory indexing + flushing to segments
    segment/              # segment read/write, dict/postings formats
    postings/             # encoding/decoding (varint, delta)
    score/                # BM25, heap topK
    query/                # parsing, expansion, query plan
    filter/               # keyword/numeric filter evaluation
    fuzzy/                # trigram index build + query
    storage/              # manifest, atomic commit, fsync helpers
    util/                 # small helpers
```

### Why these boundaries work

- `segment` owns file formats (portable to other languages)
- `postings` isolates encoding decisions
- `score` isolates ranking math (easy to test cross-language)
- `fuzzy` is optional and doesn’t infect core search
- `db` stays thin and stable as your public API

---

## Public API (Go)

```go
type Index struct {
  // ...
}

func Open(path string, cfg schema.Config) (*Index, error)
func (ix *Index) Close() error

func (ix *Index) Add(doc db.Document) error
func (ix *Index) Delete(docID uint64) error
func (ix *Index) Commit() error

type SearchOptions struct {
  K int
  EnableFuzzy bool
  MinResultsForNoFuzzy int
}

func (ix *Index) Search(q string, f filter.Expr, opt SearchOptions) ([]db.Hit, error)
```

---

## Milestone plan

### Milestone 1: Minimal search (in-memory only)

**Goal:** Prove pipeline and scoring

- `analyze`: tokenizer + normalize
- `index`: in-memory inverted index
- `score`: BM25 scoring (use global df)
- `query`: tokenization of query
- `Search`: return topK

**Tests**

- deterministic ranking on small dataset
- field boosts change rank as expected

### Milestone 2: Segment persistence + manifest

**Goal:** Restartable index

- `segment`: write dict.bin/postings.bin/docstats.bin/meta.json
- `storage`: manifest atomic commit
- `db.Open`: load segments on startup

**Tests**

- index, close, reopen, search produces same results

### Milestone 3: Deletes & updates

**Goal:** Safe logical updates

- add `tombstones.log` (simple) or `deletes.bitset`
- ensure deleted docs never appear
- update = delete + add

**Tests**

- delete then search: doc absent
- update changes score and stored fields if enabled

### Milestone 4: Filters

**Goal:** Marketplace practicality

- `fields_kv.bin` / `fields_num.bin` writers + readers
- `filter` evaluator: equality + numeric ranges
- apply filters post-score initially

**Tests**

- filter correctness across segments
- performance sanity check

### Milestone 5: Trigram fuzzy

**Goal:** Typo tolerance

- build trigram index per segment at flush time
- query expansion
- weighting down fuzzy terms

**Tests**

- “iphnoe” finds “iphone”
- fuzzy doesn’t overwhelm exact matches

### Milestone 6: Compaction/merge (optional but very DB-like)

**Goal:** Keep segments small and fast

- implement manual Merge()
- merge postings across segments
- rewrite docstats/fields stores
- update manifest

---

## Implementation details (Go choices that help)

### Encoding

- Use `binary.PutUvarint` / `binary.Uvarint` for varints
- Wrap file reads in buffered readers
- Consider `mmap` later; not needed for MVP

### Concurrency

- Start with:
  - `RWMutex` for index state
  - single writer lock for Add/Delete/Commit
  - readers can search concurrently using current segment list snapshot

### Crash safety

- Segment flush writes to `seg_tmp/`, fsync files, then rename to `seg_x/`
- Manifest commit is the “transaction”: write temp, fsync, rename

### Performance knobs

- RAM buffer flush threshold (docs or bytes)
- dictionary cache per segment (map term → dict entry)
- docstats loaded into memory (docID → dl) for speed

---

## Cross-language portability notes

If you want other-language re-implementations to match:

- keep formats **explicit** (no Go gob)
- keep scoring constants configurable
- define a golden test corpus + expected topK results
- log the exact analyzer behavior (token boundaries matter)

---
