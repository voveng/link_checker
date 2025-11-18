package storage

import (
	"checker/model"
	"encoding/json"
	"log"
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

	log.Printf("Saving state to file: %s, total IDs: %d", fs.filePath, len(results))
	data, err := json.MarshalIndent(results, "", "  ")
	if err != nil {
		log.Printf("Error marshaling results to JSON: %v", err)
		return err
	}

	err = os.WriteFile(fs.filePath, data, 0644)
	if err != nil {
		log.Printf("Error writing to file %s: %v", fs.filePath, err)
	} else {
		log.Printf("State successfully saved to file: %s", fs.filePath)
	}
	return err
}

func (fs *FileStorage) LoadState() (map[int][]model.URLResult, error) {
	fs.mu.RLock()
	defer fs.mu.RUnlock()

	log.Printf("Loading state from file: %s", fs.filePath)
	data, err := os.ReadFile(fs.filePath)
	if err != nil {
		if os.IsNotExist(err) {
			log.Printf("State file does not exist: %s, returning empty state", fs.filePath)
			return make(map[int][]model.URLResult), nil
		}
		log.Printf("Error reading state file %s: %v", fs.filePath, err)
		return nil, err
	}

	var results map[int][]model.URLResult
	if err := json.Unmarshal(data, &results); err != nil {
		log.Printf("Error unmarshaling JSON from file %s: %v", fs.filePath, err)
		return nil, err
	}

	log.Printf("Successfully loaded state from file: %s, total IDs: %d", fs.filePath, len(results))
	return results, nil
}