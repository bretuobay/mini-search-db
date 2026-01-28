package postings

import (
	"io"
)

// EncodeDeltaDocIDs encodes a sorted list of docIDs using delta encoding.
// The first docID is written as-is, subsequent docIDs are written as deltas from the previous.
// All values are encoded as varints.
func EncodeDeltaDocIDs(w io.Writer, docIDs []uint64) error {
	if len(docIDs) == 0 {
		return nil
	}
	
	// Write first docID as-is
	if err := EncodeUvarint(w, docIDs[0]); err != nil {
		return err
	}
	
	// Write subsequent docIDs as deltas
	for i := 1; i < len(docIDs); i++ {
		delta := docIDs[i] - docIDs[i-1]
		if err := EncodeUvarint(w, delta); err != nil {
			return err
		}
	}
	
	return nil
}

// DecodeDeltaDocIDs decodes a delta-encoded list of docIDs.
// Reads count varints from r and reconstructs the original sorted docID list.
func DecodeDeltaDocIDs(r io.Reader, count int) ([]uint64, error) {
	if count == 0 {
		return []uint64{}, nil
	}
	
	docIDs := make([]uint64, count)
	
	// Read first docID
	firstDocID, err := DecodeUvarint(r)
	if err != nil {
		return nil, err
	}
	docIDs[0] = firstDocID
	
	// Read and reconstruct subsequent docIDs from deltas
	for i := 1; i < count; i++ {
		delta, err := DecodeUvarint(r)
		if err != nil {
			return nil, err
		}
		docIDs[i] = docIDs[i-1] + delta
	}
	
	return docIDs, nil
}
