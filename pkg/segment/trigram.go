package segment

import (
	"bufio"
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"os"
	"sort"

	"github.com/minisearchdb/minisearchdb/pkg/postings"
)

const (
	trigramMagic   = "MSDBTRIG"
	trigramVersion = uint32(1)
	trigramFlags   = uint32(0)
)

// TrigramEntry stores trigram posting metadata.
type TrigramEntry struct {
	Trigram       [3]byte
	PostingsOffset uint64
	PostingsLen    uint32
	TermDF         uint32
}

// TrigramIndex stores entries and a lookup map.
type TrigramIndex struct {
	Entries []TrigramEntry
	Index   map[[3]byte]TrigramEntry
}

// WriteTrigramIndex writes trigrams.bin to the writer. Offsets are relative to the postings region.
func WriteTrigramIndex(w io.Writer, postingsByTrigram map[[3]byte][]uint32) error {
	if len(trigramMagic) != 8 {
		return errors.New("trigram magic must be 8 bytes")
	}

	trigrams := make([][3]byte, 0, len(postingsByTrigram))
	for trigram := range postingsByTrigram {
		trigrams = append(trigrams, trigram)
	}
	sort.Slice(trigrams, func(i, j int) bool {
		return bytes.Compare(trigrams[i][:], trigrams[j][:]) < 0
	})

	bw := bufio.NewWriter(w)
	if _, err := bw.WriteString(trigramMagic); err != nil {
		return err
	}
	if err := binary.Write(bw, binary.LittleEndian, trigramVersion); err != nil {
		return err
	}
	if err := binary.Write(bw, binary.LittleEndian, trigramFlags); err != nil {
		return err
	}
	trigramCount := uint32(len(trigrams))
	if err := binary.Write(bw, binary.LittleEndian, trigramCount); err != nil {
		return err
	}
	var reserved uint32
	if err := binary.Write(bw, binary.LittleEndian, reserved); err != nil {
		return err
	}

	type entryMeta struct {
		trigram [3]byte
		offset  uint64
		length  uint32
		df      uint32
		blob    []byte
	}
	metas := make([]entryMeta, 0, len(trigrams))
	var postingsOffset uint64

	for _, trigram := range trigrams {
		termIDs := postingsByTrigram[trigram]
		if len(termIDs) > int(^uint32(0)) {
			return fmt.Errorf("too many termIDs for trigram %q", string(trigram[:]))
		}
		sort.Slice(termIDs, func(i, j int) bool { return termIDs[i] < termIDs[j] })

		var buf bytes.Buffer
		if err := binary.Write(&buf, binary.LittleEndian, uint32(len(termIDs))); err != nil {
			return err
		}
		var prev uint32
		for i, termID := range termIDs {
			delta := termID
			if i > 0 {
				if termID <= prev {
					return fmt.Errorf("termIDs not strictly increasing for trigram %q", string(trigram[:]))
				}
				delta = termID - prev
			}
			if err := postings.EncodeUvarint(&buf, uint64(delta)); err != nil {
				return err
			}
			prev = termID
		}

		blob := buf.Bytes()
		metas = append(metas, entryMeta{
			trigram: trigram,
			offset:  postingsOffset,
			length:  uint32(len(blob)),
			df:      uint32(len(termIDs)),
			blob:    blob,
		})
		postingsOffset += uint64(len(blob))
	}

	for _, meta := range metas {
		if _, err := bw.Write(meta.trigram[:]); err != nil {
			return err
		}
		if err := bw.WriteByte(0); err != nil {
			return err
		}
		if err := binary.Write(bw, binary.LittleEndian, meta.offset); err != nil {
			return err
		}
		if err := binary.Write(bw, binary.LittleEndian, meta.length); err != nil {
			return err
		}
		if err := binary.Write(bw, binary.LittleEndian, meta.df); err != nil {
			return err
		}
	}

	for _, meta := range metas {
		if _, err := bw.Write(meta.blob); err != nil {
			return err
		}
	}

	return bw.Flush()
}

// WriteTrigramIndexFile creates trigrams.bin at path and writes postings.
func WriteTrigramIndexFile(path string, postingsByTrigram map[[3]byte][]uint32) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer func() {
		_ = f.Close()
	}()
	if err := WriteTrigramIndex(f, postingsByTrigram); err != nil {
		return err
	}
	return f.Close()
}

// ReadTrigramIndex reads trigrams.bin from r.
func ReadTrigramIndex(r io.ReaderAt) (*TrigramIndex, error) {
	header := make([]byte, 8+4+4+4+4)
	if _, err := r.ReadAt(header, 0); err != nil {
		return nil, err
	}
	if string(header[:8]) != trigramMagic {
		return nil, fmt.Errorf("trigram magic mismatch: %q", string(header[:8]))
	}
	version := binary.LittleEndian.Uint32(header[8:12])
	if version != trigramVersion {
		return nil, fmt.Errorf("unsupported trigram version: %d", version)
	}
	trigramCount := binary.LittleEndian.Uint32(header[16:20])

	entries := make([]TrigramEntry, 0, trigramCount)
	index := make(map[[3]byte]TrigramEntry, trigramCount)

	entrySize := int64(3 + 1 + 8 + 4 + 4)
	dictOffset := int64(len(header))
	postingsOffset := dictOffset + entrySize*int64(trigramCount)

	for i := uint32(0); i < trigramCount; i++ {
		buf := make([]byte, entrySize)
		if _, err := r.ReadAt(buf, dictOffset+int64(i)*entrySize); err != nil {
			return nil, err
		}
		var trigram [3]byte
		copy(trigram[:], buf[:3])
		offset := binary.LittleEndian.Uint64(buf[4:12])
		length := binary.LittleEndian.Uint32(buf[12:16])
		df := binary.LittleEndian.Uint32(buf[16:20])
		entry := TrigramEntry{
			Trigram:       trigram,
			PostingsOffset: uint64(postingsOffset) + offset,
			PostingsLen:    length,
			TermDF:         df,
		}
		entries = append(entries, entry)
		index[trigram] = entry
	}

	return &TrigramIndex{
		Entries: entries,
		Index:   index,
	}, nil
}

// ReadTrigramPostings reads the term ID list for a trigram entry.
func ReadTrigramPostings(r io.ReaderAt, entry TrigramEntry) ([]uint32, error) {
	if entry.PostingsLen == 0 {
		return []uint32{}, nil
	}
	buf := make([]byte, entry.PostingsLen)
	if _, err := r.ReadAt(buf, int64(entry.PostingsOffset)); err != nil {
		return nil, err
	}
	reader := bytes.NewReader(buf)
	var count uint32
	if err := binary.Read(reader, binary.LittleEndian, &count); err != nil {
		return nil, err
	}
	out := make([]uint32, 0, count)
	var prev uint32
	for i := uint32(0); i < count; i++ {
		delta, err := postings.DecodeUvarint(reader)
		if err != nil {
			return nil, err
		}
		id := uint32(delta)
		if i > 0 {
			id = prev + uint32(delta)
		}
		out = append(out, id)
		prev = id
	}
	return out, nil
}
