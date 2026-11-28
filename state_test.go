package eria

import (
	"os"
	"path/filepath"
	"testing"
)

func TestState(t *testing.T) {
	type state struct {
		Contexts []string
		Count    int
	}
	dir := t.TempDir()
	t.Setenv("ERIA_DATA_PATH", filepath.Join(dir, "data.json"))

	// First start: no file, the defaults stay
	got := state{Count: 7}
	if err := LoadState(&got); err != nil || got.Count != 7 {
		t.Fatalf("first start: %v, %+v", err, got)
	}

	if err := SaveState(state{Contexts: []string{"away"}, Count: 2}); err != nil {
		t.Fatal(err)
	}
	if err := SaveState(state{Contexts: []string{"away", "party"}, Count: 3}); err != nil {
		t.Fatal(err)
	}
	got = state{}
	if err := LoadState(&got); err != nil || got.Count != 3 || len(got.Contexts) != 2 {
		t.Fatalf("after two saves: %v, %+v", err, got)
	}

	// Nothing but the state stays in the data folder (it is what follows the app)
	entries, _ := os.ReadDir(dir)
	if len(entries) != 1 || entries[0].Name() != "data.json" {
		t.Fatalf("data folder: %v", entries)
	}

	// A damaged file is an error, never silently an empty state
	os.WriteFile(filepath.Join(dir, "data.json"), []byte("{"), 0o600)
	if err := LoadState(&got); err == nil {
		t.Fatal("damaged file: no error")
	}
}
