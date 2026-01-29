package db

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"syscall"

	"github.com/minisearchdb/minisearchdb/pkg/analyze"
	"github.com/minisearchdb/minisearchdb/pkg/filter"
	"github.com/minisearchdb/minisearchdb/pkg/index"
	"github.com/minisearchdb/minisearchdb/pkg/segment"
	"github.com/minisearchdb/minisearchdb/pkg/score"
	"github.com/minisearchdb/minisearchdb/pkg/query"
	"github.com/minisearchdb/minisearchdb/pkg/storage"
)

// Index provides the public API for MiniSearchDB.
type Index struct {
	root      string
	segmentsDir string
	manifestPath string
	lockFile *os.File
	segments  []*SegmentHandle
	manifest  *storage.Manifest
	tombstone *storage.TombstoneLog
	mem       *index.MemIndex
	memCfg    index.MemIndexConfig
	scorer    score.BM25Scorer
	storedPending map[uint64][]byte
	flushThreshold int
	mu        sync.RWMutex
}

// SegmentHandle holds readers for a single segment.
type SegmentHandle struct {
	ID       string
	Dir      string
	Meta     *segment.SegmentMeta
	Dict     *segment.Dictionary
	Postings *segment.PostingsFile
	DocStats *segment.DocStatsTable
	FieldsKV *segment.FieldsKVTable
	FieldsNum *segment.FieldsNumTable
	Stored   *segment.StoredReader
}

// SearchResult includes optional stored payload.
type SearchResult struct {
	DocID  uint64
	Score  float64
	Stored []byte
}

// IndexConfig configures Index behavior.
type IndexConfig struct {
	Analyzer          analyze.Analyzer
	FieldBoosts       map[string]float64
	MemFlushThreshold int
}


// Open opens an index at rootDir and loads its manifest, segments, and tombstones.
func Open(rootDir string) (*Index, error) {
	return OpenWithConfig(rootDir, IndexConfig{})
}

