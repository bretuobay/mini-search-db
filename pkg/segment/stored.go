package segment

import (
	"bufio"
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"os"

	"github.com/minisearchdb/minisearchdb/pkg/postings"
)

const (
	storedMagic   = "MSDBSTOR"
	storedVersion = uint32(1)
	storedFlags   = uint32(0)
)

// StoredRecord holds a stored payload for a document.
type StoredRecord struct {
	DocID   uint64
	Payload []byte
}

// WriteStored writes stored.bin payload to the writer.
func WriteStored(w io.Writer, records []StoredRecord) error {
	if len(storedMagic) != 8 {
		return errors.New("stored magic must be 8 bytes")
	}
	bw := bufio.NewWriter(w)
	if _, err := bw.WriteString(storedMagic); err != nil {
		return err
	}
	if err := binary.Write(bw, binary.LittleEndian, storedVersion); err != nil {
		return err
	}
	if err := binary.Write(bw, binary.LittleEndian, storedFlags); err != nil {
		return err
	}
	var reserved uint64
	if err := binary.Write(bw, binary.LittleEndian, reserved); err != nil {
		return err
	}

	for _, record := range records {
		if err := binary.Write(bw, binary.LittleEndian, record.DocID); err != nil {
			return err
		}
		if err := postings.EncodeUvarint(bw, uint64(len(record.Payload))); err != nil {
			return err
		}
		if _, err := bw.Write(record.Payload); err != nil {
			return err
		}
	}

	return bw.Flush()
}

// WriteStoredFile creates stored.bin at path and writes records.
func WriteStoredFile(path string, records []StoredRecord) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer func() {
		_ = f.Close()
	}()
	if err := WriteStored(f, records); err != nil {
		return err
	}
	return f.Close()
}

// StoredReader provides lookup for stored records by docID.
type StoredReader struct {
	r      io.ReaderAt
	c      io.Closer
	lookup map[uint64]storedLocation
}

type storedLocation struct {
	offset int64
	length uint64
}

// ReadStoredIndex builds a lookup map from a stored.bin reader.
func ReadStoredIndex(r io.ReaderAt) (*StoredReader, error) {
	header := make([]byte, 8+4+4+8)
	if _, err := r.ReadAt(header, 0); err != nil {
		return nil, err
	}
	if string(header[:8]) != storedMagic {
		return nil, fmt.Errorf("stored magic mismatch: %q", string(header[:8]))
	}
	version := binary.LittleEndian.Uint32(header[8:12])
	if version != storedVersion {
		return nil, fmt.Errorf("unsupported stored version: %d", version)
	}

	offset := int64(len(header))
	lookup := make(map[uint64]storedLocation)

	for {
		docIDBuf := make([]byte, 8)
		n, err := r.ReadAt(docIDBuf, offset)
		if err != nil {
			if errors.Is(err, io.EOF) && n == 0 {
				break
			}
			return nil, err
		}
		docID := binary.LittleEndian.Uint64(docIDBuf)
		offset += 8

		lenBuf := make([]byte, binary.MaxVarintLen64)
		if _, err := r.ReadAt(lenBuf, offset); err != nil && !errors.Is(err, io.EOF) {
			return nil, err
		}
		length, n := binary.Uvarint(lenBuf)
		if n <= 0 {
			return nil, fmt.Errorf("invalid varint length at offset %d", offset)
		}
		offset += int64(n)

		lookup[docID] = storedLocation{
			offset: offset,
			length: length,
		}
		offset += int64(length)
	}

	return &StoredReader{r: r, lookup: lookup}, nil
}

// ReadStoredFile opens stored.bin and builds a stored reader.
func ReadStoredFile(path string) (*StoredReader, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	reader, err := ReadStoredIndex(f)
	if err != nil {
		_ = f.Close()
		return nil, err
	}
	reader.r = f
	reader.c = f
	return reader, nil
}

// Get returns the stored payload for docID.
func (sr *StoredReader) Get(docID uint64) ([]byte, bool, error) {
	loc, ok := sr.lookup[docID]
	if !ok {
		return nil, false, nil
	}
	buf := make([]byte, loc.length)
	if _, err := sr.r.ReadAt(buf, loc.offset); err != nil {
		return nil, false, err
	}
	return bytes.Clone(buf), true, nil
}

// Close releases the underlying file if present.
func (sr *StoredReader) Close() error {
	if sr.c != nil {
		return sr.c.Close()
	}
	return nil
}
