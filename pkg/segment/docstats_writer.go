package segment

import (
	"bufio"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"os"
)

const (
	docstatsMagic   = "MSDBSTAT"
	docstatsVersion = uint32(1)
	docstatsFlags   = uint32(0)
)

// DocStatsEntry stores docID and document length for docstats.bin.
type DocStatsEntry struct {
	DocID  uint64
	DocLen uint32
}

// WriteDocStats writes docstats.bin payload to the provided writer.
func WriteDocStats(w io.Writer, entries []DocStatsEntry) error {
	if len(docstatsMagic) != 8 {
		return errors.New("docstats magic must be 8 bytes")
	}
	if len(entries) > int(^uint32(0)) {
		return fmt.Errorf("too many docstats entries: %d", len(entries))
	}

	bw := bufio.NewWriter(w)
	if _, err := bw.WriteString(docstatsMagic); err != nil {
		return err
	}
	if err := binary.Write(bw, binary.LittleEndian, docstatsVersion); err != nil {
		return err
	}
	if err := binary.Write(bw, binary.LittleEndian, docstatsFlags); err != nil {
		return err
	}
	if err := binary.Write(bw, binary.LittleEndian, uint32(len(entries))); err != nil {
		return err
	}
	var reserved uint32
	if err := binary.Write(bw, binary.LittleEndian, reserved); err != nil {
		return err
	}

	for _, entry := range entries {
		if err := binary.Write(bw, binary.LittleEndian, entry.DocID); err != nil {
			return err
		}
		if err := binary.Write(bw, binary.LittleEndian, entry.DocLen); err != nil {
			return err
		}
		if err := binary.Write(bw, binary.LittleEndian, reserved); err != nil {
			return err
		}
	}

	return bw.Flush()
}

// WriteDocStatsFile creates docstats.bin at path and writes entries.
func WriteDocStatsFile(path string, entries []DocStatsEntry) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer func() {
		_ = f.Close()
	}()

	if err := WriteDocStats(f, entries); err != nil {
		return err
	}
	return f.Close()
}
