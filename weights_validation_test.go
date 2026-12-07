package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadWeightsRejectsZeroTotal(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "weights.json")
	if err := os.WriteFile(path, []byte(`{"math":0,"science":0}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadWeights(path); err == nil {
		t.Fatal("LoadWeights accepted weights that sum to zero")
	}
}
