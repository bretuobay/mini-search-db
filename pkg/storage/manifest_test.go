package storage

import (
	"os"
	"path/filepath"
	"testing"
)

func TestManifestSaveLoad(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "manifest.json")

	manifest := &Manifest{
		Version:          1,
		Segments:         []string{"seg_000001", "seg_000002"},
		NextSegmentID:    3,
		DocCountLive:     42,
		AvgDocLen:        12.5,
		CommitGeneration: 7,
	}

	if err := manifest.Save(path); err != nil {
		t.Fatalf("Save error: %v", err)
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("expected manifest file: %v", err)
	}

	loaded, err := LoadManifest(path)
	if err != nil {
		t.Fatalf("Load error: %v", err)
	}

	if loaded.Version != manifest.Version ||
		loaded.NextSegmentID != manifest.NextSegmentID ||
		loaded.DocCountLive != manifest.DocCountLive ||
		loaded.AvgDocLen != manifest.AvgDocLen ||
		loaded.CommitGeneration != manifest.CommitGeneration {
		t.Fatalf("manifest mismatch: %+v vs %+v", loaded, manifest)
	}
	if len(loaded.Segments) != len(manifest.Segments) {
		t.Fatalf("segments length mismatch: %d vs %d", len(loaded.Segments), len(manifest.Segments))
	}
	for i := range loaded.Segments {
		if loaded.Segments[i] != manifest.Segments[i] {
			t.Fatalf("segment mismatch at %d: %s vs %s", i, loaded.Segments[i], manifest.Segments[i])
		}
	}
}
