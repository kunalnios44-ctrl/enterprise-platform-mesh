package consensus

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"
)

const (
	metaFileName = "consensus_meta.json"
	tempFileName = ".consensus_meta.json.tmp"
)

type PersistedState struct {
	CurrentTerm uint64 `json:"current_term"`
	VotedFor    string `json:"voted_for"`
}

type MetaStore struct {
	mu    sync.Mutex
	dir   string
	state PersistedState
}

func OpenMetaStore(dir string) (*MetaStore, error) {
	if dir == "" {
		return nil, errors.New("meta store directory cannot be empty")
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, fmt.Errorf("create meta dir: %w", err)
	}

	ms := &MetaStore{
		dir: dir,
	}

	path := filepath.Join(dir, metaFileName)
	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			if err := ms.Save(PersistedState{}); err != nil {
				return nil, fmt.Errorf("initialize meta file: %w", err)
			}
			return ms, nil
		}
		return nil, fmt.Errorf("read meta file: %w", err)
	}

	var st PersistedState
	if err := json.Unmarshal(data, &st); err != nil {
		return nil, fmt.Errorf("decode meta file: %w", err)
	}
	ms.state = st
	return ms, nil
}

func (ms *MetaStore) Save(st PersistedState) error {
	ms.mu.Lock()
	defer ms.mu.Unlock()

	raw, err := json.MarshalIndent(st, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal meta state: %w", err)
	}
	raw = append(raw, '\n')

	tmpPath := filepath.Join(ms.dir, tempFileName)
	finalPath := filepath.Join(ms.dir, metaFileName)

	tmpFile, err := os.OpenFile(tmpPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
	if err != nil {
		return fmt.Errorf("open temp meta file: %w", err)
	}

	if _, err := tmpFile.Write(raw); err != nil {
		_ = tmpFile.Close()
		_ = os.Remove(tmpPath)
		return fmt.Errorf("write temp meta file: %w", err)
	}
	if err := tmpFile.Sync(); err != nil {
		_ = tmpFile.Close()
		_ = os.Remove(tmpPath)
		return fmt.Errorf("fsync temp meta file: %w", err)
	}
	if err := tmpFile.Close(); err != nil {
		_ = os.Remove(tmpPath)
		return fmt.Errorf("close temp meta file: %w", err)
	}

	if err := os.Rename(tmpPath, finalPath); err != nil {
		_ = os.Remove(tmpPath)
		return fmt.Errorf("rename meta file: %w", err)
	}

	dirHandle, err := os.Open(ms.dir)
	if err != nil {
		return fmt.Errorf("open meta dir for sync: %w", err)
	}
	defer dirHandle.Close()

	if err := dirHandle.Sync(); err != nil {
		return fmt.Errorf("fsync meta dir: %w", err)
	}

	ms.state = st
	return nil
}

func (ms *MetaStore) State() PersistedState {
	ms.mu.Lock()
	defer ms.mu.Unlock()
	return ms.state
}
