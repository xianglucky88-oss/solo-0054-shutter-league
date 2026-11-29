package league

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

const stateVersion = 1

// Store persists and loads the whole league document. A Store must behave like
// an atomic document store: Load returns either a complete previous document or
// no document at all, and Save either durably records the complete document or
// reports an error without leaving a partially written one behind.
type Store interface {
	Load() (*leagueState, error)
	Save(*leagueState) error
}

// NewFileStore returns a Store backed by a single JSON file. Saves are written
// to a temporary file in the same directory, fsynced and renamed into place so a
// crash can never leave a half-written document that a later process would read.
func NewFileStore(path string) (Store, error) {
	if path == "" {
		return nil, errors.New("a state file path is required")
	}
	return &fileStore{path: path}, nil
}

type fileStore struct {
	path string
}

// NewMemoryStore returns a Store that keeps the league document in memory only.
// It is intended for tests and ephemeral runs.
func NewMemoryStore() Store { return &memoryStore{} }

type memoryStore struct {
	doc *leagueState
}

func (m *memoryStore) Load() (*leagueState, error) {
	if m.doc == nil {
		return nil, nil
	}
	return m.doc.clone(), nil
}

func (m *memoryStore) Save(state *leagueState) error {
	m.doc = state.clone()
	return nil
}

func (f *fileStore) Load() (*leagueState, error) {
	data, err := os.ReadFile(f.path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var state leagueState
	if err := json.Unmarshal(data, &state); err != nil {
		return nil, fmt.Errorf("the saved league results are unreadable: %w", err)
	}
	if state.Version != stateVersion {
		return nil, fmt.Errorf("unsupported saved league version %d", state.Version)
	}
	state.normalize()
	return &state, nil
}

func (f *fileStore) Save(state *leagueState) error {
	state.Version = stateVersion
	data, err := json.MarshalIndent(state, "", "  ")
	if err != nil {
		return err
	}
	dir := filepath.Dir(f.path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, ".league-*.tmp")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	discard := func() {
		_ = tmp.Close()
		_ = os.Remove(tmpName)
	}
	if _, err := tmp.Write(data); err != nil {
		discard()
		return err
	}
	if err := tmp.Sync(); err != nil {
		discard()
		return err
	}
	if err := tmp.Close(); err != nil {
		_ = os.Remove(tmpName)
		return err
	}
	if err := os.Rename(tmpName, f.path); err != nil {
		_ = os.Remove(tmpName)
		return err
	}
	// Sync the directory so the rename itself survives a crash.
	if handle, err := os.Open(dir); err == nil {
		_ = handle.Sync()
		_ = handle.Close()
	}
	return nil
}
