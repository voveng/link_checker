package storage

import (
	"checker/model"
	"encoding/json"
	"os"
	"sync"
)

type Storage interface {
	SaveState(results map[int][]model.URLResult) error
	LoadState() (map[int][]model.URLResult, error)
}

type FileStorage struct {
	filePath string
	mu       sync.RWMutex
}

func NewFileStorage(filePath string) *FileStorage {
	return &FileStorage{
		filePath: filePath,
	}
}

func (fs *FileStorage) SaveState(results map[int][]model.URLResult) error {
	fs.mu.Lock()
	defer fs.mu.Unlock()

	data, err := json.MarshalIndent(results, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(fs.filePath, data, 0644)
}

func (fs *FileStorage) LoadState() (map[int][]model.URLResult, error) {
	fs.mu.RLock()
	defer fs.mu.RUnlock()

	data, err := os.ReadFile(fs.filePath)
	if err != nil {
		if os.IsNotExist(err) {
			return make(map[int][]model.URLResult), nil
		}
		return nil, err
	}

	var results map[int][]model.URLResult
	if err := json.Unmarshal(data, &results); err != nil {
		return nil, err
	}

	return results, nil
}