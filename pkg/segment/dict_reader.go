package segment

import (
	"bufio"
	"encoding/binary"
	"fmt"
	"io"
	"os"
)

// Dictionary holds parsed dict.bin entries and a lookup map.
type Dictionary struct {
	Entries []DictEntry
	Index   map[string]DictEntry
}

// ReadDict reads dict.bin payload from r and returns a Dictionary.
func ReadDict(r io.Reader) (*Dictionary, error) {
	br := bufio.NewReader(r)

	magic := make([]byte, 8)
	if _, err := io.ReadFull(br, magic); err != nil {
		return nil, fmt.Errorf("read dict magic: %w", err)
	}
	if string(magic) != dictMagic {
		return nil, fmt.Errorf("dict magic mismatch: %q", string(magic))
	}

	var version uint32
	if err := binary.Read(br, binary.LittleEndian, &version); err != nil {
		return nil, fmt.Errorf("read dict version: %w", err)
	}
	if version != dictVersion {
		return nil, fmt.Errorf("unsupported dict version: %d", version)
	}

	var flags uint32
	if err := binary.Read(br, binary.LittleEndian, &flags); err != nil {
		return nil, fmt.Errorf("read dict flags: %w", err)
	}
	var termCount uint32
	if err := binary.Read(br, binary.LittleEndian, &termCount); err != nil {
		return nil, fmt.Errorf("read dict term count: %w", err)
	}
	var reserved uint32
	if err := binary.Read(br, binary.LittleEndian, &reserved); err != nil {
		return nil, fmt.Errorf("read dict reserved: %w", err)
	}

	entries := make([]DictEntry, 0, termCount)
	index := make(map[string]DictEntry, termCount)

	for i := uint32(0); i < termCount; i++ {
		var termLen uint16
		if err := binary.Read(br, binary.LittleEndian, &termLen); err != nil {
			return nil, fmt.Errorf("read term length: %w", err)
		}
		termBytes := make([]byte, termLen)
		if _, err := io.ReadFull(br, termBytes); err != nil {
			return nil, fmt.Errorf("read term bytes: %w", err)
		}

		var offset uint64
		if err := binary.Read(br, binary.LittleEndian, &offset); err != nil {
			return nil, fmt.Errorf("read postings offset: %w", err)
		}
		var length uint32
		if err := binary.Read(br, binary.LittleEndian, &length); err != nil {
			return nil, fmt.Errorf("read postings length: %w", err)
		}
		var df uint32
		if err := binary.Read(br, binary.LittleEndian, &df); err != nil {
			return nil, fmt.Errorf("read df: %w", err)
		}

		term := string(termBytes)
		entry := DictEntry{
			Term:           term,
			PostingsOffset: offset,
			PostingsLen:    length,
			DF:             df,
		}
		entries = append(entries, entry)
		index[term] = entry
	}

	return &Dictionary{
		Entries: entries,
		Index:   index,
	}, nil
}

// ReadDictFile opens dict.bin at path and reads it.
func ReadDictFile(path string) (*Dictionary, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer func() {
		_ = f.Close()
	}()

	dict, err := ReadDict(f)
	if err != nil {
		return nil, err
	}
	if err := f.Close(); err != nil {
		return nil, err
	}
	return dict, nil
}
