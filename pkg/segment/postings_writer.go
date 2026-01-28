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
	postingsMagic   = "MSDBPOST"
	postingsVersion = uint32(1)
	postingsFlags   = uint32(0)
)

// Posting represents one document entry in a postings list.
type Posting struct {
	DocID uint64
	TF    uint32
}

// PostingsList groups postings for a term.
type PostingsList struct {
	Term     string
	Postings []Posting
}

// WritePostings writes postings.bin to w and returns DictEntries with offsets.
func WritePostings(w io.Writer, lists []PostingsList) ([]DictEntry, error) {
	if len(postingsMagic) != 8 {
		return nil, errors.New("postings magic must be 8 bytes")
	}

	bw := bufio.NewWriter(w)
	if _, err := bw.WriteString(postingsMagic); err != nil {
		return nil, err
	}
	if err := binary.Write(bw, binary.LittleEndian, postingsVersion); err != nil {
		return nil, err
	}
	if err := binary.Write(bw, binary.LittleEndian, postingsFlags); err != nil {
		return nil, err
	}
	var reserved uint64
	if err := binary.Write(bw, binary.LittleEndian, reserved); err != nil {
		return nil, err
	}

	const headerSize = 8 + 4 + 4 + 8
	var written uint64
	entries := make([]DictEntry, 0, len(lists))

	for _, list := range lists {
		if len(list.Postings) > int(^uint32(0)) {
			return nil, fmt.Errorf("too many postings for term %q: %d", list.Term, len(list.Postings))
		}

		var buf bytes.Buffer
		if err := binary.Write(&buf, binary.LittleEndian, uint32(len(list.Postings))); err != nil {
			return nil, err
		}

		var prevDocID uint64
		for i, p := range list.Postings {
			if i > 0 && p.DocID <= prevDocID {
				return nil, fmt.Errorf("postings for term %q not strictly increasing at docID %d", list.Term, p.DocID)
			}
			if p.TF == 0 {
				return nil, fmt.Errorf("term %q has zero TF for docID %d", list.Term, p.DocID)
			}
			delta := p.DocID
			if i > 0 {
				delta = p.DocID - prevDocID
			}
			if err := postings.EncodeUvarint(&buf, delta); err != nil {
				return nil, err
			}
			if err := postings.EncodeUvarint(&buf, uint64(p.TF)); err != nil {
				return nil, err
			}
			prevDocID = p.DocID
		}

		startOffset := uint64(headerSize) + written
		if _, err := bw.Write(buf.Bytes()); err != nil {
			return nil, err
		}
		written += uint64(buf.Len())

		entries = append(entries, DictEntry{
			Term:           list.Term,
			PostingsOffset: startOffset,
			PostingsLen:    uint32(buf.Len()),
			DF:             uint32(len(list.Postings)),
		})
	}

	if err := bw.Flush(); err != nil {
		return nil, err
	}
	return entries, nil
}

// WritePostingsFile creates postings.bin at path and writes lists.
func WritePostingsFile(path string, lists []PostingsList) ([]DictEntry, error) {
	f, err := os.Create(path)
	if err != nil {
		return nil, err
	}
	defer func() {
		_ = f.Close()
	}()

	entries, err := WritePostings(f, lists)
	if err != nil {
		return nil, err
	}
	if err := f.Close(); err != nil {
		return nil, err
	}
	return entries, nil
}
