package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestFirstRunMarker(t *testing.T) {
	dir := t.TempDir()
	if !firstRunPending(dir) {
		t.Fatal("new data dir should need first-run")
	}
	markFirstRunDone(dir)
	if firstRunPending(dir) {
		t.Fatal("marker should clear first-run")
	}
	markFirstRunDone(dir) // idempotent
	if _, err := os.Stat(filepath.Join(dir, firstRunMarker)); err != nil {
		t.Fatal(err)
	}
}
