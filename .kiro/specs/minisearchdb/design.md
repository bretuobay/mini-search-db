# Design Document: MiniSearchDB

## Overview

MiniSearchDB is a single-node embedded text search database implemented in Go. It provides full-text search with BM25 ranking, trigram-based fuzzy matching, structured filtering, and crash-safe persistence through immutable segments and atomic manifest commits.

The system follows a layered architecture:
- **API Layer**: Public interface for opening indexes, adding/deleting documents, and searching
- **Index Layer**: In-memory indexing, segment flushing, and query coordination
- **Segment Layer**: Immutable on-disk storage with binary file formats
- **Storage Layer**: Manifest management and atomic commit protocol

Key design decisions:
- **Immutable segments**: Simplifies crash recovery and enables lock-free reads
- **Single-writer, multi-reader**: Uses RWMutex for coordination
- **Append-only with compaction**: New data written to new segments, old segments merged periodically
- **Trigram fuzzy matching**: Provides typo tolerance without edit distance computation
- **Field-boost at index time**: Weighted term frequencies stored in postings

## Architecture

### System Components

```
┌─────────────────────────────────────────────────────────────┐
│                         API Layer                            │
│  Index.Open() | Add() | Delete() | Commit() | Search()      │
└─────────────────────────────────────────────────────────────┘
                              │
┌─────────────────────────────────────────────────────────────┐
│                       Index Layer                            │
│  ┌──────────────┐  ┌──────────────┐  ┌──────────────┐      │
│  │  In-Memory   │  │    Query     │  │   Segment    │      │
│  │   Builder    │  │  Processor   │  │   Manager    │      │
│  └──────────────┘  └──────────────┘  └──────────────┘      │
└─────────────────────────────────────────────────────────────┘
                              │
┌─────────────────────────────────────────────────────────────┐
│                      Segment Layer                           │
│  ┌──────────────┐  ┌──────────────┐  ┌──────────────┐      │
│  │  Dictionary  │  │   Postings   │  │  Doc Stats   │      │
│  │   Reader/    │  │   Reader/    │  │   Reader/    │      │
│  │   Writer     │  │   Writer     │  │   Writer     │      │
│  └──────────────┘  └──────────────┘  └──────────────┘      │
│  ┌──────────────┐  ┌──────────────┐  ┌──────────────┐      │
│  │   Filters    │  │   Trigrams   │  │   Stored     │      │
│  │   Reader/    │  │   Reader/    │  │   Fields     │      │
│  │   Writer     │  │   Writer     │  │   Reader/    │      │
│  └──────────────┘  └──────────────┘  │   Writer     │      │
│                                       └──────────────┘      │
└─────────────────────────────────────────────────────────────┘
                              │
┌─────────────────────────────────────────────────────────────┐
│                     Storage Layer                            │
│  ┌──────────────┐  ┌──────────────┐  ┌──────────────┐      │
│  │   Manifest   │  │   Atomic     │  │  Tombstone   │      │
│  │   Manager    │  │   Commit     │  │    Log       │      │
│  └──────────────┘  └──────────────┘  └──────────────┘      │
└─────────────────────────────────────────────────────────────┘
```

### Package Structure

```
minisearchdb/
  pkg/
    db/           # Public API (Index type, Open, Add, Delete, Commit, Search)
    schema/       # Field definitions, boosts, analyzer config
    analyze/      # Tokenizer, normalization, stopwords
    index/        # In-memory indexing, segment flushing
    segment/      # Segment read/write, file format handling
    postings/     # Varint encoding/decoding, delta compression
    score/        # BM25 implementation, top-K heap
    query/        # Query parsing, fuzzy expansion
    filter/       # Keyword/numeric filter evaluation
    fuzzy/        # Trigram index build and query
    storage/      # Manifest, atomic commit, fsync helpers
```

## Components and Interfaces

### API Layer (pkg/db)

**Index Type**
```go
type Index struct {
    path       string
    config     schema.Config
    segments   []*segment.Segment
    memIndex   *index.MemIndex
    manifest   *storage.Manifest
    tombstones map[uint64]bool
    mu         sync.RWMutex
}
```

