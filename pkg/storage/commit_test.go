package storage

import (
	"os"
	"path/filepath"
	"testing"
)

func TestCommitSegment(t *testing.T) {
	root := t.TempDir()
	tempSeg := filepath.Join(root, "seg_tmp")
	finalSeg := filepath.Join(root, "segments", "seg_000001")
	manifestPath := filepath.Join(root, "manifest.json")

	if err := os.MkdirAll(tempSeg, 0o755); err != nil {
		t.Fatalf("mkdir temp segment: %v", err)
	}
	if err := os.WriteFile(filepath.Join(tempSeg, "dummy.bin"), []byte("ok"), 0o644); err != nil {
		t.Fatalf("write temp file: %v", err)
	}
	if err := os.MkdirAll(filepath.Dir(finalSeg), 0o755); err != nil {
		t.Fatalf("mkdir final parent: %v", err)
	}

	manifest := &Manifest{
		Version:          1,
		Segments:         []string{"seg_000001"},
		NextSegmentID:    2,
		DocCountLive:     1,
		AvgDocLen:        3,
		CommitGeneration: 1,
	}

	if err := CommitSegment(tempSeg, finalSeg, manifestPath, manifest); err != nil {
		t.Fatalf("CommitSegment error: %v", err)
	}

	if _, err := os.Stat(tempSeg); !os.IsNotExist(err) {
		t.Fatalf("expected temp segment to be moved, stat err: %v", err)
	}
	if _, err := os.Stat(filepath.Join(finalSeg, "dummy.bin")); err != nil {
		t.Fatalf("expected final segment file to exist: %v", err)
	}
	if _, err := os.Stat(manifestPath); err != nil {
		t.Fatalf("expected manifest file to exist: %v", err)
	}

	loaded, err := LoadManifest(manifestPath)
	if err != nil {
		t.Fatalf("LoadManifest error: %v", err)
	}
	if loaded.CommitGeneration != manifest.CommitGeneration || loaded.NextSegmentID != manifest.NextSegmentID {
		t.Fatalf("loaded manifest mismatch: %+v vs %+v", loaded, manifest)
	}
}
