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
)

const (
	dictMagic   = "MSDBDICT"
	dictVersion = uint32(1)
	dictFlags   = uint32(0)
)

// DictEntry describes one term entry for dict.bin.
type DictEntry struct {
	Term           string
	PostingsOffset uint64
	PostingsLen    uint32
	DF             uint32
}

// WriteDict writes a dict.bin payload to the provided writer.
func WriteDict(w io.Writer, entries []DictEntry) error {
	if len(dictMagic) != 8 {
		return errors.New("dict magic must be 8 bytes")
	}

	sorted := make([]DictEntry, len(entries))
	copy(sorted, entries)
	sort.Slice(sorted, func(i, j int) bool {
		return bytes.Compare([]byte(sorted[i].Term), []byte(sorted[j].Term)) < 0
	})

	for i := 1; i < len(sorted); i++ {
		if sorted[i-1].Term == sorted[i].Term {
			return fmt.Errorf("duplicate term %q in dict entries", sorted[i].Term)
		}
	}

	bw := bufio.NewWriter(w)
	if _, err := bw.WriteString(dictMagic); err != nil {
		return err
	}
	if err := binary.Write(bw, binary.LittleEndian, dictVersion); err != nil {
		return err
	}
	if err := binary.Write(bw, binary.LittleEndian, dictFlags); err != nil {
		return err
	}
	termCount := uint32(len(sorted))
	if err := binary.Write(bw, binary.LittleEndian, termCount); err != nil {
		return err
	}
	var reserved uint32
	if err := binary.Write(bw, binary.LittleEndian, reserved); err != nil {
		return err
	}

	for _, entry := range sorted {
		termBytes := []byte(entry.Term)
		if len(termBytes) > int(^uint16(0)) {
			return fmt.Errorf("term %q too long: %d bytes", entry.Term, len(termBytes))
		}
		if err := binary.Write(bw, binary.LittleEndian, uint16(len(termBytes))); err != nil {
			return err
		}
		if _, err := bw.Write(termBytes); err != nil {
			return err
		}
		if err := binary.Write(bw, binary.LittleEndian, entry.PostingsOffset); err != nil {
			return err
		}
		if err := binary.Write(bw, binary.LittleEndian, entry.PostingsLen); err != nil {
			return err
		}
		if err := binary.Write(bw, binary.LittleEndian, entry.DF); err != nil {
			return err
		}
	}

	return bw.Flush()
}

// WriteDictFile creates dict.bin at path and writes sorted entries.
func WriteDictFile(path string, entries []DictEntry) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer func() {
		_ = f.Close()
	}()

	if err := WriteDict(f, entries); err != nil {
		return err
	}
	return f.Close()
}