// OpenWithConfig opens an index with explicit configuration.
func OpenWithConfig(rootDir string, cfg IndexConfig) (*Index, error) {
	if rootDir == "" {
		return nil, ErrInvalidInput
	}
	if err := os.MkdirAll(rootDir, 0o755); err != nil {
		return nil, err
	}
	lockPath := filepath.Join(rootDir, "LOCK")
	lockFile, err := os.OpenFile(lockPath, os.O_CREATE|os.O_RDWR, 0o644)
	if err != nil {
		return nil, err
	}
	if err := syscall.Flock(int(lockFile.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		_ = lockFile.Close()
		if errors.Is(err, syscall.EWOULDBLOCK) {
			return nil, ErrIndexLocked
		}
		return nil, err
	}
	cleanupLock := func() {
		_ = syscall.Flock(int(lockFile.Fd()), syscall.LOCK_UN)
		_ = lockFile.Close()
	}
	segmentsDir := filepath.Join(rootDir, "segments")
	if err := os.MkdirAll(segmentsDir, 0o755); err != nil {
		cleanupLock()
		return nil, err
	}

	manifestPath := filepath.Join(rootDir, "manifest.json")
	manifest, err := storage.LoadManifest(manifestPath)
	if err != nil {
		if os.IsNotExist(err) {
			manifest = &storage.Manifest{
				Version:       1,
				Segments:      []string{},
				NextSegmentID: 1,
			}
			if err := manifest.Save(manifestPath); err != nil {
				cleanupLock()
				return nil, err
			}
		} else {
			cleanupLock()
			return nil, wrapCorruption(err)
		}
	}

	tombstone, err := storage.NewTombstoneLog(filepath.Join(rootDir, "tombstones.log"))
	if err != nil {
		cleanupLock()
		return nil, err
	}

	handles := make([]*SegmentHandle, 0, len(manifest.Segments))
	for _, segID := range manifest.Segments {
		handle, err := openSegment(segmentsDir, segID)
		if err != nil {
			cleanupLock()
			return nil, wrapCorruption(err)
		}
		handles = append(handles, handle)
	}

	memCfg := index.MemIndexConfig{
		Analyzer:    cfg.Analyzer,
		FieldBoosts: cfg.FieldBoosts,
	}
	mem := index.NewMemIndex(memCfg)
	flushThreshold := cfg.MemFlushThreshold
	scorer := score.NewBM25Scorer(0, 0)

	return &Index{
		root:           rootDir,
		segmentsDir:    segmentsDir,
		manifestPath:   manifestPath,
		lockFile:       lockFile,
		segments:       handles,
		manifest:       manifest,
		tombstone:      tombstone,
		mem:            mem,
		memCfg:         memCfg,
		scorer:         scorer,
		storedPending:  make(map[uint64][]byte),
		flushThreshold: flushThreshold,
	}, nil
}

// Close releases resources held by the Index.
func (idx *Index) Close() error {
	if idx == nil {
		return nil
	}
	idx.mu.Lock()
	defer idx.mu.Unlock()

	var firstErr error
	for _, seg := range idx.segments {
		if seg.Postings != nil {
			if err := seg.Postings.Close(); err != nil && firstErr == nil {
				firstErr = err
			}
		}
		if seg.Stored != nil {
			if err := seg.Stored.Close(); err != nil && firstErr == nil {
				firstErr = err
			}
		}
	}
	idx.segments = nil
	if idx.lockFile != nil {
		_ = syscall.Flock(int(idx.lockFile.Fd()), syscall.LOCK_UN)
		if err := idx.lockFile.Close(); err != nil && firstErr == nil {
			firstErr = err
		}
		idx.lockFile = nil
	}
	return firstErr
}

// AddDocument adds a document to the in-memory index and flushes if needed.
func (idx *Index) AddDocument(docID uint64, textFields map[string]string) error {
	if idx == nil {
		return fmt.Errorf("index is nil")
	}
	if docID == 0 {
		return ErrInvalidInput
	}
	if len(textFields) == 0 {
		return ErrInvalidInput
	}
	idx.mu.Lock()
	defer idx.mu.Unlock()

	idx.tombstone.Undelete(docID)
	if err := idx.mem.AddDocument(docID, textFields); err != nil {
		return err
	}
	return idx.maybeFlush()
}

// AddDocumentWithStored adds a document with a stored payload.
func (idx *Index) AddDocumentWithStored(docID uint64, textFields map[string]string, payload []byte) error {
	if idx == nil {
		return fmt.Errorf("index is nil")
	}
	if docID == 0 {
		return ErrInvalidInput
	}
	if len(textFields) == 0 {
		return ErrInvalidInput
	}
	idx.mu.Lock()
	defer idx.mu.Unlock()

	idx.tombstone.Undelete(docID)
	if err := idx.mem.AddDocument(docID, textFields); err != nil {
		return err
	}
	if payload != nil {
		idx.storedPending[docID] = payload
	}
	return idx.maybeFlush()
}

// Delete marks a document as deleted in the tombstone log.
func (idx *Index) Delete(docID uint64) error {
	if idx == nil {
		return fmt.Errorf("index is nil")
	}
	if docID == 0 {
		return ErrInvalidInput
	}
	idx.mu.Lock()
	defer idx.mu.Unlock()

	idx.tombstone.Delete(docID)
	return idx.maybeFlush()
}

// Commit flushes any in-memory documents, persists tombstones, and updates the manifest.
func (idx *Index) Commit() error {
	if idx == nil {
		return fmt.Errorf("index is nil")
	}
	idx.mu.Lock()
	defer idx.mu.Unlock()

	if err := idx.flushMemIndex(); err != nil {
		return err
	}
	return idx.tombstone.Persist()
}

// Merge compacts existing segments into a single merged segment.
func (idx *Index) Merge() error {
	if idx == nil {
		return fmt.Errorf("index is nil")
	}
	idx.mu.Lock()
	defer idx.mu.Unlock()

	if len(idx.segments) < 2 {
		return nil
	}

	docTermTF := make(map[uint64]map[string]uint32)
	for _, seg := range idx.segments {
		for _, entry := range seg.Dict.Entries {
			postingsList, err := seg.Postings.ReadPostingsList(entry)
			if err != nil {
				return err
			}
			for _, p := range postingsList {
				if idx.tombstone.Deleted(p.DocID) {
					continue
				}
				termMap, ok := docTermTF[p.DocID]
				if !ok {
					termMap = make(map[string]uint32)
					docTermTF[p.DocID] = termMap
				}
				termMap[entry.Term] += p.TF
			}
		}
	}

	if len(docTermTF) == 0 {
		return nil
	}

	segID, err := idx.nextSegmentID()
	if err != nil {
		return err
	}
	tmpDir := filepath.Join(idx.root, fmt.Sprintf(".tmp_%s", segID))
	finalDir := filepath.Join(idx.segmentsDir, segID)

	if err := os.MkdirAll(tmpDir, 0o755); err != nil {
		return err
	}

	merged := index.NewMemIndex(idx.memCfg)
	for docID, termMap := range docTermTF {
		textFields := make(map[string]string)
		for term, tf := range termMap {
			textFields[term] = repeatToken(term, int(tf))
		}
		if err := merged.AddDocument(docID, textFields); err != nil {
			_ = os.RemoveAll(tmpDir)
			return err
		}
	}

	meta, err := merged.FlushSegment(tmpDir, segID)
	if err != nil {
		_ = os.RemoveAll(tmpDir)
		return err
	}

	idx.manifest.Segments = []string{segID}
	idx.manifest.DocCountLive = meta.DocCountLive
	if meta.DocCountLive > 0 {
		idx.manifest.AvgDocLen = float64(meta.Stats.TotalDocLen) / float64(meta.DocCountLive)
	} else {
		idx.manifest.AvgDocLen = 0
	}
	idx.manifest.CommitGeneration++

	if err := storage.CommitSegment(tmpDir, finalDir, idx.manifestPath, idx.manifest); err != nil {
		return mapIOErr(err)
	}

	for _, seg := range idx.segments {
		if seg.Postings != nil {
			_ = seg.Postings.Close()
		}
		_ = os.RemoveAll(seg.Dir)
	}

	handle, err := openSegment(idx.segmentsDir, segID)
	if err != nil {
		return err
	}
	idx.segments = []*SegmentHandle{handle}
	return nil
}

func (idx *Index) maybeFlush() error {
	if idx.flushThreshold <= 0 || int(idx.mem.DocCount()) < idx.flushThreshold {
		return nil
	}
	return idx.flushMemIndex()
}

func repeatToken(token string, count int) string {
	if count <= 0 {
		return ""
	}
	if count == 1 {
		return token
	}
	out := make([]byte, 0, len(token)*count+count-1)
	for i := 0; i < count; i++ {
		if i > 0 {
			out = append(out, ' ')
		}
		out = append(out, token...)
	}
	return string(out)
}

func (idx *Index) nextSegmentID() (string, error) {
	for {
		candidate := fmt.Sprintf("seg_%06d", idx.manifest.NextSegmentID)
		path := filepath.Join(idx.segmentsDir, candidate)
		if _, err := os.Stat(path); err != nil {
			if os.IsNotExist(err) {
				idx.manifest.NextSegmentID++
				return candidate, nil
			}
			return "", err
		}
		idx.manifest.NextSegmentID++
	}
}

func (idx *Index) flushMemIndex() error {
	if idx.mem.DocCount() == 0 {
		return nil
	}

	segID, err := idx.nextSegmentID()
	if err != nil {
		return err
	}
	tmpDir := filepath.Join(idx.root, fmt.Sprintf(".tmp_%s", segID))
	finalDir := filepath.Join(idx.segmentsDir, segID)

	if err := os.MkdirAll(tmpDir, 0o755); err != nil {
		return err
	}
	meta, err := idx.mem.FlushSegment(tmpDir, segID)
	if err != nil {
		_ = os.RemoveAll(tmpDir)
		return err
	}

	if len(idx.storedPending) > 0 {
		records := make([]segment.StoredRecord, 0, len(idx.storedPending))
		for _, docID := range idx.mem.DocIDs() {
			payload, ok := idx.storedPending[docID]
			if !ok {
				continue
			}
			records = append(records, segment.StoredRecord{
				DocID:   docID,
				Payload: payload,
			})
		}
		if len(records) > 0 {
			if err := segment.WriteStoredFile(filepath.Join(tmpDir, "stored.bin"), records); err != nil {
				_ = os.RemoveAll(tmpDir)
				return err
			}
		}
	}

	totalDocLen := uint64(idx.manifest.AvgDocLen * float64(idx.manifest.DocCountLive))
	totalDocLen += meta.Stats.TotalDocLen
	idx.manifest.DocCountLive += meta.DocCountLive
	if idx.manifest.DocCountLive > 0 {
		idx.manifest.AvgDocLen = float64(totalDocLen) / float64(idx.manifest.DocCountLive)
	}
	idx.manifest.Segments = append(idx.manifest.Segments, segID)
	idx.manifest.CommitGeneration++

	if err := storage.CommitSegment(tmpDir, finalDir, idx.manifestPath, idx.manifest); err != nil {
		return mapIOErr(err)
	}

	handle, err := openSegment(idx.segmentsDir, segID)
	if err != nil {
		return err
	}
	idx.segments = append(idx.segments, handle)
	idx.mem = index.NewMemIndex(idx.memCfg)
	idx.storedPending = make(map[uint64][]byte)
	return nil
}

// Search executes a query across all segments and returns top K results.
func (idx *Index) Search(q query.Query, k int, filters ...filter.Expr) ([]score.ScoredDoc, error) {
	if len(q.Terms) == 0 && q.Raw != "" {
		return nil, ErrInvalidQuery
	}
	results, _, err := idx.searchInternal(q, k, false, filters...)
	if err != nil {
		return nil, err
	}
	scored := make([]score.ScoredDoc, 0, len(results))
	for _, res := range results {
		scored = append(scored, score.ScoredDoc{DocID: res.DocID, Score: res.Score})
	}
	return scored, nil
}

// SearchWithStored executes a query and includes stored payloads if available.
func (idx *Index) SearchWithStored(q query.Query, k int, filters ...filter.Expr) ([]SearchResult, error) {
	if len(q.Terms) == 0 && q.Raw != "" {
		return nil, ErrInvalidQuery
	}
	results, _, err := idx.searchInternal(q, k, true, filters...)
	if err != nil {
		return nil, err
	}
	return results, nil
}

func (idx *Index) searchInternal(q query.Query, k int, includeStored bool, filters ...filter.Expr) ([]SearchResult, map[uint64]*SegmentHandle, error) {
	if idx == nil {
		return nil, nil, fmt.Errorf("index is nil")
	}
	idx.mu.RLock()
	defer idx.mu.RUnlock()

	if k <= 0 {
		return []SearchResult{}, map[uint64]*SegmentHandle{}, nil
	}
	if len(q.Terms) == 0 {
		return []SearchResult{}, map[uint64]*SegmentHandle{}, nil
	}

	totalDocs, avgDocLen := idx.globalStats()
	if avgDocLen <= 0 {
		avgDocLen = 1
	}

	scores := make(map[uint64]float64)
	matchCount := make(map[uint64]int)
	docSegment := make(map[uint64]*SegmentHandle)

	for _, term := range q.Terms {
		df := aggregateDF(idx.segments, term)
		if df == 0 {
			continue
		}
		for _, seg := range idx.segments {
			entry, ok := seg.Dict.Index[term]
			if !ok {
				continue
			}
			postingsList, err := seg.Postings.ReadPostingsList(entry)
			if err != nil {
				return nil, nil, err
			}
			for _, p := range postingsList {
				if idx.tombstone.Deleted(p.DocID) {
					continue
				}
				docLen := docLenForDoc(seg.DocStats, p.DocID)
				score := idx.scorer.Score(p.TF, docLen, avgDocLen, totalDocs, uint64(df))
				scores[p.DocID] += score
				matchCount[p.DocID]++
				if _, ok := docSegment[p.DocID]; !ok {
					docSegment[p.DocID] = seg
				}
			}
		}
	}

	h := score.NewTopKHeap(k)
	for docID, sc := range scores {
		if matchCount[docID] != len(q.Terms) {
			continue
		}
		if len(filters) > 0 {
			seg := docSegment[docID]
			if seg == nil {
				continue
			}
			ctx, ok := filterContext(seg, docID)
			if !ok {
				continue
			}
			if !(filter.And{Exprs: filters}).Evaluate(ctx) {
				continue
			}
		}
		h.Push(score.ScoredDoc{DocID: docID, Score: sc})
	}
	scored := h.Results()
	results := make([]SearchResult, 0, len(scored))
	for _, res := range scored {
		result := SearchResult{DocID: res.DocID, Score: res.Score}
		if includeStored {
			if seg := docSegment[res.DocID]; seg != nil && seg.Stored != nil {
				payload, ok, err := seg.Stored.Get(res.DocID)
				if err != nil {
					return nil, nil, err
				}
				if ok {
					result.Stored = payload
				}
			}
		}
		results = append(results, result)
	}
	return results, docSegment, nil
}

func mapIOErr(err error) error {
	if errors.Is(err, syscall.ENOSPC) {
		return ErrDiskFull
	}
	return err
}

func wrapCorruption(err error) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("%w: %v", ErrCorruptedIndex, err)
}

