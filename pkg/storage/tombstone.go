package storage

import (
	"bufio"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"os"
)

// TombstoneLog tracks deleted docIDs and persists them to a log file.
type TombstoneLog struct {
	path    string
	deleted map[uint64]struct{}
}

// NewTombstoneLog loads a tombstone log from path or creates a new one.
func NewTombstoneLog(path string) (*TombstoneLog, error) {
	log := &TombstoneLog{
		path:    path,
		deleted: make(map[uint64]struct{}),
	}
	if err := log.load(); err != nil {
		return nil, err
	}
	return log, nil
}

// Delete records a docID tombstone in memory.
func (t *TombstoneLog) Delete(docID uint64) {
	t.deleted[docID] = struct{}{}
}

// Undelete removes a docID from the tombstone set.
func (t *TombstoneLog) Undelete(docID uint64) {
	delete(t.deleted, docID)
}

// Deleted returns whether docID is marked deleted.
func (t *TombstoneLog) Deleted(docID uint64) bool {
	_, ok := t.deleted[docID]
	return ok
}

// Persist appends tombstones to disk.
func (t *TombstoneLog) Persist() error {
	if len(t.deleted) == 0 {
		return nil
	}
	f, err := os.OpenFile(t.path, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o644)
	if err != nil {
		return err
	}
	defer func() {
		_ = f.Close()
	}()

	bw := bufio.NewWriter(f)
	for docID := range t.deleted {
		if err := binary.Write(bw, binary.LittleEndian, docID); err != nil {
			return err
		}
	}
	if err := bw.Flush(); err != nil {
		return err
	}
	return f.Sync()
}

func (t *TombstoneLog) load() error {
	f, err := os.Open(t.path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	defer func() {
		_ = f.Close()
	}()

	reader := bufio.NewReader(f)
	for {
		var docID uint64
		if err := binary.Read(reader, binary.LittleEndian, &docID); err != nil {
			if errors.Is(err, io.EOF) {
				break
			}
			return fmt.Errorf("read tombstone: %w", err)
		}
		t.deleted[docID] = struct{}{}
	}
	return nil
}
