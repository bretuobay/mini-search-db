package segment

import (
	"bytes"
	"encoding/binary"
	"testing"
)

func TestWriteFieldsKV(t *testing.T) {
	rows := []FieldsKVRow{
		{Fields: []KVPair{{FieldID: 1, ValueID: 10}, {FieldID: 2, ValueID: 20}}},
		{Fields: []KVPair{{FieldID: 1, ValueID: 15}}},
	}

	var buf bytes.Buffer
	if err := WriteFieldsKV(&buf, rows); err != nil {
		t.Fatalf("WriteFieldsKV error: %v", err)
	}

	var expected bytes.Buffer
	expected.WriteString(fieldsKVMagic)
	_ = binary.Write(&expected, binary.LittleEndian, fieldsKVVersion)
	_ = binary.Write(&expected, binary.LittleEndian, fieldsKVFlags)
	_ = binary.Write(&expected, binary.LittleEndian, uint32(len(rows)))
	_ = binary.Write(&expected, binary.LittleEndian, uint32(0))

	var reserved16 uint16
	for _, row := range rows {
		_ = binary.Write(&expected, binary.LittleEndian, uint16(len(row.Fields)))
		_ = binary.Write(&expected, binary.LittleEndian, reserved16)
		for _, field := range row.Fields {
			_ = binary.Write(&expected, binary.LittleEndian, field.FieldID)
			_ = binary.Write(&expected, binary.LittleEndian, reserved16)
			_ = binary.Write(&expected, binary.LittleEndian, field.ValueID)
		}
	}

	if !bytes.Equal(expected.Bytes(), buf.Bytes()) {
		t.Fatalf("fields_kv bytes mismatch:\nexpected: %x\nactual:   %x", expected.Bytes(), buf.Bytes())
	}
}

func TestWriteFieldsNum(t *testing.T) {
	descriptors := []NumFieldDescriptor{
		{FieldID: 10, FieldType: NumFieldInt64},
		{FieldID: 11, FieldType: NumFieldFloat64},
	}
	rows := []FieldsNumRow{
		{Values: []NumFieldValue{
			{Type: NumFieldInt64, Int64: 42},
			{Type: NumFieldFloat64, Float64: 3.5},
		}},
		{Values: []NumFieldValue{
			{Type: NumFieldInt64, Int64: -7},
			{Type: NumFieldFloat64, Float64: 1.25},
		}},
	}

	var buf bytes.Buffer
	if err := WriteFieldsNum(&buf, descriptors, rows); err != nil {
		t.Fatalf("WriteFieldsNum error: %v", err)
	}

	var expected bytes.Buffer
	expected.WriteString(fieldsNumMagic)
	_ = binary.Write(&expected, binary.LittleEndian, fieldsNumVersion)
	_ = binary.Write(&expected, binary.LittleEndian, fieldsNumFlags)
	_ = binary.Write(&expected, binary.LittleEndian, uint32(len(rows)))
	_ = binary.Write(&expected, binary.LittleEndian, uint32(len(descriptors)))

	var reserved uint32
	for _, desc := range descriptors {
		_ = binary.Write(&expected, binary.LittleEndian, desc.FieldID)
		_ = binary.Write(&expected, binary.LittleEndian, uint16(desc.FieldType))
		_ = binary.Write(&expected, binary.LittleEndian, reserved)
	}

	for _, row := range rows {
		for i, value := range row.Values {
			switch descriptors[i].FieldType {
			case NumFieldInt64:
				_ = binary.Write(&expected, binary.LittleEndian, value.Int64)
			case NumFieldFloat64:
				_ = binary.Write(&expected, binary.LittleEndian, value.Float64)
			}
		}
	}

	if !bytes.Equal(expected.Bytes(), buf.Bytes()) {
		t.Fatalf("fields_num bytes mismatch:\nexpected: %x\nactual:   %x", expected.Bytes(), buf.Bytes())
	}
}
