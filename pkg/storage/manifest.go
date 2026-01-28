package storage

import (
	"encoding/json"
	"errors"
	"os"
)

// Manifest tracks active segments and global stats.
type Manifest struct {
	Version         int      `json:"version"`
	Segments        []string `json:"segments"`
	NextSegmentID   int      `json:"next_segment_id"`
	DocCountLive    uint64   `json:"doc_count_live"`
	AvgDocLen       float64  `json:"avg_doc_len"`
	CommitGeneration uint64  `json:"commit_generation"`
}

// LoadManifest loads the manifest from path.
func LoadManifest(path string) (*Manifest, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var m Manifest
	if err := json.Unmarshal(data, &m); err != nil {
		return nil, err
	}
	return &m, nil
}

// Save writes the manifest JSON to path.
func (m *Manifest) Save(path string) error {
	if m == nil {
		return errors.New("manifest is nil")
	}
	data, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	return os.WriteFile(path, data, 0o644)
}
