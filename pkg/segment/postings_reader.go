package segment

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"io"
	"os"

	"github.com/minisearchdb/minisearchdb/pkg/postings"
)

// PostingsFile provides access to postings.bin data.
type PostingsFile struct {
	r io.ReaderAt
	c io.Closer
}

// OpenPostingsFile opens postings.bin at path and validates its header.
func OpenPostingsFile(path string) (*PostingsFile, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}

	if err := validatePostingsHeader(f); err != nil {
		_ = f.Close()
		return nil, err
	}

	return &PostingsFile{r: f, c: f}, nil
}

// ReadPostingsList reads and decodes the postings list for the dict entry.
func (pf *PostingsFile) ReadPostingsList(entry DictEntry) ([]Posting, error) {
	if entry.PostingsLen == 0 {
		return []Posting{}, nil
	}
	buf := make([]byte, entry.PostingsLen)
	if _, err := pf.r.ReadAt(buf, int64(entry.PostingsOffset)); err != nil {
		return nil, fmt.Errorf("read postings list: %w", err)
	}
	return decodePostingsList(buf)
}

// Close closes the underlying file if present.
func (pf *PostingsFile) Close() error {
	if pf.c != nil {
		return pf.c.Close()
	}
	return nil
}

// ReadPostingsList reads a postings list from r for the dict entry.
func ReadPostingsList(r io.ReaderAt, entry DictEntry) ([]Posting, error) {
	if err := validatePostingsHeader(r); err != nil {
		return nil, err
	}
	pf := PostingsFile{r: r}
	return pf.ReadPostingsList(entry)
}

func validatePostingsHeader(r io.ReaderAt) error {
	header := make([]byte, 8+4+4+8)
	if _, err := r.ReadAt(header, 0); err != nil {
		return fmt.Errorf("read postings header: %w", err)
	}
	if string(header[:8]) != postingsMagic {
		return fmt.Errorf("postings magic mismatch: %q", string(header[:8]))
	}
	version := binary.LittleEndian.Uint32(header[8:12])
	if version != postingsVersion {
		return fmt.Errorf("unsupported postings version: %d", version)
	}
	return nil
}

func decodePostingsList(data []byte) ([]Posting, error) {
	if len(data) < 4 {
		return nil, fmt.Errorf("postings list too short: %d bytes", len(data))
	}
	reader := bytes.NewReader(data)
	var count uint32
	if err := binary.Read(reader, binary.LittleEndian, &count); err != nil {
		return nil, fmt.Errorf("read postings count: %w", err)
	}

	postingsList := make([]Posting, 0, count)
	var prevDocID uint64
	for i := uint32(0); i < count; i++ {
		delta, err := postings.DecodeUvarint(reader)
		if err != nil {
			return nil, fmt.Errorf("read docID delta: %w", err)
		}
		tf, err := postings.DecodeUvarint(reader)
		if err != nil {
			return nil, fmt.Errorf("read tf: %w", err)
		}
		docID := delta
		if i > 0 {
			docID = prevDocID + delta
		}
		postingsList = append(postingsList, Posting{
			DocID: docID,
			TF:    uint32(tf),
		})
		prevDocID = docID
	}
	return postingsList, nil
}
