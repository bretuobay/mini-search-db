# Implementation Plan: MiniSearchDB

## Overview

This implementation plan breaks down MiniSearchDB into incremental milestones, following the technical design's structure. Each task builds on previous work, with property-based tests integrated throughout to validate correctness early. The plan follows a bottom-up approach: core utilities → file formats → indexing → querying → advanced features.

## Tasks

- [x] 1. Set up project structure and core utilities
  - Create Go module with package structure (db, schema, analyze, index, segment, postings, score, query, filter, fuzzy, storage)
  - Implement varint encoding/decoding functions in pkg/postings
  - Implement delta encoding/decoding for docID lists
  - Set up gopter for property-based testing
  - _Requirements: 11.2, 11.4_

- [ ]* 1.1 Write property test for varint round-trip
  - **Property 33: Varint Encoding Round-Trip**
  - **Validates: Requirements 11.2**

- [ ]* 1.2 Write property test for delta encoding round-trip
  - **Property 35: Postings Delta Encoding**
  - **Validates: Requirements 11.4**

- [x] 2. Implement text analyzer
  - [x] 2.1 Create Analyzer interface and StandardAnalyzer in pkg/analyze
    - Implement lowercase normalization
    - Implement tokenization on non-alphanumeric boundaries
    - Support configurable stopword list
    - _Requirements: 2.1, 2.2, 2.5_

  - [x] 2.2 Write property test for lowercase conversion
    - **Property 5: Analyzer Produces Lowercase Tokens**
    - **Validates: Requirements 2.1**

  - [ ]* 2.3 Write property test for token alphanumeric constraint
    - **Property 6: Analyzer Splits on Non-Alphanumeric Characters**
    - **Validates: Requirements 2.2**

  - [ ]* 2.4 Write property test for analyzer consistency
    - **Property 7: Analyzer Consistency Between Indexing and Querying**
    - **Validates: Requirements 2.4, 5.1**

  - [ ]* 2.5 Write property test for stopword removal
    - **Property 8: Stopword Removal When Configured**
    - **Validates: Requirements 2.5**

- [ ] 3. Implement segment file writers
  - [ ] 3.1 Implement dict.bin writer in pkg/segment
    - Write magic bytes, version, flags, term count
    - Write sorted term entries with offsets, lengths, and DF
    - Support little-endian encoding for all fixed-width integers
    - _Requirements: 11.1, 11.3, 12.1_

  - [ ] 3.2 Implement postings.bin writer in pkg/segment
    - Write magic bytes and header
    - Write postings lists with delta-encoded docIDs and varints
    - Track offsets for dictionary references
    - _Requirements: 11.2, 11.4, 12.1_

  - [ ] 3.3 Implement docstats.bin writer in pkg/segment
    - Write magic bytes and header
    - Write docID and doc length for each document
    - _Requirements: 12.1_

  - [ ] 3.4 Implement fields_kv.bin and fields_num.bin writers
    - Write keyword field store with field_id/value_id pairs
    - Write numeric field store with typed values
    - _Requirements: 7.5_

  - [ ]* 3.5 Write property test for little-endian encoding
    - **Property 32: Little-Endian Integer Encoding**
    - **Validates: Requirements 11.1**

  - [ ]* 3.6 Write property test for dictionary term sorting
    - **Property 34: Dictionary Term Sorting**
    - **Validates: Requirements 11.3**

- [ ] 4. Implement segment file readers
  - [ ] 4.1 Implement dict.bin reader in pkg/segment
    - Validate magic bytes and version
    - Parse term entries into in-memory Dictionary structure
    - Support binary search or map-based term lookup
    - _Requirements: 12.2_

  - [ ] 4.2 Implement postings.bin reader in pkg/segment
    - Validate magic bytes and version
    - Decode postings lists from offset/length pairs
    - Reconstruct docIDs from deltas
    - _Requirements: 12.2_

  - [ ] 4.3 Implement docstats.bin reader in pkg/segment
    - Validate magic bytes and version
    - Load document statistics into memory or support indexed access
    - _Requirements: 12.2_

  - [ ] 4.4 Implement fields_kv.bin and fields_num.bin readers
    - Parse keyword and numeric field stores
    - Support efficient lookup by document ordinal
    - _Requirements: 7.5_

  - [ ]* 4.5 Write property test for magic byte validation
    - **Property 37: Segment File Magic Byte Validation**
    - **Validates: Requirements 12.1, 12.2**

  - [ ]* 4.6 Write property test for segment serialization round-trip
    - **Property 38: Segment Serialization Round-Trip**
    - **Validates: Requirements 12.5**

