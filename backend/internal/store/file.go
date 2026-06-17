package store

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sync"

	"github.com/pavankumaretta/trip-planner/backend/internal/model"
)

type FileStore struct {
	mu    sync.RWMutex
	path  string
	items map[string]model.Itinerary
}

func NewFileStore(path string) (*FileStore, error) {
	s := &FileStore{path: path, items: map[string]model.Itinerary{}}
	if err := s.load(); err != nil {
		return nil, err
	}
	return s, nil
}

func (s *FileStore) Save(_ context.Context, itinerary model.Itinerary) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.items[itinerary.ID] = itinerary
	return s.persistLocked()
}

func (s *FileStore) Get(_ context.Context, id string) (model.Itinerary, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	item, ok := s.items[id]
	if !ok {
		return model.Itinerary{}, ErrNotFound
	}
	return item, nil
}

func (s *FileStore) load() error {
	data, err := os.ReadFile(s.path)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	if len(data) == 0 {
		return nil
	}
	return json.Unmarshal(data, &s.items)
}

func (s *FileStore) persistLocked() error {
	if err := os.MkdirAll(filepath.Dir(s.path), 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(s.items, "", "  ")
	if err != nil {
		return err
	}
	tmp := s.path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, s.path)
}