func aggregateDF(segments []*SegmentHandle, term string) uint32 {
	var df uint32
	for _, seg := range segments {
		if entry, ok := seg.Dict.Index[term]; ok {
			df += entry.DF
		}
	}
	return df
}

func docLenForDoc(table *segment.DocStatsTable, docID uint64) uint32 {
	if table == nil {
		return 0
	}
	for _, entry := range table.Entries {
		if entry.DocID == docID {
			return entry.DocLen
		}
	}
	return 0
}

func filterContext(seg *SegmentHandle, docID uint64) (filter.EvalContext, bool) {
	ordinal, ok := docOrdinalForDoc(seg.DocStats, docID)
	if !ok {
		return filter.EvalContext{}, false
	}
	var kvRow *segment.FieldsKVRow
	if seg.FieldsKV != nil && ordinal < len(seg.FieldsKV.Rows) {
		row := seg.FieldsKV.Rows[ordinal]
		kvRow = &row
	}
	var numRow *segment.FieldsNumRow
	if seg.FieldsNum != nil && ordinal < len(seg.FieldsNum.Rows) {
		row := seg.FieldsNum.Rows[ordinal]
		numRow = &row
	}

	ctx := filter.EvalContext{
		KeywordValue: func(fieldID uint16) (uint32, bool) {
			if kvRow == nil {
				return 0, false
			}
			for _, pair := range kvRow.Fields {
				if pair.FieldID == fieldID {
					return pair.ValueID, true
				}
			}
			return 0, false
		},
		NumericValue: func(fieldID uint16) (float64, bool) {
			if numRow == nil || seg.FieldsNum == nil {
				return 0, false
			}
			for i, desc := range seg.FieldsNum.Descriptors {
				if desc.FieldID != fieldID {
					continue
				}
				if i >= len(numRow.Values) {
					return 0, false
				}
				val := numRow.Values[i]
				switch val.Type {
				case segment.NumFieldInt64:
					return float64(val.Int64), true
				case segment.NumFieldFloat64:
					return val.Float64, true
				default:
					return 0, false
				}
			}
			return 0, false
		},
	}
	return ctx, true
}

