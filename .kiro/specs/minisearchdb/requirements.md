# Requirements Document: MiniSearchDB

## Introduction

MiniSearchDB is a lightweight, embedded text search database designed for small to medium datasets (10k-100k documents). It provides full-text search with BM25 ranking, typo-tolerant fuzzy matching, structured filtering, and crash-safe persistence. The system is intended for solo developers, startup engineers, and learners implementing database and information retrieval systems.

## Glossary

- **Index**: A single-node, disk-persisted collection of searchable documents organized into immutable segments
- **Document**: A searchable entity with a unique docID, text fields (title, description, tags), and optional structured fields (numeric, keyword)
- **Segment**: An immutable on-disk unit containing inverted index data, document statistics, and optional stored fields
- **Inverted_Index**: A data structure mapping terms to postings lists (docID + term frequency pairs)
- **BM25**: Best Match 25, a probabilistic ranking function for relevance scoring
- **Trigram**: A sequence of three consecutive characters used for fuzzy/typo-tolerant matching
- **Manifest**: A JSON file tracking active segments and global statistics, updated atomically on commit
- **Postings_List**: A sorted list of (docID, term_frequency) pairs for a specific term
- **Tombstone**: A marker indicating a document has been logically deleted without physically removing it
- **Field_Boost**: A multiplier applied to term frequencies from specific fields to increase their ranking weight
- **Analyzer**: A component that normalizes and tokenizes text into searchable terms

## Requirements

### Requirement 1: Document Management

**User Story:** As a developer, I want to add, update, and delete documents in the index, so that I can maintain an up-to-date searchable dataset.

#### Acceptance Criteria

1. WHEN a document with a unique docID is added, THE Index SHALL store the document and make it searchable after commit
2. WHEN a document with an existing docID is added, THE Index SHALL logically delete the old version and add the new version
3. WHEN a document is deleted by docID, THE Index SHALL mark it with a Tombstone and exclude it from search results
4. WHEN documents are added or deleted, THE Index SHALL persist changes durably after Commit is called
5. THE Index SHALL assign each document a unique internal identifier within each Segment

### Requirement 2: Text Analysis and Tokenization

**User Story:** As a developer, I want text to be normalized and tokenized consistently, so that search queries match indexed content predictably.

#### Acceptance Criteria

1. WHEN text is analyzed, THE Analyzer SHALL convert all characters to lowercase
2. WHEN text is analyzed, THE Analyzer SHALL split tokens on non-alphabetic and non-digit characters
3. WHEN text is analyzed, THE Analyzer SHALL remove punctuation from tokens
4. THE Analyzer SHALL apply the same normalization rules to both indexed documents and search queries
5. WHERE stopword filtering is configured, THE Analyzer SHALL remove stopwords from the token stream

### Requirement 3: Inverted Index Construction

**User Story:** As a developer, I want an inverted index built from documents, so that term-based search is efficient.

#### Acceptance Criteria

1. THE Index SHALL maintain an Inverted_Index mapping each term to its Postings_List
2. WHEN a term appears in a document, THE Postings_List SHALL record the docID and term frequency
3. THE Index SHALL track document length for each document for ranking calculations
4. THE Index SHALL compute document frequency (number of documents containing each term)
5. WHEN the in-memory buffer reaches a threshold, THE Index SHALL flush data to a new immutable Segment

### Requirement 4: BM25 Ranking with Field Boosts

**User Story:** As a developer, I want search results ranked by BM25 with field-level boosts, so that more relevant documents appear first.

#### Acceptance Criteria

1. THE Index SHALL compute BM25 scores using the formula: `idf * (tf*(k1+1)) / (tf + k1*(1 - b + b*(dl/avgdl)))`
2. THE Index SHALL use k1=1.2 and b=0.75 as default BM25 parameters
3. WHEN computing term frequency, THE Index SHALL apply Field_Boost multipliers to terms from different fields
4. THE Index SHALL compute inverse document frequency (idf) as: `ln(1 + (N - df + 0.5)/(df + 0.5))`
5. THE Index SHALL aggregate document frequency and average document length across all active Segments

### Requirement 5: Query Processing

**User Story:** As a user, I want to search using keyword queries, so that I can find relevant documents.

#### Acceptance Criteria

1. WHEN a query string is provided, THE Index SHALL tokenize it using the same Analyzer as indexing
2. THE Index SHALL treat multiple query terms as an AND query by default
3. THE Index SHALL return the top-K documents ranked by BM25 score
4. THE Index SHALL return results as a list of (docID, score) pairs
5. WHERE stored fields are enabled, THE Index SHALL optionally return stored field data with results