- [ ] 5. Checkpoint - Ensure file format tests pass
  - Ensure all tests pass, ask the user if questions arise.

- [ ] 6. Implement in-memory indexing
  - [ ] 6.1 Create MemIndex type in pkg/index
    - Implement AddDocument method with field boost application
    - Track term → docID → weighted_tf mappings
    - Track document statistics (docID, length)
    - Compute document frequency per term
    - _Requirements: 1.1, 3.2, 3.3, 3.4, 4.3_

  - [ ] 6.2 Implement segment flushing from MemIndex
    - Sort terms lexicographically
    - Sort docIDs within each postings list
    - Write dict.bin, postings.bin, docstats.bin
    - Write meta.json with segment metadata
    - _Requirements: 3.5, 8.1_

  - [ ]* 6.3 Write property test for postings list correctness
    - **Property 9: Postings Lists Contain Correct DocIDs and Term Frequencies**
    - **Validates: Requirements 3.2**

  - [ ]* 6.4 Write property test for document length tracking
    - **Property 10: Document Length Tracking**
    - **Validates: Requirements 3.3**

  - [ ]* 6.5 Write property test for document frequency accuracy
    - **Property 11: Document Frequency Accuracy**
    - **Validates: Requirements 3.4**

  - [ ]* 6.6 Write property test for field boost application
    - **Property 13: Field Boost Application**
    - **Validates: Requirements 4.3**

- [ ] 7. Implement BM25 scoring
  - [ ] 7.1 Create BM25Scorer in pkg/score
    - Implement IDF calculation: ln(1 + (N - df + 0.5)/(df + 0.5))
    - Implement BM25 score formula with k1=1.2, b=0.75
    - Support configurable parameters
    - _Requirements: 4.1, 4.2, 4.4_

  - [ ] 7.2 Implement TopKHeap in pkg/score
    - Min-heap to track top K results by score
    - Support Push and Results methods
    - _Requirements: 5.3_

  - [ ]* 7.3 Write property test for BM25 formula correctness
    - **Property 12: BM25 Score Formula Correctness**
    - **Validates: Requirements 4.1, 4.4**

  - [ ]* 7.4 Write property test for top-K constraints
    - **Property 16: Top-K Result Constraints**
    - **Validates: Requirements 5.3**

- [ ] 8. Implement manifest and storage layer
  - [ ] 8.1 Create Manifest type in pkg/storage
    - Define JSON structure with version, segments, stats
    - Implement LoadManifest and Save methods
    - _Requirements: 8.4, 11.5_

  - [ ] 8.2 Implement atomic commit protocol in pkg/storage
    - Write segment files to temporary directory
    - Fsync all files
    - Atomic rename of segment directory
    - Write manifest.json.tmp, fsync, atomic rename
    - Fsync parent directory
    - _Requirements: 8.1, 8.2, 8.3_

  - [ ] 8.3 Implement TombstoneLog in pkg/storage
    - Track deleted docIDs in memory
    - Persist to tombstones.log file
    - Load on startup
    - _Requirements: 1.3_

  - [ ]* 8.4 Write property test for atomic commit protocol
    - **Property 24: Atomic Commit Protocol**
    - **Validates: Requirements 8.1, 8.2, 8.3**

  - [ ]* 8.5 Write property test for manifest JSON format
    - **Property 36: Manifest JSON Format and Atomicity**
    - **Validates: Requirements 11.5**

- [ ] 9. Checkpoint - Ensure storage layer tests pass
  - Ensure all tests pass, ask the user if questions arise.

- [ ] 10. Implement core Index API
  - [ ] 10.1 Create Index type in pkg/db
    - Implement Open method: load manifest, open segments, load tombstones
    - Implement Close method: cleanup resources
    - Add RWMutex for concurrency control
    - _Requirements: 8.4, 10.2, 10.5_

  - [ ] 10.2 Implement Add and Delete methods
    - Add: analyze document, add to MemIndex with field boosts
    - Delete: add docID to tombstone log
    - Check flush threshold and trigger segment creation
    - _Requirements: 1.1, 1.2, 1.3_

  - [ ] 10.3 Implement Commit method
    - Flush MemIndex to new segment if non-empty
    - Update manifest with new segment
    - Persist tombstones
    - Atomic manifest commit
    - _Requirements: 1.4, 8.1_

  - [ ]* 10.4 Write property test for document addition durability
    - **Property 1: Document Addition and Commit Durability**
    - **Validates: Requirements 1.1, 1.4, 8.4**

  - [ ]* 10.5 Write property test for document update
    - **Property 2: Document Update Replaces Old Version**
    - **Validates: Requirements 1.2**

  - [ ]* 10.6 Write property test for document deletion
    - **Property 3: Deleted Documents Excluded from Results**
    - **Validates: Requirements 1.3**

  - [ ]* 10.7 Write property test for uncommitted data discard
    - **Property 25: Uncommitted Data Discarded on Crash**
    - **Validates: Requirements 8.5**

