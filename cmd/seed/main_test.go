package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSeedFilesForMode_ProdExcludesMockData(t *testing.T) {
	files, err := seedFilesForMode("prod")
	if err != nil {
		t.Fatalf("seedFilesForMode(prod) returned error: %v", err)
	}
	if len(files) != 2 {
		t.Fatalf("expected 2 master seed files for prod, got %d: %v", len(files), files)
	}
	for _, f := range files {
		if strings.Contains(strings.ToLower(f), "mock") {
			t.Errorf("prod mode must not include mock data file: %s", f)
		}
		fullPath := filepath.Join("..", "..", f)
		if _, err := os.Stat(fullPath); err != nil {
			t.Errorf("expected seed file %s to exist: %v", fullPath, err)
		}
	}
}

func TestSeedFilesForMode_StagingAndAll(t *testing.T) {
	for _, mode := range []string{"staging", "all", "dev", ""} {
		files, err := seedFilesForMode(mode)
		if err != nil {
			t.Fatalf("seedFilesForMode(%q) returned error: %v", mode, err)
		}
		if len(files) != 6 {
			t.Fatalf("expected 6 seed files for mode %q, got %d", mode, len(files))
		}
		for _, f := range files {
			fullPath := filepath.Join("..", "..", f)
			if _, err := os.Stat(fullPath); err != nil {
				t.Errorf("expected seed file %s to exist: %v", fullPath, err)
			}
		}
	}
}

func TestSeedFilesForMode_Invalid(t *testing.T) {
	if _, err := seedFilesForMode("unknown"); err == nil {
		t.Fatal("expected error for invalid seed mode, got nil")
	}
}
