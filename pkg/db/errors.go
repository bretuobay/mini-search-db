package db

import "errors"

var (
	ErrIndexLocked   = errors.New("index is locked")
	ErrCorruptedIndex = errors.New("corrupted index")
	ErrDiskFull      = errors.New("disk full")
	ErrInvalidQuery  = errors.New("invalid query")
	ErrInvalidInput  = errors.New("invalid input")
)