- [ ] 11. Implement query processing
  - [ ] 11.1 Create Query type and parser in pkg/query
    - Parse query string using analyzer
    - Support multi-term queries with AND semantics
    - _Requirements: 5.1, 5.2_

  - [ ] 11.2 Implement Search method in pkg/db
    - Acquire read lock for snapshot isolation
    - For each query term, retrieve postings from all segments
    - Accumulate BM25 scores in map[docID]score
    - Filter by AND semantics (all terms must match)
    - Exclude tombstoned documents
    - Use TopKHeap to select top K results
    - _Requirements: 5.2, 5.3, 5.4, 10.1, 10.3_

  - [ ] 11.3 Implement global statistics aggregation
    - Aggregate DF across all segments
    - Compute global average document length
    - _Requirements: 4.5_

  - [ ]* 11.4 Write property test for AND query semantics
    - **Property 15: AND Query Semantics**
    - **Validates: Requirements 5.2**

  - [ ]* 11.5 Write property test for result structure
    - **Property 17: Result Structure Completeness**
    - **Validates: Requirements 5.4, 5.5**

  - [ ]* 11.6 Write property test for global statistics aggregation
    - **Property 14: Global Statistics Aggregation**
    - **Validates: Requirements 4.5**

- [ ] 12. Implement structured field filtering
  - [ ] 12.1 Create filter expression types in pkg/filter
    - Implement KeywordEq, NumericRange, And expressions
    - Implement Evaluate method for each type
    - _Requirements: 7.1, 7.2, 7.4_

  - [ ] 12.2 Integrate filters into Search method
    - Apply filters post-scoring to candidate documents
    - Read keyword and numeric fields from segment stores
    - _Requirements: 7.3_

  - [ ]* 12.3 Write property test for keyword filter correctness
    - **Property 21: Keyword Filter Correctness**
    - **Validates: Requirements 7.1**

  - [ ]* 12.4 Write property test for numeric range filter correctness
    - **Property 22: Numeric Range Filter Correctness**
    - **Validates: Requirements 7.2**

  - [ ]* 12.5 Write property test for multiple filter AND semantics
    - **Property 23: Multiple Filter AND Semantics**
    - **Validates: Requirements 7.4**

- [ ] 13. Checkpoint - Ensure core search functionality works
  - Ensure all tests pass, ask the user if questions arise.

- [ ] 14. Implement trigram fuzzy matching
  - [ ] 14.1 Create TrigramIndex in pkg/fuzzy
    - Implement GenerateTrigrams with padding (^term$)
    - Implement BuildTrigramIndex from term list
    - Implement JaccardSimilarity calculation
    - _Requirements: 6.1_

  - [ ] 14.2 Implement trigrams.bin writer and reader in pkg/segment
    - Write trigram dictionary and postings
    - Read and query trigram index
    - _Requirements: 6.1_

  - [ ] 14.3 Integrate trigram index into segment flushing
    - Build trigram index from dictionary terms during flush
    - Write trigrams.bin file
    - _Requirements: 6.1_

  - [ ] 14.4 Implement fuzzy query expansion in pkg/query
    - Detect low/zero DF terms
    - Generate trigrams from query term
    - Query trigram index for candidates
    - Score candidates by Jaccard similarity
    - Add top M candidates with reduced weight (0.3x)
    - _Requirements: 6.2, 6.3, 6.4, 6.5_

  - [ ]* 14.5 Write property test for trigram index completeness
    - **Property 18: Trigram Index Completeness**
    - **Validates: Requirements 6.1**

  - [ ]* 14.6 Write property test for fuzzy expansion trigram sharing
    - **Property 19: Fuzzy Expansion Trigram Sharing**
    - **Validates: Requirements 6.3**

  - [ ]* 14.7 Write property test for fuzzy match weight reduction
    - **Property 20: Fuzzy Match Weight Reduction**
    - **Validates: Requirements 6.5**

