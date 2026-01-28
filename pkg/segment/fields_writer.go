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
	fieldsKVMagic   = "MSDBKVAL"
	fieldsKVVersion = uint32(1)
	fieldsKVFlags   = uint32(0)

	fieldsNumMagic   = "MSDBNUMF"
	fieldsNumVersion = uint32(1)
	fieldsNumFlags   = uint32(0)
)

// KVPair represents a keyword field/value pair.
type KVPair struct {
	FieldID uint16
	ValueID uint32
}

// FieldsKVRow holds keyword fields for one doc ordinal.
type FieldsKVRow struct {
	Fields []KVPair
}

// WriteFieldsKV writes fields_kv.bin payload to the provided writer.
func WriteFieldsKV(w io.Writer, rows []FieldsKVRow) error {
	if len(fieldsKVMagic) != 8 {
		return errors.New("fields_kv magic must be 8 bytes")
	}
	if len(rows) > int(^uint32(0)) {
		return fmt.Errorf("too many fields_kv rows: %d", len(rows))
	}

	bw := bufio.NewWriter(w)
	if _, err := bw.WriteString(fieldsKVMagic); err != nil {
		return err
	}
	if err := binary.Write(bw, binary.LittleEndian, fieldsKVVersion); err != nil {
		return err
	}
	if err := binary.Write(bw, binary.LittleEndian, fieldsKVFlags); err != nil {
		return err
	}
	if err := binary.Write(bw, binary.LittleEndian, uint32(len(rows))); err != nil {
		return err
	}
	var reserved uint32
	if err := binary.Write(bw, binary.LittleEndian, reserved); err != nil {
		return err
	}

	for _, row := range rows {
		if len(row.Fields) > int(^uint16(0)) {
			return fmt.Errorf("too many kv fields in row: %d", len(row.Fields))
		}
		if err := binary.Write(bw, binary.LittleEndian, uint16(len(row.Fields))); err != nil {
			return err
		}
		var reserved16 uint16
		if err := binary.Write(bw, binary.LittleEndian, reserved16); err != nil {
			return err
		}
		for _, field := range row.Fields {
			if err := binary.Write(bw, binary.LittleEndian, field.FieldID); err != nil {
				return err
			}
			if err := binary.Write(bw, binary.LittleEndian, reserved16); err != nil {
				return err
			}
			if err := binary.Write(bw, binary.LittleEndian, field.ValueID); err != nil {
				return err
			}
		}
	}

	return bw.Flush()
}

// WriteFieldsKVFile creates fields_kv.bin at path and writes rows.
func WriteFieldsKVFile(path string, rows []FieldsKVRow) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer func() {
		_ = f.Close()
	}()

	if err := WriteFieldsKV(f, rows); err != nil {
		return err
	}
	return f.Close()
}

// NumFieldType encodes the numeric field type.
type NumFieldType uint16

const (
	NumFieldInt64   NumFieldType = 1
	NumFieldFloat64 NumFieldType = 2
)

// NumFieldDescriptor describes one numeric field.
type NumFieldDescriptor struct {
	FieldID   uint16
	FieldType NumFieldType
}

// NumFieldValue stores one numeric value.
type NumFieldValue struct {
	Type    NumFieldType
	Int64   int64
	Float64 float64
}

// FieldsNumRow holds numeric field values for one doc ordinal.
type FieldsNumRow struct {
	Values []NumFieldValue
}

// WriteFieldsNum writes fields_num.bin payload to the provided writer.
func WriteFieldsNum(w io.Writer, descriptors []NumFieldDescriptor, rows []FieldsNumRow) error {
	if len(fieldsNumMagic) != 8 {
		return errors.New("fields_num magic must be 8 bytes")
	}
	if len(rows) > int(^uint32(0)) {
		return fmt.Errorf("too many fields_num rows: %d", len(rows))
	}
	if len(descriptors) > int(^uint32(0)) {
		return fmt.Errorf("too many numeric field descriptors: %d", len(descriptors))
	}

	bw := bufio.NewWriter(w)
	if _, err := bw.WriteString(fieldsNumMagic); err != nil {
		return err
	}
	if err := binary.Write(bw, binary.LittleEndian, fieldsNumVersion); err != nil {
		return err
	}
	if err := binary.Write(bw, binary.LittleEndian, fieldsNumFlags); err != nil {
		return err
	}
	if err := binary.Write(bw, binary.LittleEndian, uint32(len(rows))); err != nil {
		return err
	}
	if err := binary.Write(bw, binary.LittleEndian, uint32(len(descriptors))); err != nil {
		return err
	}

	var reserved uint32
	for _, desc := range descriptors {
		if desc.FieldType != NumFieldInt64 && desc.FieldType != NumFieldFloat64 {
			return fmt.Errorf("unknown numeric field type %d for field %d", desc.FieldType, desc.FieldID)
		}
		if err := binary.Write(bw, binary.LittleEndian, desc.FieldID); err != nil {
			return err
		}
		if err := binary.Write(bw, binary.LittleEndian, uint16(desc.FieldType)); err != nil {
			return err
		}
		if err := binary.Write(bw, binary.LittleEndian, reserved); err != nil {
			return err
		}
	}

	for _, row := range rows {
		if len(row.Values) != len(descriptors) {
			return fmt.Errorf("fields_num row value count %d does not match descriptors %d", len(row.Values), len(descriptors))
		}
		for i, value := range row.Values {
			expectedType := descriptors[i].FieldType
			if value.Type != expectedType {
				return fmt.Errorf("fields_num row value type %d does not match descriptor type %d", value.Type, expectedType)
			}
			switch value.Type {
			case NumFieldInt64:
				if err := binary.Write(bw, binary.LittleEndian, value.Int64); err != nil {
					return err
				}
			case NumFieldFloat64:
				if err := binary.Write(bw, binary.LittleEndian, value.Float64); err != nil {
					return err
				}
			default:
				return fmt.Errorf("unknown numeric field type %d", value.Type)
			}
		}
	}

	return bw.Flush()
}

// WriteFieldsNumFile creates fields_num.bin at path and writes descriptors + rows.
func WriteFieldsNumFile(path string, descriptors []NumFieldDescriptor, rows []FieldsNumRow) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer func() {
		_ = f.Close()
	}()

	if err := WriteFieldsNum(f, descriptors, rows); err != nil {
		return err
	}
	return f.Close()
}