**Public Methods**
```go
func Open(path string, cfg schema.Config) (*Index, error)
func (ix *Index) Close() error
func (ix *Index) Add(doc Document) error
func (ix *Index) Delete(docID uint64) error
func (ix *Index) Commit() error
func (ix *Index) Search(query string, filters filter.Expr, opts SearchOptions) ([]Hit, error)
func (ix *Index) Merge(segmentIDs []int) error
```

### Schema Layer (pkg/schema)

**Config Type**
```go
type Config struct {
    TextFields    []FieldConfig
    KeywordFields []FieldConfig
    NumericFields []FieldConfig
    Stopwords     []string
}

type FieldConfig struct {
    Name  string
    Boost float64
}
```

### Analyzer Layer (pkg/analyze)

**Analyzer Interface**
```go
type Analyzer interface {
    Analyze(text string) []string
}

type StandardAnalyzer struct {
    stopwords map[string]bool
}

func (a *StandardAnalyzer) Analyze(text string) []string
```

**Normalization Rules**
- Convert to lowercase using `strings.ToLower`
- Split on non-alphanumeric characters using regex `[^a-zA-Z0-9]+`
- Remove stopwords if configured
- Return slice of tokens

### Index Layer (pkg/index)

**MemIndex Type**
```go
type MemIndex struct {
    postings   map[string]map[uint64]float64  // term -> docID -> weighted_tf
    docStats   map[uint64]DocStat
    docCount   int
    totalDocLen float64
}

type DocStat struct {
    DocID     uint64
    DocLen    uint32
    Fields    map[string]interface{}  // stored fields
}
```

**Methods**
```go
func NewMemIndex() *MemIndex
func (m *MemIndex) AddDocument(docID uint64, tokens map[string][]string, boosts map[string]float64) error
func (m *MemIndex) ShouldFlush() bool
func (m *MemIndex) Flush(segmentPath string) error
```

**Flush Threshold**: 10MB RAM or 10,000 documents (configurable)

### Segment Layer (pkg/segment)

**Segment Type**
```go
type Segment struct {
    ID         int
    Path       string
    Meta       Metadata
    Dict       *Dictionary
    Postings   *PostingsReader
    DocStats   *DocStatsReader
    Filters    *FilterReader
    Trigrams   *TrigramReader
    Tombstones *bitset.BitSet
}

type Metadata struct {
    SegmentID      int
    CreatedAt      time.Time
    DocCountTotal  int
    DocCountLive   int
    TotalDocLen    float64
    FieldConfigs   []schema.FieldConfig
}
```

**Dictionary Type**
```go
type Dictionary struct {
    entries map[string]DictEntry
}

type DictEntry struct {
    Term           string
    PostingsOffset uint64
    PostingsLen    uint32
    DF             uint32
}
```

**File Writers**
```go
func WriteDictionary(w io.Writer, entries []DictEntry) error
func WritePostings(w io.Writer, postingsLists map[string]PostingsList) error
func WriteDocStats(w io.Writer, stats []DocStat) error
func WriteFiltersKV(w io.Writer, docs []KeywordFields) error
func WriteFiltersNum(w io.Writer, docs []NumericFields) error
func WriteTrigrams(w io.Writer, trigramIndex TrigramIndex) error
```

**File Readers**
```go
func ReadDictionary(r io.Reader) (*Dictionary, error)
func (d *Dictionary) Lookup(term string) (DictEntry, bool)
func ReadPostings(r io.ReadSeeker, offset uint64, length uint32) (PostingsList, error)
func ReadDocStats(r io.Reader) ([]DocStat, error)
```

### Postings Layer (pkg/postings)

**PostingsList Type**
```go
type PostingsList struct {
    DocIDs []uint64
    TFs    []float64
}
```

**Encoding Functions**
```go
func EncodePostings(w io.Writer, postings PostingsList) error
func DecodePostings(r io.Reader) (PostingsList, error)
func EncodeUvarint(w io.Writer, x uint64) error
func DecodeUvarint(r io.Reader) (uint64, error)
```

