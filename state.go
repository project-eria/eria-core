package eria

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
)

// An app that keeps its state in memory saves it in one JSON file of its data
// folder: with `data: snapshot` in its eria-app.yml, the state then survives a
// restart and follows the app to another node.
//
//	var state struct{ Count int }
//	eria.LoadState(&state) // at start, after eria.Init
//	state.Count++
//	eria.SaveState(state)  // after each change

// statePath is the file of the state: ERIA_DATA_PATH (set by the app's
// eria-app.yml, e.g. "{data}/data.json"), else data.json next to the app.
func statePath() string {
	if path := os.Getenv("ERIA_DATA_PATH"); path != "" {
		return path
	}
	return "data.json"
}

// LoadState fills v (a pointer) with the saved state. Without a file yet, v
// keeps its values: the first start of the app is not an error.
func LoadState(v any) error {
	data, err := os.ReadFile(statePath())
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	return json.Unmarshal(data, v)
}

// SaveState writes v as the state of the app. The file is replaced in one
// step: a crash while writing leaves the previous state, never half of one.
func SaveState(v any) error {
	data, err := json.Marshal(v)
	if err != nil {
		return err
	}
	path := statePath()
	tmp, err := os.CreateTemp(filepath.Dir(path), ".state-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name()) // no-op once renamed
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}
