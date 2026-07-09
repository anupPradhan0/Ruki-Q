package storage

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"

	"rukiq/agent/internal/models"
)

// Store persists outbound payloads as a JSON queue on disk.
type Store struct {
	dir  string
	path string
	mu   sync.Mutex
}

// New opens or creates the queue file under dir.
func New(dir string) (*Store, error) {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, fmt.Errorf("mkdir storage: %w", err)
	}
	return &Store{
		dir:  dir,
		path: filepath.Join(dir, "queue.json"),
	}, nil
}

// Enqueue appends a payload to the on-disk queue.
func (s *Store) Enqueue(p models.Payload) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	items, err := s.readLocked()
	if err != nil {
		return err
	}
	items = append(items, p)
	return s.writeLocked(items)
}

// DequeueAll removes and returns all queued payloads.
func (s *Store) DequeueAll() ([]models.Payload, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	items, err := s.readLocked()
	if err != nil {
		return nil, err
	}
	if len(items) == 0 {
		return nil, nil
	}
	if err := s.writeLocked(nil); err != nil {
		return nil, err
	}
	return items, nil
}

// Len returns queued payload count.
func (s *Store) Len() (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	items, err := s.readLocked()
	if err != nil {
		return 0, err
	}
	return len(items), nil
}

// Requeue puts failed batches back at the front of the queue.
func (s *Store) Requeue(batch []models.Payload) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	items, err := s.readLocked()
	if err != nil {
		return err
	}
	items = append(batch, items...)
	return s.writeLocked(items)
}

func (s *Store) readLocked() ([]models.Payload, error) {
	data, err := os.ReadFile(s.path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	if len(data) == 0 {
		return nil, nil
	}
	var items []models.Payload
	if err := json.Unmarshal(data, &items); err != nil {
		return nil, fmt.Errorf("decode queue: %w", err)
	}
	return items, nil
}

func (s *Store) writeLocked(items []models.Payload) error {
	var data []byte
	var err error
	if len(items) > 0 {
		data, err = json.Marshal(items)
		if err != nil {
			return err
		}
	}
	tmp := s.path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, s.path)
}
