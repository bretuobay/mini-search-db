package db

import (
	"fmt"
	"os"
	"path/filepath"
	"sync"

	"github.com/minisearchdb/minisearchdb/pkg/analyze"
	"github.com/minisearchdb/minisearchdb/pkg/index"
	"github.com/minisearchdb/minisearchdb/pkg/segment"
	"github.com/minisearchdb/minisearchdb/pkg/storage"
)

// Index provides the public API for MiniSearchDB.
type Index struct {
	root      string
	segmentsDir string
	manifestPath string
	segments  []*SegmentHandle
	manifest  *storage.Manifest
	tombstone *storage.TombstoneLog
	mem       *index.MemIndex
	memCfg    index.MemIndexConfig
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
	if err := os.MkdirAll(rootDir, 0o755); err != nil {
		return nil, err
	}
	segmentsDir := filepath.Join(rootDir, "segments")
	if err := os.MkdirAll(segmentsDir, 0o755); err != nil {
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
				return nil, err
			}
		} else {
			return nil, err
		}
	}

	tombstone, err := storage.NewTombstoneLog(filepath.Join(rootDir, "tombstones.log"))
	if err != nil {
		return nil, err
	}

	handles := make([]*SegmentHandle, 0, len(manifest.Segments))
	for _, segID := range manifest.Segments {
		handle, err := openSegment(segmentsDir, segID)
		if err != nil {
			return nil, err
		}
		handles = append(handles, handle)
	}

	memCfg := index.MemIndexConfig{
		Analyzer:    cfg.Analyzer,
		FieldBoosts: cfg.FieldBoosts,
	}
	mem := index.NewMemIndex(memCfg)
	flushThreshold := cfg.MemFlushThreshold

	return &Index{
		root:           rootDir,
		segmentsDir:    segmentsDir,
		manifestPath:   manifestPath,
		segments:       handles,
		manifest:       manifest,
		tombstone:      tombstone,
		mem:            mem,
		memCfg:         memCfg,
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
	}
	idx.segments = nil
	return firstErr
}

// AddDocument adds a document to the in-memory index and flushes if needed.
func (idx *Index) AddDocument(docID uint64, textFields map[string]string) error {
	if idx == nil {
		return fmt.Errorf("index is nil")
	}
	idx.mu.Lock()
	defer idx.mu.Unlock()

	idx.tombstone.Undelete(docID)
	if err := idx.mem.AddDocument(docID, textFields); err != nil {
		return err
	}
	return idx.maybeFlush()
}

// Delete marks a document as deleted in the tombstone log.
func (idx *Index) Delete(docID uint64) error {
	if idx == nil {
		return fmt.Errorf("index is nil")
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

func (idx *Index) maybeFlush() error {
	if idx.flushThreshold <= 0 || int(idx.mem.DocCount()) < idx.flushThreshold {
		return nil
	}
	return idx.flushMemIndex()
}

func (idx *Index) flushMemIndex() error {
	if idx.mem.DocCount() == 0 {
		return nil
	}

	segID := fmt.Sprintf("seg_%06d", idx.manifest.NextSegmentID)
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

	totalDocLen := uint64(idx.manifest.AvgDocLen * float64(idx.manifest.DocCountLive))
	totalDocLen += meta.Stats.TotalDocLen
	idx.manifest.DocCountLive += meta.DocCountLive
	if idx.manifest.DocCountLive > 0 {
		idx.manifest.AvgDocLen = float64(totalDocLen) / float64(idx.manifest.DocCountLive)
	}
	idx.manifest.Segments = append(idx.manifest.Segments, segID)
	idx.manifest.NextSegmentID++
	idx.manifest.CommitGeneration++

	if err := storage.CommitSegment(tmpDir, finalDir, idx.manifestPath, idx.manifest); err != nil {
		return err
	}

	handle, err := openSegment(idx.segmentsDir, segID)
	if err != nil {
		return err
	}
	idx.segments = append(idx.segments, handle)
	idx.mem = index.NewMemIndex(idx.memCfg)
	return nil
}

func openSegment(segmentsDir, segID string) (*SegmentHandle, error) {
	segDir := filepath.Join(segmentsDir, segID)
	meta, err := segment.ReadSegmentMeta(filepath.Join(segDir, "meta.json"))
	if err != nil {
		return nil, err
	}
	dict, err := segment.ReadDictFile(filepath.Join(segDir, "dict.bin"))
	if err != nil {
		return nil, err
	}
	postings, err := segment.OpenPostingsFile(filepath.Join(segDir, "postings.bin"))
	if err != nil {
		return nil, err
	}
	docstats, err := segment.ReadDocStatsFile(filepath.Join(segDir, "docstats.bin"))
	if err != nil {
		_ = postings.Close()
		return nil, err
	}
	if segID != meta.SegmentID {
		_ = postings.Close()
		return nil, fmt.Errorf("segment ID mismatch: %s vs %s", segID, meta.SegmentID)
	}
	return &SegmentHandle{
		ID:       segID,
		Dir:      segDir,
		Meta:     meta,
		Dict:     dict,
		Postings: postings,
		DocStats: docstats,
	}, nil
}
