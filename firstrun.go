package main

import (
	"os"
	"path/filepath"
)

const firstRunMarker = "firstrun.done"

func firstRunMarkerPath(dataDir string) string {
	return filepath.Join(dataDir, firstRunMarker)
}

func firstRunPending(dataDir string) bool {
	_, err := os.Stat(firstRunMarkerPath(dataDir))
	return err != nil
}

func markFirstRunDone(dataDir string) {
	if dataDir == "" {
		return
	}
	p := firstRunMarkerPath(dataDir)
	if _, err := os.Stat(p); err == nil {
		return
	}
	_ = os.WriteFile(p, []byte("1\n"), 0600)
}
