package segment

import (
	"encoding/json"
	"os"
)

// SegmentMeta stores metadata for a segment.
type SegmentMeta struct {
	SegmentID     string        `json:"segment_id"`
	CreatedAt     string        `json:"created_at"`
	DocCountTotal uint64        `json:"doc_count_total"`
	DocCountLive  uint64        `json:"doc_count_live"`
	FieldConfigs  []FieldConfig `json:"field_configs,omitempty"`
	Stats         SegmentStats  `json:"stats"`
}

// FieldConfig describes a field in the segment metadata.
type FieldConfig struct {
	Name  string  `json:"name"`
	Boost float64 `json:"boost"`
}

// SegmentStats captures aggregate stats for a segment.
type SegmentStats struct {
	TotalDocLen uint64 `json:"total_doc_len"`
}

// WriteSegmentMeta writes meta.json for a segment.
func WriteSegmentMeta(path string, meta SegmentMeta) error {
	payload, err := json.MarshalIndent(meta, "", "  ")
	if err != nil {
		return err
	}
	payload = append(payload, '\n')
	return os.WriteFile(path, payload, 0o644)
}

// ReadSegmentMeta loads meta.json for a segment.
func ReadSegmentMeta(path string) (*SegmentMeta, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var meta SegmentMeta
	if err := json.Unmarshal(data, &meta); err != nil {
		return nil, err
	}
	return &meta, nil
}
