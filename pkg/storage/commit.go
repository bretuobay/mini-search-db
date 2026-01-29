package storage

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

// CommitSegment atomically moves a prepared segment dir into place and updates the manifest.
func CommitSegment(tempSegmentDir, finalSegmentDir, manifestPath string, manifest *Manifest) error {
	if manifest == nil {
		return fmt.Errorf("manifest is nil")
	}

	if err := fsyncDirFiles(tempSegmentDir); err != nil {
		return cleanupCommitErr(fmt.Errorf("fsync temp segment files: %w", err), tempSegmentDir)
	}
	if err := fsyncDir(tempSegmentDir); err != nil {
		return cleanupCommitErr(fmt.Errorf("fsync temp segment dir: %w", err), tempSegmentDir)
	}

	if err := os.Rename(tempSegmentDir, finalSegmentDir); err != nil {
		return cleanupCommitErr(fmt.Errorf("rename segment dir: %w", err), tempSegmentDir)
	}
	if err := fsyncDir(filepath.Dir(finalSegmentDir)); err != nil {
		return cleanupCommitErr(fmt.Errorf("fsync segment parent dir: %w", err), "")
	}

	if err := writeManifestAtomic(manifestPath, manifest); err != nil {
		return cleanupCommitErr(err, "")
	}
	if err := fsyncDir(filepath.Dir(manifestPath)); err != nil {
		return cleanupCommitErr(fmt.Errorf("fsync manifest parent dir: %w", err), "")
	}

	return nil
}

func writeManifestAtomic(path string, manifest *Manifest) error {
	payload, err := json.MarshalIndent(manifest, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal manifest: %w", err)
	}
	payload = append(payload, '\n')

	tmpPath := path + ".tmp"
	f, err := os.OpenFile(tmpPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o644)
	if err != nil {
		return fmt.Errorf("open manifest tmp: %w", err)
	}
	if _, err := f.Write(payload); err != nil {
		_ = f.Close()
		return fmt.Errorf("write manifest tmp: %w", err)
	}
	if err := f.Sync(); err != nil {
		_ = f.Close()
		return fmt.Errorf("fsync manifest tmp: %w", err)
	}
	if err := f.Close(); err != nil {
		return fmt.Errorf("close manifest tmp: %w", err)
	}
	if err := os.Rename(tmpPath, path); err != nil {
		return fmt.Errorf("rename manifest tmp: %w", err)
	}
	return nil
}

func cleanupCommitErr(err error, tempDir string) error {
	if tempDir != "" {
		_ = os.RemoveAll(tempDir)
	}
	return err
}

func fsyncDirFiles(dir string) error {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return err
	}
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		if err := fsyncFile(filepath.Join(dir, entry.Name())); err != nil {
			return err
		}
	}
	return nil
}

func fsyncFile(path string) error {
	f, err := os.OpenFile(path, os.O_RDWR, 0)
	if err != nil {
		return err
	}
	if err := f.Sync(); err != nil {
		_ = f.Close()
		return err
	}
	return f.Close()
}

func fsyncDir(path string) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	if err := f.Sync(); err != nil {
		_ = f.Close()
		return err
	}
	return f.Close()
}
