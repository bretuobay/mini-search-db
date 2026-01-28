package postings

import (
	"encoding/binary"
	"io"
)

// EncodeUvarint encodes a uint64 as an unsigned LEB128 varint and writes it to w.
func EncodeUvarint(w io.Writer, x uint64) error {
	buf := make([]byte, binary.MaxVarintLen64)
	n := binary.PutUvarint(buf, x)
	_, err := w.Write(buf[:n])
	return err
}

// DecodeUvarint reads an unsigned LEB128 varint from r and returns the decoded uint64.
func DecodeUvarint(r io.Reader) (uint64, error) {
	var x uint64
	var s uint
	for i := 0; i < binary.MaxVarintLen64; i++ {
		b := make([]byte, 1)
		_, err := r.Read(b)
		if err != nil {
			return 0, err
		}
		if b[0] < 0x80 {
			if i == binary.MaxVarintLen64-1 && b[0] > 1 {
				return 0, io.ErrUnexpectedEOF
			}
			return x | uint64(b[0])<<s, nil
		}
		x |= uint64(b[0]&0x7f) << s
		s += 7
	}
	return 0, io.ErrUnexpectedEOF
}
