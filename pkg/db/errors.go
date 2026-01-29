package db

import "errors"

var (
	// ErrIndexLocked indicates another process holds the index lock.
	ErrIndexLocked = errors.New("index is locked")
	// ErrCorruptedIndex signals on-disk corruption or unreadable files.
	ErrCorruptedIndex = errors.New("corrupted index")
	// ErrDiskFull indicates a write failed due to lack of disk space.
	ErrDiskFull = errors.New("disk full")
	// ErrInvalidQuery indicates a query could not be parsed or validated.
	ErrInvalidQuery = errors.New("invalid query")
	// ErrInvalidInput indicates invalid parameters to public API methods.
	ErrInvalidInput = errors.New("invalid input")
)