- [ ] 15. Implement segment merging and compaction
  - [ ] 15.1 Implement Merge method in pkg/db
    - Read multiple segments
    - Merge postings lists for each term (k-way merge)
    - Exclude tombstoned documents
    - Write merged segment
    - Update manifest to replace old segments with merged segment
    - _Requirements: 9.3, 9.4, 9.5_

  - [ ] 15.2 Implement segment ID management
    - Ensure unique, sequential segment IDs
    - Track next_segment_id in manifest
    - _Requirements: 9.2_

  - [ ]* 15.3 Write property test for segment ID uniqueness
    - **Property 27: Segment ID Uniqueness and Sequentiality**
    - **Validates: Requirements 9.2**

  - [ ]* 15.4 Write property test for merge postings combination
    - **Property 28: Segment Merge Postings Combination**
    - **Validates: Requirements 9.4**

  - [ ]* 15.5 Write property test for merge excludes tombstones
    - **Property 29: Merge Excludes Tombstoned Documents**
    - **Validates: Requirements 9.5**

  - [ ]* 15.6 Write property test for segment immutability
    - **Property 26: Segment Immutability**
    - **Validates: Requirements 9.1**

- [ ] 16. Implement concurrency controls
  - [ ] 16.1 Add file locking to Open method
    - Use flock to prevent multiple processes opening same index
    - Return ErrIndexLocked if lock fails
    - _Requirements: 10.2_

  - [ ] 16.2 Verify RWMutex usage for snapshot isolation
    - Readers acquire read lock, get segment snapshot
    - Writers acquire write lock for Add/Delete/Commit
    - _Requirements: 10.1, 10.3, 10.4_

  - [ ]* 16.3 Write property test for concurrent reads
    - **Property 30: Concurrent Read Operations**
    - **Validates: Requirements 10.1**

  - [ ]* 16.4 Write property test for snapshot isolation
    - **Property 31: Snapshot Isolation for Searches**
    - **Validates: Requirements 10.4**

- [ ] 17. Implement stored fields support (optional)
  - [ ] 17.1 Implement stored.bin writer and reader in pkg/segment
    - Write docID, length, payload for each document
    - Support retrieval by docID
    - _Requirements: 5.5_

  - [ ] 17.2 Integrate stored fields into Add and Search
    - Store optional fields during Add
    - Return stored fields in search results if enabled
    - _Requirements: 5.5_

- [ ] 18. Add error handling and validation
  - [ ] 18.1 Define error types in pkg/db
    - ErrIndexLocked, ErrCorruptedIndex, ErrDiskFull, ErrInvalidQuery
    - _Requirements: all error handling_

  - [ ] 18.2 Add validation to public API methods
    - Validate docID is non-zero
    - Validate text fields are non-empty where required
    - Validate filter expressions are well-formed
    - _Requirements: all validation_

  - [ ] 18.3 Add error handling to I/O operations
    - Handle disk full during commit (rollback)
    - Handle corrupted files during Open (return error)
    - Clean up temporary files on error
    - _Requirements: 8.1, 8.2, 8.3_

  - [ ]* 18.4 Write unit tests for error conditions
    - Test invalid input validation
    - Test corrupted file handling
    - Test disk full simulation

- [ ] 19. Final checkpoint - Integration testing
  - [ ] 19.1 Write integration test for full workflow
    - Open index, add documents, commit, search, verify results
    - Close and reopen, verify persistence
    - Add more documents, merge segments, verify correctness
    - _Requirements: all_

  - [ ]* 19.2 Write property test for unique internal IDs
    - **Property 4: Unique Internal IDs Within Segments**
    - **Validates: Requirements 1.5**

  - [ ] 19.3 Run all property tests with 100+ iterations
    - Verify all 38 properties pass consistently
    - Fix any failures discovered

  - [ ] 19.4 Ensure all tests pass
    - Ensure all tests pass, ask the user if questions arise.

- [ ] 20. Documentation and examples
  - [ ] 20.1 Write package documentation (godoc)
    - Document all public types and methods
    - Include usage examples
    - Document file formats

  - [ ] 20.2 Create example programs
    - Simple indexing and search example
    - Example with filters and fuzzy search
    - Example with segment merging

  - [ ] 20.3 Write README with quickstart guide
    - Installation instructions
    - Basic usage example
    - Link to full documentation

## Notes

- Tasks marked with `*` are optional and can be skipped for faster MVP
- Each task references specific requirements for traceability
- Checkpoints ensure incremental validation at key milestones
- Property tests validate universal correctness properties with randomized inputs
- Unit tests validate specific examples, edge cases, and error conditions
- The implementation follows a bottom-up approach: utilities → file formats → indexing → querying → advanced features
- Concurrency is built in from the start with RWMutex
- File format compliance is validated early through round-trip properties
- Fuzzy search and segment merging are implemented after core functionality is stable
