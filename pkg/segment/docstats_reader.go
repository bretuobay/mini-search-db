package segment

import (
	"bufio"
	"encoding/binary"
	"fmt"
	"io"
	"os"
)

// DocStatsTable holds parsed docstats.bin entries.
type DocStatsTable struct {
	Entries []DocStatsEntry
}

// ReadDocStats reads docstats.bin payload from r.
func ReadDocStats(r io.Reader) (*DocStatsTable, error) {
	br := bufio.NewReader(r)

	magic := make([]byte, 8)
	if _, err := io.ReadFull(br, magic); err != nil {
		return nil, fmt.Errorf("read docstats magic: %w", err)
	}
	if string(magic) != docstatsMagic {
		return nil, fmt.Errorf("docstats magic mismatch: %q", string(magic))
	}

	var version uint32
	if err := binary.Read(br, binary.LittleEndian, &version); err != nil {
		return nil, fmt.Errorf("read docstats version: %w", err)
	}
	if version != docstatsVersion {
		return nil, fmt.Errorf("unsupported docstats version: %d", version)
	}

	var flags uint32
	if err := binary.Read(br, binary.LittleEndian, &flags); err != nil {
		return nil, fmt.Errorf("read docstats flags: %w", err)
	}
	var docCount uint32
	if err := binary.Read(br, binary.LittleEndian, &docCount); err != nil {
		return nil, fmt.Errorf("read docstats count: %w", err)
	}
	var reserved uint32
	if err := binary.Read(br, binary.LittleEndian, &reserved); err != nil {
		return nil, fmt.Errorf("read docstats reserved: %w", err)
	}

	entries := make([]DocStatsEntry, 0, docCount)
	for i := uint32(0); i < docCount; i++ {
		var docID uint64
		if err := binary.Read(br, binary.LittleEndian, &docID); err != nil {
			return nil, fmt.Errorf("read docID: %w", err)
		}
		var docLen uint32
		if err := binary.Read(br, binary.LittleEndian, &docLen); err != nil {
			return nil, fmt.Errorf("read docLen: %w", err)
		}
		if err := binary.Read(br, binary.LittleEndian, &reserved); err != nil {
			return nil, fmt.Errorf("read docstats entry reserved: %w", err)
		}

		entries = append(entries, DocStatsEntry{
			DocID:  docID,
			DocLen: docLen,
		})
	}

	return &DocStatsTable{Entries: entries}, nil
}

// ReadDocStatsFile opens docstats.bin at path and reads it.
func ReadDocStatsFile(path string) (*DocStatsTable, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer func() {
		_ = f.Close()
	}()

	table, err := ReadDocStats(f)
	if err != nil {
		return nil, err
	}
	if err := f.Close(); err != nil {
		return nil, err
	}
	return table, nil
}
