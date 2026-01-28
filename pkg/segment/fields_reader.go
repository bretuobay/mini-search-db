package segment

import (
	"bufio"
	"encoding/binary"
	"fmt"
	"io"
	"os"
)

// FieldsKVTable holds keyword field rows for a segment.
type FieldsKVTable struct {
	Rows []FieldsKVRow
}

// ReadFieldsKV reads fields_kv.bin payload from r.
func ReadFieldsKV(r io.Reader) (*FieldsKVTable, error) {
	br := bufio.NewReader(r)

	magic := make([]byte, 8)
	if _, err := io.ReadFull(br, magic); err != nil {
		return nil, fmt.Errorf("read fields_kv magic: %w", err)
	}
	if string(magic) != fieldsKVMagic {
		return nil, fmt.Errorf("fields_kv magic mismatch: %q", string(magic))
	}

	var version uint32
	if err := binary.Read(br, binary.LittleEndian, &version); err != nil {
		return nil, fmt.Errorf("read fields_kv version: %w", err)
	}
	if version != fieldsKVVersion {
		return nil, fmt.Errorf("unsupported fields_kv version: %d", version)
	}

	var flags uint32
	if err := binary.Read(br, binary.LittleEndian, &flags); err != nil {
		return nil, fmt.Errorf("read fields_kv flags: %w", err)
	}
	var docCount uint32
	if err := binary.Read(br, binary.LittleEndian, &docCount); err != nil {
		return nil, fmt.Errorf("read fields_kv doc count: %w", err)
	}
	var reserved uint32
	if err := binary.Read(br, binary.LittleEndian, &reserved); err != nil {
		return nil, fmt.Errorf("read fields_kv reserved: %w", err)
	}

	rows := make([]FieldsKVRow, 0, docCount)
	for i := uint32(0); i < docCount; i++ {
		var fieldCount uint16
		if err := binary.Read(br, binary.LittleEndian, &fieldCount); err != nil {
			return nil, fmt.Errorf("read fields_kv field count: %w", err)
		}
		var reserved16 uint16
		if err := binary.Read(br, binary.LittleEndian, &reserved16); err != nil {
			return nil, fmt.Errorf("read fields_kv row reserved: %w", err)
		}
		fields := make([]KVPair, 0, fieldCount)
		for j := uint16(0); j < fieldCount; j++ {
			var fieldID uint16
			if err := binary.Read(br, binary.LittleEndian, &fieldID); err != nil {
				return nil, fmt.Errorf("read fields_kv field id: %w", err)
			}
			if err := binary.Read(br, binary.LittleEndian, &reserved16); err != nil {
				return nil, fmt.Errorf("read fields_kv entry reserved: %w", err)
			}
			var valueID uint32
			if err := binary.Read(br, binary.LittleEndian, &valueID); err != nil {
				return nil, fmt.Errorf("read fields_kv value id: %w", err)
			}
			fields = append(fields, KVPair{
				FieldID: fieldID,
				ValueID: valueID,
			})
		}

		rows = append(rows, FieldsKVRow{Fields: fields})
	}

	return &FieldsKVTable{Rows: rows}, nil
}

// ReadFieldsKVFile opens fields_kv.bin at path and reads it.
func ReadFieldsKVFile(path string) (*FieldsKVTable, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer func() {
		_ = f.Close()
	}()

	table, err := ReadFieldsKV(f)
	if err != nil {
		return nil, err
	}
	if err := f.Close(); err != nil {
		return nil, err
	}
	return table, nil
}

// FieldsNumTable holds numeric field descriptors and rows.
type FieldsNumTable struct {
	Descriptors []NumFieldDescriptor
	Rows        []FieldsNumRow
}

// ReadFieldsNum reads fields_num.bin payload from r.
func ReadFieldsNum(r io.Reader) (*FieldsNumTable, error) {
	br := bufio.NewReader(r)

	magic := make([]byte, 8)
	if _, err := io.ReadFull(br, magic); err != nil {
		return nil, fmt.Errorf("read fields_num magic: %w", err)
	}
	if string(magic) != fieldsNumMagic {
		return nil, fmt.Errorf("fields_num magic mismatch: %q", string(magic))
	}

	var version uint32
	if err := binary.Read(br, binary.LittleEndian, &version); err != nil {
		return nil, fmt.Errorf("read fields_num version: %w", err)
	}
	if version != fieldsNumVersion {
		return nil, fmt.Errorf("unsupported fields_num version: %d", version)
	}

	var flags uint32
	if err := binary.Read(br, binary.LittleEndian, &flags); err != nil {
		return nil, fmt.Errorf("read fields_num flags: %w", err)
	}
	var docCount uint32
	if err := binary.Read(br, binary.LittleEndian, &docCount); err != nil {
		return nil, fmt.Errorf("read fields_num doc count: %w", err)
	}
	var numFieldCount uint32
	if err := binary.Read(br, binary.LittleEndian, &numFieldCount); err != nil {
		return nil, fmt.Errorf("read fields_num field count: %w", err)
	}

	descriptors := make([]NumFieldDescriptor, 0, numFieldCount)
	var reserved uint32
	for i := uint32(0); i < numFieldCount; i++ {
		var fieldID uint16
		if err := binary.Read(br, binary.LittleEndian, &fieldID); err != nil {
			return nil, fmt.Errorf("read fields_num descriptor field id: %w", err)
		}
		var fieldType uint16
		if err := binary.Read(br, binary.LittleEndian, &fieldType); err != nil {
			return nil, fmt.Errorf("read fields_num descriptor type: %w", err)
		}
		if err := binary.Read(br, binary.LittleEndian, &reserved); err != nil {
			return nil, fmt.Errorf("read fields_num descriptor reserved: %w", err)
		}
		descriptors = append(descriptors, NumFieldDescriptor{
			FieldID:   fieldID,
			FieldType: NumFieldType(fieldType),
		})
	}

	rows := make([]FieldsNumRow, 0, docCount)
	for i := uint32(0); i < docCount; i++ {
		values := make([]NumFieldValue, 0, len(descriptors))
		for _, desc := range descriptors {
			switch desc.FieldType {
			case NumFieldInt64:
				var v int64
				if err := binary.Read(br, binary.LittleEndian, &v); err != nil {
					return nil, fmt.Errorf("read fields_num int64: %w", err)
				}
				values = append(values, NumFieldValue{
					Type:  NumFieldInt64,
					Int64: v,
				})
			case NumFieldFloat64:
				var v float64
				if err := binary.Read(br, binary.LittleEndian, &v); err != nil {
					return nil, fmt.Errorf("read fields_num float64: %w", err)
				}
				values = append(values, NumFieldValue{
					Type:    NumFieldFloat64,
					Float64: v,
				})
			default:
				return nil, fmt.Errorf("unknown numeric field type %d", desc.FieldType)
			}
		}
		rows = append(rows, FieldsNumRow{Values: values})
	}

	return &FieldsNumTable{
		Descriptors: descriptors,
		Rows:        rows,
	}, nil
}

// ReadFieldsNumFile opens fields_num.bin at path and reads it.
func ReadFieldsNumFile(path string) (*FieldsNumTable, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer func() {
		_ = f.Close()
	}()

	table, err := ReadFieldsNum(f)
	if err != nil {
		return nil, err
	}
	if err := f.Close(); err != nil {
		return nil, err
	}
	return table, nil
}