**Delta Encoding**
- Store first docID as-is
- Store subsequent docIDs as delta from previous: `delta = docID[i] - docID[i-1]`
- Encode deltas using varint (Go's `binary.PutUvarint`)

### Score Layer (pkg/score)

**BM25 Scorer**
```go
type BM25Scorer struct {
    K1    float64  // default 1.2
    B     float64  // default 0.75
    N     int      // total live docs
    AvgDL float64  // average doc length
}

func (s *BM25Scorer) Score(tf float64, df int, dl uint32) float64
func (s *BM25Scorer) IDF(df int) float64
```

**BM25 Formula**
```
idf = ln(1 + (N - df + 0.5) / (df + 0.5))
score = idf * (tf * (k1 + 1)) / (tf + k1 * (1 - b + b * (dl / avgdl)))
```

**Top-K Heap**
```go
type Hit struct {
    DocID uint64
    Score float64
}

type TopKHeap struct {
    hits []Hit
    k    int
}

func NewTopKHeap(k int) *TopKHeap
func (h *TopKHeap) Push(docID uint64, score float64)
func (h *TopKHeap) Results() []Hit
```

### Query Layer (pkg/query)

**Query Type**
```go
type Query struct {
    Terms       []string
    FuzzyTerms  map[string][]FuzzyMatch
    Filters     filter.Expr
}

type FuzzyMatch struct {
    Term   string
    Weight float64
}
```

**Query Processor**
```go
func Parse(queryStr string, analyzer analyze.Analyzer) (*Query, error)
func (q *Query) ExpandFuzzy(segments []*segment.Segment, threshold int) error
```

**Fuzzy Expansion Logic**
- For each query term, check if exact match has df > threshold (e.g., 5)
- If df is low or zero, generate trigrams from term
- Query trigram index across all segments
- Score candidate terms by Jaccard similarity: `|shared_trigrams| / |union_trigrams|`
- Keep top M candidates (e.g., M=8)
- Add to query with reduced weight (0.3x)

### Filter Layer (pkg/filter)

**Filter Expression Types**
```go
type Expr interface {
    Evaluate(doc FilterableDoc) bool
}

type KeywordEq struct {
    Field string
    Value string
}

type NumericRange struct {
    Field string
    Min   float64
    Max   float64
}

type And struct {
    Exprs []Expr
}
```

**Filter Evaluation**
```go
func (f *KeywordEq) Evaluate(doc FilterableDoc) bool
func (f *NumericRange) Evaluate(doc FilterableDoc) bool
func (f *And) Evaluate(doc FilterableDoc) bool
```

### Fuzzy Layer (pkg/fuzzy)

**Trigram Index**
```go
type TrigramIndex struct {
    trigrams map[string][]int  // trigram -> termIDs
}

func BuildTrigramIndex(terms []string) *TrigramIndex
func (ti *TrigramIndex) Query(trigrams []string) []int
func GenerateTrigrams(term string) []string
func JaccardSimilarity(a, b []string) float64
```

**Trigram Generation**
- Pad term with `^` (start) and `$` (end): `^term$`
- Extract all 3-character windows: `["^te", "ter", "erm", "rm$"]`

### Storage Layer (pkg/storage)

**Manifest Type**
```go
type Manifest struct {
    Version         int
    Segments        []int
    NextSegmentID   int
    DocCountLive    int
    TotalDocLen     float64
    CommitGen       uint64
}
```

**Manifest Manager**
```go
func LoadManifest(path string) (*Manifest, error)
func (m *Manifest) Save(path string) error
func (m *Manifest) AddSegment(segID int, docCount int, totalLen float64)
func (m *Manifest) RemoveSegments(segIDs []int)
```

**Atomic Commit Protocol**
1. Write new segment files to `seg_NNNNNN_tmp/`
2. Fsync all segment files
3. Rename `seg_NNNNNN_tmp/` to `seg_NNNNNN/`
4. Write `manifest.json.tmp` with updated segment list
5. Fsync `manifest.json.tmp`
6. Rename `manifest.json.tmp` to `manifest.json`
7. Fsync parent directory

**Tombstone Log**
```go
type TombstoneLog struct {
    deleted map[uint64]bool
    path    string
}

func LoadTombstones(path string) (*TombstoneLog, error)
func (t *TombstoneLog) Delete(docID uint64) error
func (t *TombstoneLog) IsDeleted(docID uint64) bool
func (t *TombstoneLog) Persist() error
```

## Data Models

### Document Model

**Input Document**
```go
type Document struct {
    DocID         uint64
    TextFields    map[string]string   // "title", "description", "tags"
    KeywordFields map[string]string   // "category", "brand"
    NumericFields map[string]float64  // "price", "created_at"
    StoredFields  map[string]interface{}  // optional, for retrieval
}
```

**Internal Representation**
- DocID: uint64 (user-provided or auto-generated)
- Tokens: map[field][]string (after analysis)
- WeightedTF: map[term]float64 (field boosts applied)
- DocLen: uint32 (sum of token counts, weighted by boosts)

### Segment File Formats

All binary files use **little-endian** encoding and **unsigned LEB128 varints**.

**dict.bin Format**
```
Header:
  magic[8]      "MSDBDICT"
  version_u32   1
  flags_u32     0
  term_count_u32
  reserved_u32  0

Entry (repeated term_count times):
  term_len_u16
  term_bytes[term_len]
  postings_offset_u64
  postings_len_u32
  df_u32
```

**postings.bin Format**
```
Header:
  magic[8]      "MSDBPOST"
  version_u32   1
  flags_u32     0
  reserved_u64  0

Postings List (at offset from dict):
  doc_count_u32
  (doc_delta_uvarint, tf_uvarint) repeated doc_count times
```

**docstats.bin Format**
```
Header:
  magic[8]      "MSDBSTAT"
  version_u32   1
  flags_u32     0
  doc_count_u32
  reserved_u32  0

Entry (repeated doc_count times):
  doc_id_u64
  doc_len_u32
  reserved_u32  0
```

**fields_kv.bin Format**
```
Header:
  magic[8]      "MSDBKVAL"
  version_u32   1
  flags_u32     0
  doc_count_u32
  reserved_u32  0

Row (per doc ordinal):
  field_count_u16
  reserved_u16  0
  (field_id_u16, reserved_u16, value_id_u32) repeated field_count times
```

**fields_num.bin Format**
```
Header:
  magic[8]      "MSDBNUMF"
  version_u32   1
  flags_u32     0
  doc_count_u32
  num_field_count_u32

Field Descriptor (repeated num_field_count times):
  field_id_u16
  field_type_u16  // 1=int64, 2=float64
  reserved_u32    0

Row (per doc ordinal):
  values in descriptor order (int64_LE or float64_LE)
```

**trigrams.bin Format**
```
Header:
  magic[8]      "MSDBTRIG"
  version_u32   1
  flags_u32     0
  trigram_count_u32
  reserved_u32  0

Trigram Entry (repeated trigram_count times):
  trigram_bytes[3]
  reserved_u8   0
  postings_offset_u64
  postings_len_u32
  term_df_u32

Trigram Postings (at offset):
  term_count_u32
  term_id_delta_uvarint repeated term_count times
```

**manifest.json Format**
```json
{
  "version": 1,
  "segments": [1, 2, 3],
  "next_segment_id": 4,
  "doc_count_live": 10000,
  "total_doc_len": 1500000.0,
  "commit_generation": 42
}
```

## Correctness Properties

*A property is a characteristic or behavior that should hold true across all valid executions of a system—essentially, a formal statement about what the system should do. Properties serve as the bridge between human-readable specifications and machine-verifiable correctness guarantees.*


### Property 1: Document Addition and Commit Durability
*For any* set of documents added to the index, after calling Commit, closing the index, and reopening it, all added documents should be searchable and the index state should match the pre-close state.
**Validates: Requirements 1.1, 1.4, 8.4**

### Property 2: Document Update Replaces Old Version
*For any* document with docID D, if a document with docID D is added, committed, then another document with docID D but different content is added and committed, searching should return only the new version and not the old version.
**Validates: Requirements 1.2**

### Property 3: Deleted Documents Excluded from Results
*For any* set of documents, if some documents are added, committed, then deleted, and committed again, searching should never return the deleted documents.
**Validates: Requirements 1.3**

### Property 4: Unique Internal IDs Within Segments
*For any* segment, all documents within that segment should have unique internal ordinal identifiers (no duplicates in the docstats table).
**Validates: Requirements 1.5**

### Property 5: Analyzer Produces Lowercase Tokens
*For any* text input containing uppercase characters, all tokens produced by the analyzer should contain only lowercase characters.
**Validates: Requirements 2.1**

### Property 6: Analyzer Splits on Non-Alphanumeric Characters
*For any* text input, all tokens produced by the analyzer should contain only alphanumeric characters (no punctuation, whitespace, or special characters).
**Validates: Requirements 2.2**

### Property 7: Analyzer Consistency Between Indexing and Querying
*For any* text string, analyzing it as a document field and analyzing it as a query string should produce identical token lists.
**Validates: Requirements 2.4, 5.1**

### Property 8: Stopword Removal When Configured
*For any* text input containing configured stopwords, when stopword filtering is enabled, the analyzer output should not contain any stopwords.
**Validates: Requirements 2.5**

### Property 9: Postings Lists Contain Correct DocIDs and Term Frequencies
*For any* set of documents added to the index, for each term T, the postings list for T should contain exactly the docIDs of documents containing T, with term frequencies matching the actual occurrence counts (weighted by field boosts).
**Validates: Requirements 3.2**

### Property 10: Document Length Tracking
*For any* document added to the index, the document should have a stored document length value that equals the sum of token counts across all indexed fields (weighted by field boosts).
**Validates: Requirements 3.3**

### Property 11: Document Frequency Accuracy
*For any* term in the index, the document frequency (DF) should equal the number of distinct documents containing that term (excluding deleted documents).
**Validates: Requirements 3.4**

### Property 12: BM25 Score Formula Correctness
*For any* query term, document, and index state, the BM25 score should equal `idf * (tf*(k1+1)) / (tf + k1*(1 - b + b*(dl/avgdl)))` where idf = `ln(1 + (N - df + 0.5)/(df + 0.5))`, using the configured k1 and b parameters.
**Validates: Requirements 4.1, 4.4**

### Property 13: Field Boost Application
*For any* document with the same term appearing in multiple fields with different boosts, the weighted term frequency in the postings list should reflect the sum of (field_tf * field_boost) across all fields.
**Validates: Requirements 4.3**

### Property 14: Global Statistics Aggregation
*For any* index with multiple segments, the global document frequency for a term should equal the sum of DFs across all segments, and the global average document length should equal the total document length divided by the total live document count across all segments.
**Validates: Requirements 4.5**

### Property 15: AND Query Semantics
*For any* multi-term query, the result set should contain only documents that contain all query terms (after analysis).
**Validates: Requirements 5.2**

### Property 16: Top-K Result Constraints
*For any* query with parameter K, the result set should contain at most K documents, and all results should be sorted in descending order by BM25 score.
**Validates: Requirements 5.3**

### Property 17: Result Structure Completeness
*For any* search result, each hit should contain both a docID field and a score field, and if stored fields are enabled, each hit should also contain the stored field data.
**Validates: Requirements 5.4, 5.5**

### Property 18: Trigram Index Completeness
*For any* term in the dictionary, all trigrams generated from that term (with padding) should exist in the trigram index and map back to that term's ID.
**Validates: Requirements 6.1**

### Property 19: Fuzzy Expansion Trigram Sharing
*For any* query term that triggers fuzzy expansion, all candidate terms returned should share at least one trigram with the query term.
**Validates: Requirements 6.3**

### Property 20: Fuzzy Match Weight Reduction
*For any* query that triggers fuzzy expansion, documents matching only through fuzzy-expanded terms should have lower scores than documents matching the exact query term (assuming similar term frequencies and document lengths).
**Validates: Requirements 6.5**

### Property 21: Keyword Filter Correctness
*For any* keyword equality filter on field F with value V, all documents in the result set should have field F equal to value V, and no documents with F != V should appear in results.
**Validates: Requirements 7.1**

### Property 22: Numeric Range Filter Correctness
*For any* numeric range filter on field F with range [min, max], all documents in the result set should have field F values within the range [min, max], and no documents with F outside this range should appear in results.
**Validates: Requirements 7.2**

### Property 23: Multiple Filter AND Semantics
*For any* query with multiple filters F1, F2, ..., Fn, the result set should contain only documents that satisfy all filters simultaneously.
**Validates: Requirements 7.4**

### Property 24: Atomic Commit Protocol
*For any* commit operation, either all segment files and the manifest are updated successfully (visible after reopen), or none of the changes are visible after reopen (crash before commit completes).
**Validates: Requirements 8.1, 8.2, 8.3**

### Property 25: Uncommitted Data Discarded on Crash
*For any* sequence of Add/Delete operations without a Commit call, if the index is closed and reopened, none of the uncommitted operations should be visible in the index state.
**Validates: Requirements 8.5**

### Property 26: Segment Immutability
*For any* segment that has been flushed to disk, the segment files should never be modified (only deleted during compaction or replaced by merged segments).
**Validates: Requirements 9.1**

### Property 27: Segment ID Uniqueness and Sequentiality
*For any* sequence of segment creations, each segment should have a unique ID, and IDs should be strictly increasing (sequential).
**Validates: Requirements 9.2**

### Property 28: Segment Merge Postings Combination
*For any* set of segments being merged, for each term T appearing in multiple segments, the merged segment's postings list for T should contain the union of all docIDs from the input segments' postings lists (excluding tombstoned documents), with correct term frequencies.
**Validates: Requirements 9.4**

### Property 29: Merge Excludes Tombstoned Documents
*For any* segment merge operation, documents marked as deleted (tombstoned) in any input segment should not appear in the merged segment's docstats or postings lists.
**Validates: Requirements 9.5**

### Property 30: Concurrent Read Operations
*For any* set of concurrent search operations, all searches should complete successfully without errors, and each should return valid results based on the index state at search start time.
**Validates: Requirements 10.1**

### Property 31: Snapshot Isolation for Searches
*For any* search operation that starts before an Add/Delete/Commit sequence, the search should see the index state from before those operations (snapshot isolation).
**Validates: Requirements 10.4**

### Property 32: Little-Endian Integer Encoding
*For any* multi-byte integer written to segment files, reading the bytes and interpreting them as little-endian should produce the original integer value.
**Validates: Requirements 11.1**

### Property 33: Varint Encoding Round-Trip
*For any* non-negative integer encoded as a varint using unsigned LEB128, decoding the varint should produce the original integer value.
**Validates: Requirements 11.2**

### Property 34: Dictionary Term Sorting
*For any* dictionary file (dict.bin), the terms should appear in lexicographically sorted order (byte-wise comparison).
**Validates: Requirements 11.3**

### Property 35: Postings Delta Encoding
*For any* postings list written to postings.bin, the docIDs should be encoded as deltas (first docID as-is, subsequent as delta from previous), and decoding should reconstruct the original sorted docID sequence.
**Validates: Requirements 11.4**

### Property 36: Manifest JSON Format and Atomicity
*For any* manifest update, the manifest.json file should be valid JSON, and the update should be atomic (either fully visible or not visible at all after crash/reopen).
**Validates: Requirements 11.5**

### Property 37: Segment File Magic Byte Validation
*For any* segment file written, the file should start with the correct magic byte sequence for its type, and attempting to read a file with incorrect magic bytes should result in an error.
**Validates: Requirements 12.1, 12.2**

### Property 38: Segment Serialization Round-Trip
*For any* valid segment data structure (dictionary, postings, docstats, filters, trigrams), serializing it to binary format then parsing it back should produce an equivalent data structure with identical content.
**Validates: Requirements 12.5**

## Error Handling

### Error Categories

**Validation Errors**
- Invalid docID (e.g., 0 or reserved values)
- Empty text fields when required
- Invalid filter expressions
- Malformed query strings

**I/O Errors**
- Disk full during commit
- Permission denied on index directory
- Corrupted segment files
- Missing manifest file

**Concurrency Errors**
- Attempting to open an index already opened by another process (file locking)
- Concurrent write attempts (should be prevented by mutex)

**Format Errors**
- Invalid magic bytes in segment files
- Unsupported version numbers
- Truncated or corrupted binary data

### Error Handling Strategy

**Validation Errors**: Return immediately with descriptive error, no state changes

**I/O Errors During Commit**:
- Roll back to previous state
- Leave temporary files for debugging
- Return error to caller
- Index remains in pre-commit state (safe to retry)

**Corrupted Segment Files**:
- Detect during Open() via magic byte and version validation
- Return error, refuse to open index
- Require manual recovery or restore from backup

**Partial Writes**:
- Atomic rename protocol ensures partial writes are never visible
- Temporary directories/files cleaned up on next Open()

**Concurrency Violations**:
- Use file locking (flock) to prevent multiple processes opening same index
- Return "index locked" error if lock cannot be acquired

### Error Return Values

All public API methods return `error` as the last return value:
- `nil` indicates success
- Non-nil error includes descriptive message and error type

Error types should be distinguishable for retry logic:
```go
var (
    ErrIndexLocked    = errors.New("index is locked by another process")
    ErrCorruptedIndex = errors.New("index files are corrupted")
    ErrDiskFull       = errors.New("disk full during commit")
    ErrInvalidQuery   = errors.New("invalid query syntax")
)
```

## Testing Strategy

### Dual Testing Approach

MiniSearchDB requires both **unit tests** and **property-based tests** for comprehensive coverage:

**Unit Tests**: Focus on specific examples, edge cases, and integration points
- Specific document examples (empty fields, special characters, very long text)
- Edge cases (empty index, single document, maximum K value)
- Error conditions (disk full simulation, corrupted files, invalid input)
- Integration between components (analyzer → indexer → segment writer)

**Property-Based Tests**: Verify universal properties across randomized inputs
- Generate random documents, queries, and index operations
- Verify correctness properties hold for all generated inputs
- Minimum 100 iterations per property test (due to randomization)
- Each property test must reference its design document property

### Property-Based Testing Configuration

**Library**: Use [gopter](https://github.com/leanovate/gopter) for Go property-based testing

**Test Structure**:
```go
func TestProperty_DocumentAdditionDurability(t *testing.T) {
    // Feature: minisearchdb, Property 1: Document Addition and Commit Durability
    properties := gopter.NewProperties(nil)
    
    properties.Property("documents persist after commit and reopen", 
        prop.ForAll(
            func(docs []Document) bool {
                // Test implementation
            },
            genDocuments(),
        ))
    
    properties.TestingRun(t, gopter.ConsoleReporter(false))
}
```

**Minimum Iterations**: Configure each property test to run at least 100 iterations
```go
parameters := gopter.DefaultTestParameters()
parameters.MinSuccessfulTests = 100
properties := gopter.NewProperties(parameters)
```

**Test Tags**: Each property test must include a comment referencing the design property:
```go
// Feature: minisearchdb, Property 1: Document Addition and Commit Durability
```

### Test Coverage Goals

**Unit Test Coverage**:
- All public API methods
- Error handling paths
- Edge cases for each component
- File format parsing edge cases

**Property Test Coverage**:
- All 38 correctness properties from design document
- Each property implemented as a single property-based test
- Properties grouped by component for organization

### Testing Milestones

**Milestone 1**: Core indexing and search (Properties 1-17)
- Document management properties (1-4)
- Analysis properties (5-8)
- Indexing properties (9-14)
- Query properties (15-17)

**Milestone 2**: Persistence and crash safety (Properties 24-25, 32-38)
- Commit protocol properties (24-25)
- File format properties (32-38)

**Milestone 3**: Advanced features (Properties 18-23, 26-31)
- Fuzzy search properties (18-20)
- Filter properties (21-23)
- Segment management properties (26-29)
- Concurrency properties (30-31)

### Test Data Generation

**Random Document Generator**:
- Random docIDs (uint64)
- Random text fields with varying lengths (10-1000 tokens)
- Random keyword fields from predefined sets
- Random numeric fields in realistic ranges

**Random Query Generator**:
- Single-term and multi-term queries
- Queries with and without filters
- Queries with varying K values (1-100)

**Random Index State Generator**:
- Indexes with 0-10,000 documents
- Indexes with 1-10 segments
- Indexes with varying deletion rates (0-50%)

### Performance Testing

While not part of correctness properties, performance tests should verify:
- Query latency < 50ms for 10k documents (p95)
- Indexing throughput > 1000 docs/sec
- Memory usage bounded during large batch inserts
- Segment merge completes in reasonable time

These are measured via benchmarks, not property tests.