func docOrdinalForDoc(table *segment.DocStatsTable, docID uint64) (int, bool) {
	if table == nil {
		return 0, false
	}
	for i, entry := range table.Entries {
		if entry.DocID == docID {
			return i, true
		}
	}
	return 0, false
}

func (idx *Index) globalStats() (uint64, float64) {
	var totalDocs uint64
	var totalDocLen uint64
	for _, seg := range idx.segments {
		if seg.Meta != nil {
			totalDocs += seg.Meta.DocCountLive
			totalDocLen += seg.Meta.Stats.TotalDocLen
			continue
		}
		if seg.DocStats != nil {
			for _, entry := range seg.DocStats.Entries {
				totalDocs++
				totalDocLen += uint64(entry.DocLen)
			}
		}
	}
	if totalDocs == 0 {
		return 0, 0
	}
	return totalDocs, float64(totalDocLen) / float64(totalDocs)
}

func openSegment(segmentsDir, segID string) (*SegmentHandle, error) {
	segDir := filepath.Join(segmentsDir, segID)
	meta, err := segment.ReadSegmentMeta(filepath.Join(segDir, "meta.json"))
	if err != nil {
		return nil, wrapCorruption(err)
	}
	dict, err := segment.ReadDictFile(filepath.Join(segDir, "dict.bin"))
	if err != nil {
		return nil, wrapCorruption(err)
	}
	postings, err := segment.OpenPostingsFile(filepath.Join(segDir, "postings.bin"))
	if err != nil {
		return nil, wrapCorruption(err)
	}
	docstats, err := segment.ReadDocStatsFile(filepath.Join(segDir, "docstats.bin"))
	if err != nil {
		_ = postings.Close()
		return nil, wrapCorruption(err)
	}
	var fieldsKV *segment.FieldsKVTable
	if _, err := os.Stat(filepath.Join(segDir, "fields_kv.bin")); err == nil {
		fieldsKV, err = segment.ReadFieldsKVFile(filepath.Join(segDir, "fields_kv.bin"))
		if err != nil {
			_ = postings.Close()
			return nil, wrapCorruption(err)
		}
	}
	var fieldsNum *segment.FieldsNumTable
	if _, err := os.Stat(filepath.Join(segDir, "fields_num.bin")); err == nil {
		fieldsNum, err = segment.ReadFieldsNumFile(filepath.Join(segDir, "fields_num.bin"))
		if err != nil {
			_ = postings.Close()
			return nil, wrapCorruption(err)
		}
	}
	var stored *segment.StoredReader
	if _, err := os.Stat(filepath.Join(segDir, "stored.bin")); err == nil {
		stored, err = segment.ReadStoredFile(filepath.Join(segDir, "stored.bin"))
		if err != nil {
			_ = postings.Close()
			return nil, wrapCorruption(err)
		}
	}

	if segID != meta.SegmentID {
		_ = postings.Close()
		return nil, wrapCorruption(fmt.Errorf("segment ID mismatch: %s vs %s", segID, meta.SegmentID))
	}
	return &SegmentHandle{
		ID:       segID,
		Dir:      segDir,
		Meta:     meta,
		Dict:     dict,
		Postings: postings,
		DocStats: docstats,
		FieldsKV: fieldsKV,
		FieldsNum: fieldsNum,
		Stored:   stored,
	}, nil
}