### Requirement 6: Fuzzy and Typo-Tolerant Search

**User Story:** As a user, I want search to handle typos and misspellings, so that I can find documents even with inexact queries.

#### Acceptance Criteria

1. THE Index SHALL build a Trigram index mapping each trigram to candidate terms
2. WHEN a query term has low document frequency or zero matches, THE Index SHALL generate trigrams from the term
3. WHEN performing fuzzy expansion, THE Index SHALL retrieve candidate terms sharing trigrams with the query term
4. THE Index SHALL score candidate terms by trigram overlap (Jaccard similarity or shared count)
5. WHEN expanding a query with fuzzy terms, THE Index SHALL apply a reduced weight (e.g., 0.3x) to fuzzy matches

### Requirement 7: Structured Field Filtering

**User Story:** As a developer, I want to filter search results by keyword and numeric fields, so that I can narrow results to specific categories or ranges.

#### Acceptance Criteria

1. WHEN a keyword equality filter is specified, THE Index SHALL return only documents where the keyword field matches the specified value
2. WHEN a numeric range filter is specified, THE Index SHALL return only documents where the numeric field falls within the specified range
3. THE Index SHALL apply filters after scoring (post-filtering)
4. THE Index SHALL support multiple filters combined with AND semantics
5. THE Index SHALL store keyword fields as field_id and value_id pairs for efficient filtering

### Requirement 8: Persistence and Crash Safety

**User Story:** As a developer, I want the index to survive process restarts and crashes, so that indexed data is not lost.

#### Acceptance Criteria

1. WHEN Commit is called, THE Index SHALL write all in-memory data to disk in a new Segment
2. WHEN writing a Segment, THE Index SHALL write all files to a temporary directory, fsync them, then rename atomically
3. WHEN updating the Manifest, THE Index SHALL write to a temporary file, fsync, then rename atomically
4. WHEN the Index is opened, THE Index SHALL load segment metadata and statistics from the Manifest
5. IF a crash occurs before Commit, THE Index SHALL discard uncommitted in-memory data on restart

### Requirement 9: Segment Management and Compaction

**User Story:** As a developer, I want segments to be merged periodically, so that query performance remains fast and deleted documents are reclaimed.

#### Acceptance Criteria

1. THE Index SHALL store data in immutable Segments on disk
2. WHEN creating a new Segment, THE Index SHALL assign it a unique sequential segment ID
3. THE Index SHALL support merging multiple Segments into a single new Segment
4. WHEN merging Segments, THE Index SHALL combine Postings_Lists for each term across segments
5. WHEN merging Segments, THE Index SHALL exclude documents marked with Tombstones from the merged Segment

### Requirement 10: Concurrency Model

**User Story:** As a developer, I want multiple readers to search concurrently while a single writer indexes documents, so that the system remains responsive.

#### Acceptance Criteria

1. THE Index SHALL allow multiple concurrent read operations (searches)
2. THE Index SHALL allow only a single write operation (Add, Delete, Commit) at a time
3. WHEN a search is in progress, THE Index SHALL not block on indexing operations
4. THE Index SHALL provide a consistent snapshot of segments to each search operation
5. THE Index SHALL use a read-write lock to coordinate reader and writer access

### Requirement 11: File Format Compliance

**User Story:** As a developer, I want segment files to follow a well-defined binary format, so that the index is portable and debuggable.

#### Acceptance Criteria

1. THE Index SHALL encode all multi-byte integers in little-endian format
2. THE Index SHALL encode variable-length integers using unsigned LEB128 (varint) encoding
3. WHEN writing dict.bin, THE Index SHALL store terms in lexicographically sorted order
4. WHEN writing postings.bin, THE Index SHALL encode docIDs using delta encoding with varints
5. WHEN writing the Manifest, THE Index SHALL use JSON format and update it atomically via rename

### Requirement 12: Parser and Serializer for Segment Files

**User Story:** As a developer, I want to parse and serialize segment files correctly, so that data integrity is maintained across write-read cycles.

#### Acceptance Criteria

1. WHEN a segment file is written, THE Index SHALL include a magic byte header for format identification
2. WHEN a segment file is read, THE Index SHALL validate the magic bytes and version number
3. THE Index SHALL provide a serializer that writes dict.bin, postings.bin, and docstats.bin in the specified format
4. THE Index SHALL provide a parser that reads dict.bin, postings.bin, and docstats.bin in the specified format
5. FOR ALL valid segment data structures, serializing then parsing SHALL produce an equivalent data structure (round-trip property)
