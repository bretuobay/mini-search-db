package db

import (
	"errors"
	"syscall"
	"testing"
)

func TestMapIOErrDiskFull(t *testing.T) {
	if !errors.Is(mapIOErr(syscall.ENOSPC), ErrDiskFull) {
		t.Fatalf("expected ErrDiskFull mapping")
	}
}
